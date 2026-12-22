package httpclient

import (
	"crypto/tls"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewTransport(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://proxy.example:3128")
	t.Setenv("NO_PROXY", "direct.example")
	transport := NewTransport(false)
	require.Equal(t, uint16(tls.VersionTLS12), transport.TLSClientConfig.MinVersion)
	require.False(t, transport.TLSClientConfig.InsecureSkipVerify)
	require.Equal(t, http.DefaultTransport.(*http.Transport).IdleConnTimeout, transport.IdleConnTimeout)

	req, err := http.NewRequest(http.MethodGet, "http://remote.example/", nil)
	require.NoError(t, err)
	proxy, err := transport.Proxy(req)
	require.NoError(t, err)
	require.Equal(t, "http://proxy.example:3128", proxy.String())

	req, err = http.NewRequest(http.MethodGet, "http://direct.example/", nil)
	require.NoError(t, err)
	proxy, err = transport.Proxy(req)
	require.NoError(t, err)
	require.Nil(t, proxy)

	require.True(t, NewTransport(true).TLSClientConfig.InsecureSkipVerify)
}
