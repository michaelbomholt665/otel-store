// internal/otlp/receiver.go
// Receive and validate OTLP trace exports.

package otlp

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"mime"
	"net/http"
	"strings"

	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const (
	protobufType = "application/x-protobuf"
	jsonType     = "application/json"
	wireLimit    = 4 << 20
	decodedLimit = 16 << 20
)

// Receiver acknowledges an export only after save commits the whole batch.
func Receiver(save func(context.Context, *collectortrace.ExportTraceServiceRequest) error) http.Handler {
	slots := make(chan struct{}, 4)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		marshal := proto.Marshal
		decode := func(data []byte, dst *collectortrace.ExportTraceServiceRequest) error {
			return proto.Unmarshal(data, dst)
		}
		w.Header().Set("Content-Type", protobufType)
		if typ == jsonType {
			marshal = protojson.Marshal
			decode = decodeJSON
			w.Header().Set("Content-Type", jsonType)
		}
		respond := func(code int, rpc codes.Code) {
			var msg proto.Message = &collectortrace.ExportTraceServiceResponse{}
			if code != http.StatusOK {
				msg = &status.Status{Code: int32(rpc), Message: http.StatusText(code)}
			}
			if code == 429 || code == 503 {
				w.Header().Set("Retry-After", "1")
			}
			body, err := marshal(msg)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(code)
			if _, err := w.Write(body); err != nil {
				return // The response is already committed.
			}
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			respond(429, codes.ResourceExhausted)
			return
		}
		enc := strings.ToLower(strings.Join(r.Header.Values("Content-Encoding"), ","))
		if err != nil || len(r.Header.Values("Content-Type")) != 1 || (typ != jsonType && typ != protobufType) ||
			(enc != "" && enc != "identity" && enc != "gzip") {
			respond(415, codes.InvalidArgument)
			return
		}
		data, err := io.ReadAll(io.LimitReader(r.Body, wireLimit+1))
		if len(data) > wireLimit {
			respond(413, codes.ResourceExhausted)
			return
		}
		if err == nil && enc == "gzip" {
			var gz *gzip.Reader
			gz, err = gzip.NewReader(bytes.NewReader(data))
			if err == nil {
				defer gz.Close() //nolint:errcheck // The read checks the gzip stream.
				data, err = io.ReadAll(io.LimitReader(gz, decodedLimit+1))
				if len(data) > decodedLimit {
					respond(413, codes.ResourceExhausted)
					return
				}
			}
		}
		var req collectortrace.ExportTraceServiceRequest
		if err != nil || decode(data, &req) != nil || !valid(&req) {
			respond(400, codes.InvalidArgument)
			return
		}
		if save(r.Context(), &req) != nil {
			respond(503, codes.Unavailable)
			return
		}
		respond(200, codes.OK)
	})
}

func validID(id []byte, size int) bool {
	return len(id) == size && len(bytes.Trim(id, "\x00")) != 0
}

func valid(req *collectortrace.ExportTraceServiceRequest) bool {
	for _, resource := range req.ResourceSpans {
		for _, scope := range resource.ScopeSpans {
			for _, span := range scope.Spans {
				if !validID(span.TraceId, 16) || !validID(span.SpanId, 8) ||
					span.EndTimeUnixNano < span.StartTimeUnixNano {
					return false
				}
				if len(span.ParentSpanId) > 0 && !validID(span.ParentSpanId, 8) {
					return false
				}
				for _, link := range span.Links {
					if !validID(link.TraceId, 16) || !validID(link.SpanId, 8) {
						return false
					}
				}
			}
		}
	}
	return true
}
