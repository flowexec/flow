package redact

import (
	"io"
	"sync"
)

// Writer masks registered values in a byte stream. Output can arrive in arbitrary chunks, so a
// secret may straddle two writes; the tail of a chunk is held back only while it could still be
// the start of a secret. Call Flush when the stream ends.
type Writer struct {
	mu      sync.Mutex
	dst     io.Writer
	pending []byte
}

// NewWriter wraps dst.
func NewWriter(dst io.Writer) *Writer {
	return &Writer{dst: dst}
}

func (w *Writer) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	m := global.matcher.Load()
	if m == nil && len(w.pending) == 0 {
		return w.dst.Write(p)
	}

	w.pending = append(w.pending, p...)
	buf := string(w.pending)
	if m == nil {
		w.pending = w.pending[:0]
		if _, err := io.WriteString(w.dst, buf); err != nil {
			return 0, err
		}
		return len(p), nil
	}

	out, held := m.replace(buf, true, global.record)
	w.pending = append(w.pending[:0], buf[held:]...)
	if out != "" {
		if _, err := io.WriteString(w.dst, out); err != nil {
			return 0, err
		}
	}
	return len(p), nil
}

// Flush writes any held-back bytes.
func (w *Writer) Flush() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.pending) == 0 {
		return nil
	}
	out := global.redact(string(w.pending))
	w.pending = w.pending[:0]
	_, err := io.WriteString(w.dst, out)
	return err
}
