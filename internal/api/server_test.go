package api

import (
	"fmt"
	"net"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lovelaze/nebula-sync/internal/health"
	"github.com/lovelaze/nebula-sync/internal/sync"
)

func TestHealthListenerAndProbeUseConfiguredPort(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	t.Setenv("HEALTHCHECK_PORT", strconv.Itoa(port))

	configuredPort, err := health.Port()
	require.NoError(t, err)
	state := sync.NewState()
	state.OnSuccess()
	server := NewServer(state, configuredPort)
	httpServer := server.httpServer()
	require.Equal(t, fmt.Sprintf(":%d", port), httpServer.Addr)

	go func() { _ = httpServer.Serve(listener) }()
	t.Cleanup(func() { _ = httpServer.Close() })

	probePort, err := health.Port()
	require.NoError(t, err)
	require.NoError(t, health.Check(health.URL(probePort)))
}
