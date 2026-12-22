package httpclient

import (
	"crypto/tls"
	"net/http"
)

func NoRedirects(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func NewTransport(skipTLSVerification bool) *http.Transport {
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		panic("http.DefaultTransport is not an *http.Transport")
	}
	transport := base.Clone()
	transport.TLSClientConfig = &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: skipTLSVerification,
	}
	return transport
}
