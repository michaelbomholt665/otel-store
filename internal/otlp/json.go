// internal/otlp/json.go
// Decode JSON OTLP trace requests.

package otlp

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"

	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var errJSON = errors.New("invalid OTLP JSON")

func decodeJSON(data []byte, dst *collectortrace.ExportTraceServiceRequest) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var root map[string]any
	if !utf8.Valid(data) || dec.Decode(&root) != nil || root == nil || dec.Decode(new(any)) != io.EOF {
		return errJSON
	}
	if err := normalize(root, dst.ProtoReflect().Descriptor()); err != nil {
		return err
	}
	data, err := json.Marshal(root)
	if err != nil {
		return errJSON
	}
	if err := protojson.Unmarshal(data, dst); err != nil {
		return errJSON
	}
	return nil
}

// Walk known fields only. JSON marshaling converts decoded ID bytes to protojson base64.
func normalize(obj map[string]any, desc protoreflect.MessageDescriptor) error {
	fields := desc.Fields()
	for key, v := range obj {
		field := fields.ByJSONName(key)
		if field == nil {
			if fields.ByName(protoreflect.Name(key)) != nil {
				return errJSON
			}
			delete(obj, key)
			continue
		}
		switch field.Kind() {
		case protoreflect.EnumKind:
			if _, ok := v.(json.Number); !ok {
				return errJSON
			}
		case protoreflect.BytesKind:
			if desc.FullName() != "opentelemetry.proto.trace.v1.Span" &&
				desc.FullName() != "opentelemetry.proto.trace.v1.Span.Link" {
				continue
			}
			if key != "traceId" && key != "spanId" && key != "parentSpanId" {
				continue
			}
			s, ok := v.(string)
			if !ok {
				return errJSON
			}
			id, err := hex.DecodeString(s)
			if err != nil {
				return errJSON
			}
			obj[key] = id
		case protoreflect.MessageKind:
			values := []any{v}
			if field.IsList() {
				values = nil
				if list, ok := v.([]any); ok {
					values = list
				}
			}
			for _, item := range values {
				if child, ok := item.(map[string]any); ok {
					if err := normalize(child, field.Message()); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}
