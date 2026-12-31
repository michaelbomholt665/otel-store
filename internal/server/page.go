// internal/server/page.go
// Define query pages and convert stored span payloads.

package server

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"

	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"otel-store/internal/database"
)

type Page struct {
	Next   string             `json:"next,omitempty"`
	Traces []database.Summary `json:"traces"`
	Spans  []Span             `json:"spans"`
}

type Span struct {
	OTLP json.RawMessage `json:"otlp"`
	database.Detail
}

func envelope(payload []byte) (json.RawMessage, error) {
	var req collectortrace.ExportTraceServiceRequest
	if err := proto.Unmarshal(payload, &req); err != nil {
		return nil, fmt.Errorf("decode stored span payload: %w", err)
	}
	data, err := (protojson.MarshalOptions{UseEnumNumbers: true}).Marshal(&req)
	if err != nil {
		return nil, fmt.Errorf("encode stored span payload: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var root map[string]any
	if err := dec.Decode(&root); err != nil {
		return nil, fmt.Errorf("read encoded span payload: %w", err)
	}
	hexIDs(root)
	data, err = json.Marshal(root)
	if err != nil {
		return nil, fmt.Errorf("encode span response: %w", err)
	}
	return data, nil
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
				encoded, ok := item.(string)
				if !ok {
					continue
				}
				raw, err := base64.StdEncoding.DecodeString(encoded)
				if err != nil {
					continue
				}
				obj[key] = hex.EncodeToString(raw)
			default:
				hexIDs(item)
			}
		}
	}
}
