package config

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_LoadClient(t *testing.T) {
	conf := Config{}

	t.Setenv("CLIENT_SKIP_TLS_VERIFICATION", "true")
	t.Setenv("CLIENT_TIMEOUT_SECONDS", "45")
	t.Setenv("CLIENT_RETRY_DELAY_SECONDS", "5")

	err := conf.loadClient()
	require.NoError(t, err)

	assert.True(t, conf.Client.SkipTLSVerification)
	assert.Equal(t, int64(45), conf.Client.Timeout)
	assert.Equal(t, int64(5), conf.Client.RetryDelay)
	assert.Equal(t, int64(300), conf.Client.LongTimeout)
}

func TestClientRejectsRedirect(t *testing.T) {
	called := false
	destination := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))
	defer destination.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destination.URL, http.StatusTemporaryRedirect)
	}))
	defer source.Close()
	client := (&Client{Timeout: 5}).NewHTTPClient()
	resp, err := client.Get(source.URL)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusTemporaryRedirect, resp.StatusCode)
	assert.False(t, called)
}

func TestConfig_LoadClientLongTimeout(t *testing.T) {
	conf := Config{}
	t.Setenv("CLIENT_LONG_TIMEOUT_SECONDS", "900")
	require.NoError(t, conf.loadClient())
	assert.Equal(t, int64(900), conf.Client.LongTimeout)
	t.Setenv("CLIENT_LONG_TIMEOUT_SECONDS", "0")
	require.ErrorContains(t, conf.loadClient(), "CLIENT_LONG_TIMEOUT_SECONDS")
}

func TestClient_NewHTTPClient_TLSMinVersion(t *testing.T) {
	t.Setenv("DEBUG", "false")
	client := &Client{SkipTLSVerification: false, Timeout: 20}

	httpClient := client.NewHTTPClient()
	transport, ok := httpClient.Transport.(*http.Transport)
	require.True(t, ok)
	require.NotNil(t, transport.TLSClientConfig)
	assert.Equal(t, uint16(tls.VersionTLS12), transport.TLSClientConfig.MinVersion)
	assert.False(t, transport.TLSClientConfig.InsecureSkipVerify)
	assert.NotNil(t, transport.Proxy)
}
