package services

import (
	"bytes"
	"sync"
)

// stderrTailSize bounds how much of an ssh process's stderr is kept. ssh reports
// why it gives up at the very end, while a long-lived verbose connection may
// write any amount before that.
const stderrTailSize = 32 << 10

// tailBuffer is an io.Writer that keeps the last limit bytes written to it. It is
// safe for concurrent use: os/exec may still be copying output when the process
// is reported as finished.
type tailBuffer struct {
	mu        sync.Mutex
	limit     int
	buf       []byte
	truncated bool
}

func newTailBuffer(limit int) *tailBuffer {
	return &tailBuffer{limit: limit}
}

// Write never fails, so a chatty process is not disturbed.
func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	if n > b.limit {
		p = p[n-b.limit:]
		b.truncated = true
	}
	if excess := len(b.buf) + len(p) - b.limit; excess > 0 {
		b.buf = b.buf[:copy(b.buf, b.buf[excess:])]
		b.truncated = true
	}
	b.buf = append(b.buf, p...)
	return n, nil
}

// String returns the kept text, without the partial line a cut leaves behind.
func (b *tailBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.truncated {
		return string(b.buf)
	}
	if i := bytes.IndexByte(b.buf, '\n'); i >= 0 {
		return string(b.buf[i+1:])
	}
	return string(b.buf)
}
