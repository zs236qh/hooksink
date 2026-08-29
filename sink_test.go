package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAppendRotatesFiles(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 180)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()

	payload := json.RawMessage(`{"event":"eval.finished","run":"r-42"}`)
	for i := 0; i < 5; i++ {
		rec := Record{ReceivedAt: time.Unix(int64(i), 0).UTC(), Payload: payload}
		if _, _, err := sink.Append(rec); err != nil {
			t.Fatal(err)
		}
	}

	names, err := filepath.Glob(filepath.Join(dir, "webhook-*.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(names) < 2 {
		t.Fatalf("expected rotation, got %d file(s)", len(names))
	}
}

func TestNewSinkResumesLatestFile(t *testing.T) {
	dir := t.TempDir()
	first, err := NewSink(dir, 4096)
	if err != nil {
		t.Fatal(err)
	}
	rec := Record{ReceivedAt: time.Unix(1, 0).UTC(), Payload: json.RawMessage(`{"n":1}`)}
	if _, _, err := first.Append(rec); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := NewSink(dir, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := second.Append(rec); err != nil {
		t.Fatal(err)
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "webhook-000001.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(data), "\n"); got != 2 {
		t.Fatalf("expected 2 records, got %d", got)
	}
}

func TestHandlerAcceptsValidJSON(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 4096)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()

	req := httptest.NewRequest(http.MethodPost, "/hook", strings.NewReader(`{"event":"eval.finished"}`))
	rec := httptest.NewRecorder()
	newHandler(sink, 1024).ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "webhook-000001.jsonl") {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestHandlerRejectsInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 4096)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()

	req := httptest.NewRequest(http.MethodPost, "/hook", strings.NewReader("not json"))
	rec := httptest.NewRecorder()
	newHandler(sink, 1024).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerRejectsGet(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 4096)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()

	req := httptest.NewRequest(http.MethodGet, "/hook", nil)
	rec := httptest.NewRecorder()
	newHandler(sink, 1024).ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}
