package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Record struct {
	ReceivedAt time.Time       `json:"received_at"`
	RemoteAddr string          `json:"remote_addr,omitempty"`
	Payload    json.RawMessage `json:"payload"`
}

type Sink struct {
	mu       sync.Mutex
	dir      string
	maxBytes int64
	seq      int
	file     *os.File
	size     int64
}

func NewSink(dir string, maxBytes int64) (*Sink, error) {
	if maxBytes <= 0 {
		return nil, errors.New("max bytes must be positive")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create dir: %w", err)
	}
	s := &Sink{dir: dir, maxBytes: maxBytes}
	seq, err := latestSequence(dir)
	if err != nil {
		return nil, err
	}
	if seq > 0 {
		s.seq = seq
		if err := s.openFile(seq); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Sink) Append(rec Record) (string, int, error) {
	line, err := json.Marshal(rec)
	if err != nil {
		return "", 0, fmt.Errorf("encode record: %w", err)
	}
	line = append(line, '\n')

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.file == nil || (s.size > 0 && s.size+int64(len(line)) > s.maxBytes) {
		if err := s.rotateLocked(); err != nil {
			return "", 0, err
		}
	}
	n, err := s.file.Write(line)
	if err != nil {
		return "", 0, fmt.Errorf("write record: %w", err)
	}
	s.size += int64(n)
	return s.path(s.seq), n, nil
}

func (s *Sink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	return err
}

func (s *Sink) rotateLocked() error {
	if s.file != nil {
		if err := s.file.Close(); err != nil {
			return fmt.Errorf("close rotated file: %w", err)
		}
		s.file = nil
	}
	next := s.seq + 1
	if err := s.openFile(next); err != nil {
		return err
	}
	s.seq = next
	return nil
}

func (s *Sink) openFile(seq int) error {
	f, err := os.OpenFile(s.path(seq), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open sink file: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return fmt.Errorf("stat sink file: %w", err)
	}
	s.file = f
	s.size = info.Size()
	return nil
}

func (s *Sink) path(seq int) string {
	return filepath.Join(s.dir, fmt.Sprintf("webhook-%06d.jsonl", seq))
}

func latestSequence(dir string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, fmt.Errorf("read dir: %w", err)
	}
	var seqs []int
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		seq, ok := parseSequence(entry.Name())
		if ok {
			seqs = append(seqs, seq)
		}
	}
	if len(seqs) == 0 {
		return 0, nil
	}
	sort.Ints(seqs)
	return seqs[len(seqs)-1], nil
}

func parseSequence(name string) (int, bool) {
	if !strings.HasPrefix(name, "webhook-") || !strings.HasSuffix(name, ".jsonl") {
		return 0, false
	}
	raw := strings.TrimSuffix(strings.TrimPrefix(name, "webhook-"), ".jsonl")
	seq, err := strconv.Atoi(raw)
	if err != nil || seq <= 0 {
		return 0, false
	}
	return seq, true
}
