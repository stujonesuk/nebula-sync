package httpdebug_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lovelaze/nebula-sync/internal/config"
	"github.com/lovelaze/nebula-sync/internal/health"
	"github.com/lovelaze/nebula-sync/internal/webhook"
)

func TestClientsEmitDiagnosticsToStdout(t *testing.T) {
	t.Setenv("DEBUG", "true")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Debug-Test", r.URL.Path)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("diagnostic body"))
	}))
	defer server.Close()

	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	old := os.Stdout
	os.Stdout = writer                    //nolint:reassign // Capture the actual stdout diagnostics.
	t.Cleanup(func() { os.Stdout = old }) //nolint:reassign // Restore stdout on failure.
	done := make(chan string, 1)
	go func() {
		var output bytes.Buffer
		_, _ = io.Copy(&output, reader)
		done <- output.String()
	}()

	client := (&config.Client{Timeout: 5}).NewHTTPClient()
	resp, err := client.Get(server.URL + "/pihole")
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	webhook.NewClient(&config.WebhookSettings{Success: config.WebhookRequest{
		URL: server.URL + "/webhook", Method: http.MethodPost, Body: "webhook body",
	}}).OnSuccess()
	require.Error(t, health.Check(server.URL+"/health"))

	require.NoError(t, writer.Close())
	os.Stdout = old //nolint:reassign // Restore stdout before asserting the captured output.
	output := <-done
	require.NoError(t, reader.Close())
	for _, value := range []string{"/pihole", "/webhook", "/health", "webhook body", "diagnostic body", "X-Debug-Test"} {
		require.Contains(t, output, value)
	}
}
