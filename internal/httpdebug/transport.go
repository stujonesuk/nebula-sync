// Package httpdebug provides opt-in HTTP diagnostics.
package httpdebug

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
)

var (
	outputMu sync.Mutex
	nextID   atomic.Uint64
)

// Wrap enables diagnostics only for the exact environment value "true".
func Wrap(base http.RoundTripper) http.RoundTripper {
	if os.Getenv("DEBUG") != "true" {
		return base
	}
	if base == nil {
		base = http.DefaultTransport
	}
	return &transport{base: base, output: os.Stdout}
}

type transport struct {
	base   http.RoundTripper
	output io.Writer
}

func (t *transport) CloseIdleConnections() {
	if closer, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
}

func (t *transport) printf(format string, args ...any) {
	outputMu.Lock()
	defer outputMu.Unlock()
	if _, err := fmt.Fprintf(t.output, format+"\n", args...); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "HTTP debug output failed: %v\n", err)
	}
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	id := nextID.Add(1)
	t.printf("HTTP DEBUG %d request method=%q url=%q host=%q protocol=%q content_length=%d transfer_encoding=%q headers=%q",
		id, req.Method, req.URL.String(), req.Host, req.Proto, req.ContentLength, req.TransferEncoding, req.Header)

	// Shallow-copy the request while preserving its live trailer map.
	out := req.WithContext(req.Context())
	if req.Body != nil && req.Body != http.NoBody {
		out.Body = &body{ReadCloser: req.Body, transport: t, id: id, direction: "request", trailers: out.Trailer}
	}

	resp, err := t.base.RoundTrip(out)
	if err != nil {
		t.printf("HTTP DEBUG %d transport error=%q", id, err)
	}
	if resp != nil {
		t.printf("HTTP DEBUG %d response status=%q protocol=%q content_length=%d transfer_encoding=%q headers=%q",
			id, resp.Status, resp.Proto, resp.ContentLength, resp.TransferEncoding, resp.Header)
		if resp.Body != nil && resp.Body != http.NoBody {
			// Only drain error responses where the client has a deadline. This
			// captures normally ignored error bodies without blocking forever.
			_, deadline := req.Context().Deadline()
			resp.Body = &body{
				ReadCloser: resp.Body, transport: t, id: id, direction: "response",
				drain: resp.StatusCode >= http.StatusMultipleChoices && deadline, trailers: resp.Trailer,
			}
		}
	}
	return resp, err
}

type body struct {
	io.ReadCloser
	transport *transport
	id        uint64
	direction string
	trailers  http.Header
	drain     bool
	eof       atomic.Bool
	readMu    sync.Mutex
}

func (b *body) Read(p []byte) (int, error) {
	b.readMu.Lock()
	defer b.readMu.Unlock()
	return b.readBody(p)
}

func (b *body) readBody(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		b.transport.printf("HTTP DEBUG %d %s body=%q", b.id, b.direction, p[:n])
	}
	if err != nil {
		if err == io.EOF {
			b.eof.Store(true)
			b.transport.printf("HTTP DEBUG %d %s body EOF trailers=%q", b.id, b.direction, b.trailers)
		} else {
			b.transport.printf("HTTP DEBUG %d %s body read error=%q", b.id, b.direction, err)
		}
	}
	return n, err
}

func (b *body) Close() error {
	if b.drain && !b.eof.Load() && b.readMu.TryLock() {
		_, _ = io.Copy(io.Discard, bodyReader{b})
		b.readMu.Unlock()
	}
	if !b.eof.Load() {
		b.transport.printf("HTTP DEBUG %d %s body closed before EOF", b.id, b.direction)
	}
	err := b.ReadCloser.Close()
	if err != nil {
		b.transport.printf("HTTP DEBUG %d %s body close error=%q", b.id, b.direction, err)
	}
	return err
}

type bodyReader struct{ *body }

func (r bodyReader) Read(p []byte) (int, error) {
	return r.body.readBody(p)
}
