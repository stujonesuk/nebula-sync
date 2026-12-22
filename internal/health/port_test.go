package health

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPort(t *testing.T) {
	original, present := os.LookupEnv("HEALTHCHECK_PORT")
	require.NoError(t, os.Unsetenv("HEALTHCHECK_PORT"))
	t.Cleanup(func() {
		if present {
			_ = os.Setenv("HEALTHCHECK_PORT", original) //nolint:usetesting // Restore an initially unset variable accurately.
		} else {
			_ = os.Unsetenv("HEALTHCHECK_PORT")
		}
	})
	port, err := Port()
	require.NoError(t, err)
	require.Equal(t, DefaultPort, port)

	for _, tc := range []struct {
		value string
		port  int
		valid bool
	}{
		{"1", 1, true},
		{"8081", 8081, true},
		{"65535", 65535, true},
		{"", 0, false},
		{"0", 0, false},
		{"65536", 0, false},
		{"-1", 0, false},
		{"abc", 0, false},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("HEALTHCHECK_PORT", tc.value)
			port, err := Port()
			if !tc.valid {
				require.ErrorContains(t, err, "HEALTHCHECK_PORT")
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.port, port)
		})
	}
}
