package httpdebug

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestWrapExactValue(t *testing.T) {
	base := roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, errors.New("unused") })
	for _, value := range []string{"", "false", "TRUE", "1", " true", "true "} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("DEBUG", value)
			require.IsType(t, base, Wrap(base))
		})
	}
	t.Setenv("DEBUG", "true")
	require.IsType(t, &transport{}, Wrap(base))
}

func TestExchangeAndErrorBody(t *testing.T) {
	var logs bytes.Buffer
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received <- string(body)
		w.Header().Set("X-Response", "response header")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("failure details"))
	}))
	defer server.Close()

	client := &http.Client{Timeout: time.Second, Transport: &transport{base: http.DefaultTransport, output: &logs}}
	req, err := http.NewRequest(http.MethodPost, server.URL+"?token=secret", strings.NewReader("request secret"))
	require.NoError(t, err)
	req.Header.Set("Authorization", "secret")
	resp, err := client.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, "request secret", <-received)
	for _, text := range []string{
		"request method=\"POST\"", "token=secret", "Authorization", "request secret",
		"400 Bad Request", "X-Response", "response header", "failure details", "response body EOF",
	} {
		require.Contains(t, logs.String(), text)
	}
}

func TestErrorBodyDrainHonorsClientTimeout(t *testing.T) {
	var logs bytes.Buffer
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.(http.Flusher).Flush()
		<-release
	}))
	defer server.Close()
	defer close(release)
	client := &http.Client{Timeout: 50 * time.Millisecond, Transport: &transport{base: http.DefaultTransport, output: &logs}}
	resp, err := client.Get(server.URL)
	require.NoError(t, err)
	start := time.Now()
	require.NoError(t, resp.Body.Close())
	require.Less(t, time.Since(start), time.Second)
	require.Contains(t, logs.String(), "body read error=")
}

func TestStreamingResponseIsNotReadAhead(t *testing.T) {
	var logs bytes.Buffer
	base := roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			Status: "200 OK", StatusCode: http.StatusOK, Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader("abcdef")),
		}, nil
	})
	client := &http.Client{Transport: &transport{base: base, output: &logs}}
	resp, err := client.Get("http://example.test")
	require.NoError(t, err)
	require.NotContains(t, logs.String(), "abcdef")
	buf := make([]byte, 3)
	_, err = io.ReadFull(resp.Body, buf)
	require.NoError(t, err)
	require.Equal(t, "abc", string(buf))
	require.NoError(t, resp.Body.Close())
	require.Contains(t, logs.String(), `response body="abc"`)
	require.Contains(t, logs.String(), "response body closed before EOF")
	require.NotContains(t, logs.String(), "def")
}

type trailerReader struct {
	io.Reader
	trailer http.Header
}

func (r trailerReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if err == io.EOF {
		r.trailer.Set("X-Final", "trailer value")
	}
	return n, err
}

func TestRequestTrailersRemainLive(t *testing.T) {
	var logs bytes.Buffer
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		received <- r.Trailer.Get("X-Final")
	}))
	defer server.Close()

	trailers := http.Header{"X-Final": nil}
	req, err := http.NewRequest(http.MethodPost, server.URL, trailerReader{
		Reader: strings.NewReader("request"), trailer: trailers,
	})
	require.NoError(t, err)
	req.Trailer = trailers
	client := &http.Client{Transport: &transport{base: http.DefaultTransport, output: &logs}}
	resp, err := client.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, "trailer value", <-received)
	require.Contains(t, logs.String(), "trailer value")
}

type failingBody struct {
	err error
}

func (b failingBody) Read([]byte) (int, error) { return 0, b.err }
func (b failingBody) Close() error             { return b.err }

func TestErrorsAreLoggedAndPreserved(t *testing.T) {
	var logs bytes.Buffer
	sentinel := errors.New("connection failed")
	base := roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, sentinel })
	client := &http.Client{Transport: &transport{base: base, output: &logs}}
	_, err := client.Get("http://example.test")
	require.ErrorIs(t, err, sentinel)
	require.Contains(t, logs.String(), "transport error=\"connection failed\"")

	logs.Reset()
	b := &body{ReadCloser: failingBody{err: sentinel}, transport: &transport{output: &logs}, direction: "response"}
	_, err = b.Read(make([]byte, 1))
	require.ErrorIs(t, err, sentinel)
	require.ErrorIs(t, b.Close(), sentinel)
	require.Contains(t, logs.String(), "body read error=\"connection failed\"")
	require.Contains(t, logs.String(), "body close error=\"connection failed\"")
}

func TestErrorBodyWithoutDeadlineIsNotDrained(t *testing.T) {
	var logs bytes.Buffer
	base := roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			Status: "500 Error", StatusCode: http.StatusInternalServerError, Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader("unread")),
		}, nil
	})
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.test", nil)
	require.NoError(t, err)
	resp, err := (&transport{base: base, output: &logs}).RoundTrip(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.NotContains(t, logs.String(), "unread")
	require.Contains(t, logs.String(), "closed before EOF")
}

type blockingBody struct {
	reader  *io.PipeReader
	started chan struct{}
}

func (b *blockingBody) Read(p []byte) (int, error) {
	close(b.started)
	return b.reader.Read(p)
}

func (b *blockingBody) Close() error { return b.reader.Close() }

func TestCloseInterruptsConcurrentRead(t *testing.T) {
	reader, writer := io.Pipe()
	defer writer.Close()
	blocking := &blockingBody{reader: reader, started: make(chan struct{})}
	var logs bytes.Buffer
	b := &body{ReadCloser: blocking, transport: &transport{output: &logs}, direction: "response", drain: true}
	done := make(chan error, 1)
	go func() {
		_, err := b.Read(make([]byte, 1))
		done <- err
	}()
	<-blocking.started
	require.NoError(t, b.Close())
	select {
	case err := <-done:
		require.Error(t, err)
	case <-time.After(time.Second):
		t.Fatal("Close did not interrupt the active read")
	}
}
