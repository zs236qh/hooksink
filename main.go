package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

const maxPayloadBytes = 4 << 20

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		log.Fatal(err)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("hooksink", flag.ContinueOnError)
	dir := fs.String("dir", "inbox", "directory for rotated JSONL files")
	maxBytes := fs.Int64("max-bytes", 1048576, "rotate before a file grows past this size")
	addr := fs.String("addr", ":8080", "HTTP listen address")
	hookPath := fs.String("path", "/hook", "HTTP path accepting POST payloads")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *maxBytes < 128 {
		return fmt.Errorf("max-bytes must be at least 128")
	}
	if *hookPath == "" || (*hookPath)[0] != '/' {
		return fmt.Errorf("path must start with /")
	}
	sink, err := NewSink(*dir, *maxBytes)
	if err != nil {
		return err
	}
	defer sink.Close()

	mux := http.NewServeMux()
	mux.Handle(*hookPath, newHandler(sink, maxPayloadBytes))
	server := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("hooksink listening on %s path=%s dir=%s", *addr, *hookPath, *dir)
	return server.ListenAndServe()
}

func newHandler(sink *Sink, maxBody int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
			return
		}
		if !json.Valid(body) {
			http.Error(w, "payload must be valid JSON", http.StatusBadRequest)
			return
		}
		rec := Record{
			ReceivedAt: time.Now().UTC(),
			RemoteAddr: remoteHost(r.RemoteAddr),
			Payload:    json.RawMessage(body),
		}
		name, n, err := sink.Append(rec)
		if err != nil {
			log.Printf("append failed: %v", err)
			http.Error(w, "append failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"file":  name,
			"bytes": n,
		})
	})
}

func remoteHost(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}
