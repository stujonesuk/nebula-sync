package config

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/kelseyhightower/envconfig"

	"github.com/lovelaze/nebula-sync/internal/httpclient"
	"github.com/lovelaze/nebula-sync/internal/httpdebug"
)

type Client struct {
	SkipTLSVerification bool  `default:"false" envconfig:"CLIENT_SKIP_TLS_VERIFICATION"`
	RetryDelay          int64 `default:"1"     envconfig:"CLIENT_RETRY_DELAY_SECONDS"`
	Timeout             int64 `default:"20"    envconfig:"CLIENT_TIMEOUT_SECONDS"`
	LongTimeout         int64 `default:"300"   envconfig:"CLIENT_LONG_TIMEOUT_SECONDS"`
}

func (c *Config) loadClient() error {
	client := Client{}

	if err := envconfig.Process("", &client); err != nil {
		return fmt.Errorf("client env vars: %w", err)
	}
	if client.LongTimeout < 1 || client.LongTimeout > (1<<63-1)/int64(time.Second) {
		return errors.New("CLIENT_LONG_TIMEOUT_SECONDS must be a positive duration representable in seconds")
	}

	c.Client = &client

	return nil
}

func (c *Client) NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout:       time.Duration(c.Timeout) * time.Second,
		Transport:     httpdebug.Wrap(httpclient.NewTransport(c.SkipTLSVerification)),
		CheckRedirect: httpclient.NoRedirects,
	}
}

func (c *Client) String() string {
	return fmt.Sprintf("%+v", *c)
}
