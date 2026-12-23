package routing

import (
	"net/http"
	"net/url"
	"time"
)

// NewCustomProxyClient crea un cliente HTTP que usa un proxy HTTP/SOCKS5 genérico.
func NewCustomProxyClient(proxyURL string) (*http.Client, error) {
	proxyFunc := func(r *http.Request) (*url.URL, error) {
		return url.Parse(proxyURL)
	}
	transport := &http.Transport{
		Proxy: proxyFunc,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}
	return client, nil
}
