package pihole

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"

	"github.com/lovelaze/nebula-sync/internal/pihole/model"
)

func TestReadLimited(t *testing.T) {
	require.Equal(t, 16*1024*1024, maxJSONBody)
	require.Equal(t, 128*1024*1024, maxTeleporterBody)
	body, err := readLimited(strings.NewReader("1234"), 4)
	require.NoError(t, err)
	require.Equal(t, "1234", string(body))
	_, err = readLimited(strings.NewReader("12345"), 4)
	require.ErrorContains(t, err, "exceeds 4 bytes")
}

func TestTeleporterImportWaitsForCompletion(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		close(started)
		<-release
		_, _ = w.Write([]byte("completed"))
	}))
	defer server.Close()
	u, err := url.Parse(server.URL)
	require.NoError(t, err)
	logger := log.With().Logger()
	c := &client{
		piHole:         model.PiHole{URL: u},
		auth:           auth{sid: "test", valid: true},
		logger:         &logger,
		httpClient:     &http.Client{Timeout: 10 * time.Millisecond},
		longHTTPClient: &http.Client{Timeout: 2 * time.Second},
	}
	done := make(chan error, 1)
	go func() { done <- c.PostTeleporter([]byte("test"), nil) }()
	<-started
	select {
	case err := <-done:
		close(release)
		t.Fatalf("import returned before stream ended: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	require.NoError(t, <-done)
}

func TestGravityWaitsForCompletionOnLongClient(t *testing.T) {
	started := make(chan bool, 1)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		started <- r.Close
		<-release
		_, _ = w.Write([]byte("completed"))
	}))
	defer server.Close()
	u, err := url.Parse(server.URL)
	require.NoError(t, err)
	logger := log.With().Logger()
	c := &client{
		piHole:         model.PiHole{URL: u},
		auth:           auth{sid: "test", valid: true},
		logger:         &logger,
		httpClient:     &http.Client{Timeout: 10 * time.Millisecond},
		longHTTPClient: &http.Client{Timeout: 2 * time.Second},
	}
	done := make(chan error, 1)
	go func() { done <- c.PostRunGravity() }()
	require.True(t, <-started, "gravity request should not be pooled")
	select {
	case err := <-done:
		close(release)
		t.Fatalf("gravity returned before stream ended: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	require.NoError(t, <-done)
}
