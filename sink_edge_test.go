package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOversizedPayloadGetsOwnFile(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 128)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()

	payload := json.RawMessage(`{"blob":"` + strings.Repeat("x", 256) + `"}`)
	rec := Record{ReceivedAt: time.Unix(2, 0).UTC(), Payload: payload}
	if _, _, err := sink.Append(rec); err != nil {
		t.Fatal(err)
	}

	names, err := filepath.Glob(filepath.Join(dir, "webhook-*.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 {
		t.Fatalf("expected one file, got %d", len(names))
	}
	data, err := os.ReadFile(names[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(data) <= 128 {
		t.Fatalf("expected oversized line, got %d bytes", len(data))
	}
}
