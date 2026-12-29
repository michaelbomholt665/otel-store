package server

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"

	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"otel-store/internal/database"
)

type Page struct {
	Traces []database.Summary `json:"traces"`
	Spans  []Span             `json:"spans"`
	Next   string             `json:"next,omitempty"`
}

type Span struct {
	database.Detail
	OTLP json.RawMessage `json:"otlp"`
}

func envelope(payload []byte) (json.RawMessage, error) {
	var req collectortrace.ExportTraceServiceRequest
	if err := proto.Unmarshal(payload, &req); err != nil {
		return nil, err
	}
	data, err := (protojson.MarshalOptions{UseEnumNumbers: true}).Marshal(&req)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var root map[string]any
	if err := dec.Decode(&root); err != nil {
		return nil, err
	}
	hexIDs(root)
	return json.Marshal(root)
}

// Only protojson-generated ID fields use base64 here. Leave attribute bytes alone.
func hexIDs(value any) {
	switch obj := value.(type) {
	case []any:
		for _, item := range obj {
			hexIDs(item)
		}
	case map[string]any:
		for key, item := range obj {
			switch key {
			case "traceId", "spanId", "parentSpanId":
				raw, _ := base64.StdEncoding.DecodeString(item.(string))
				obj[key] = hex.EncodeToString(raw)
			default:
				hexIDs(item)
			}
		}
	}
}
