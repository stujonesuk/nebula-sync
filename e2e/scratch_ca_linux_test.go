package e2e

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Set SCRATCH_CA_TEST_IMAGE to a locally built production image to run this test.
func TestScratchImageSystemCA(t *testing.T) {
	image := os.Getenv("SCRATCH_CA_TEST_IMAGE")
	if image == "" {
		t.Skip("set SCRATCH_CA_TEST_IMAGE to run the Docker CA integration test")
	}

	var apiRequests, webhookRequests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hook" {
			webhookRequests.Add(1)
		} else {
			apiRequests.Add(1)
		}
		http.Error(w, "test endpoint", http.StatusUnauthorized)
	}))
	defer server.Close()

	docker := func(args ...string) (string, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		output, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
		require.NoError(t, ctx.Err(), "docker command timed out: %s", output)
		return string(output), err
	}

	container, err := docker("create", image)
	require.NoError(t, err, container)
	container = strings.TrimSpace(container)
	t.Cleanup(func() {
		output, err := docker("rm", container)
		if err != nil {
			t.Errorf("remove test container: %s: %v", output, err)
		}
	})

	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0o755))
	bundlePath := filepath.Join(dir, "ca-certificates.crt")
	output, err := docker("cp", container+":/etc/ssl/certs/ca-certificates.crt", bundlePath)
	require.NoError(t, err, output)
	bundle, err := os.ReadFile(bundlePath)
	require.NoError(t, err)
	pool := x509.NewCertPool()
	require.True(t, pool.AppendCertsFromPEM(bundle), "production bundle must contain certificates")

	args := []string{
		"run", "--rm", "--network", "host",
		"-e", "PRIMARY=" + server.URL + "|test",
		"-e", "REPLICAS=" + server.URL + "|test",
		"-e", "FULL_SYNC=true",
		"-e", "CLIENT_RETRY_DELAY_SECONDS=0",
		"-e", "WEBHOOK_SYNC_FAILURE_URL=" + server.URL + "/hook",
	}
	untrustedOutput, err := docker(append(args, image)...)
	require.Error(t, err, untrustedOutput)
	require.Contains(t, untrustedOutput, "certificate signed by unknown authority")
	require.Zero(t, apiRequests.Load())
	require.Zero(t, webhookRequests.Load())

	bundle = append(bundle, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})...)
	require.NoError(t, os.WriteFile(bundlePath, bundle, 0o644))
	require.NoError(t, os.Chmod(bundlePath, 0o644))
	trustedArgs := append(append([]string{}, args...), "-v", bundlePath+":/etc/ssl/certs/ca-certificates.crt:ro", image)
	trustedOutput, err := docker(trustedArgs...)
	require.Error(t, err, trustedOutput) // The test endpoint deliberately rejects authentication.
	require.NotContains(t, trustedOutput, "certificate signed by unknown authority")
	require.Positive(t, apiRequests.Load(), "the TLS-verified Pi-hole request must reach the endpoint: %s", trustedOutput)
	require.Positive(t, webhookRequests.Load(), "the TLS-verified webhook must reach the endpoint: %s", trustedOutput)
}

func TestScratchImageHealthcheckPort(t *testing.T) {
	image := os.Getenv("SCRATCH_CA_TEST_IMAGE")
	if image == "" {
		t.Skip("set SCRATCH_CA_TEST_IMAGE to run the Docker healthcheck integration test")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	address, err := url.Parse(server.URL)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "run", "--rm", "--network", "host",
		"-e", "HEALTHCHECK_PORT="+address.Port(), image, "healthcheck")
	output, err := cmd.CombinedOutput()
	require.NoError(t, ctx.Err())
	require.NoError(t, err, string(output))
}
