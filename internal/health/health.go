package health

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/lovelaze/nebula-sync/internal/httpdebug"
)

const DefaultPort = 8080

func Port() (int, error) {
	value, present := os.LookupEnv("HEALTHCHECK_PORT")
	if !present {
		return DefaultPort, nil
	}

	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("HEALTHCHECK_PORT must be an integer between 1 and 65535, got %q", value)
	}

	return port, nil
}

func URL(port int) string {
	return fmt.Sprintf("http://127.0.0.1:%d/health", port)
}

func Check(url string) error {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	client := *http.DefaultClient
	client.Transport = httpdebug.Wrap(client.Transport)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed: %s", resp.Status)
	}

	return nil
}
