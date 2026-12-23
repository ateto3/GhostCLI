package routing

import (
	"net/http"
	"time"

	"golang.org/x/net/proxy"
)

// TorDialer crea un dialer SOCKS5 que enruta a través de Tor (127.0.0.1:9050 por defecto).
func TorDialer(socksAddr string) (proxy.Dialer, error) {
	if socksAddr == "" {
		socksAddr = "127.0.0.1:9050"
	}
	dialer, err := proxy.SOCKS5("tcp", socksAddr, nil, proxy.Direct)
	if err != nil {
		return nil, err
	}
	return dialer, nil
}

// NewTorClient crea un http.Client que usa Tor.
func NewTorClient(socksAddr string) (*http.Client, error) {
	dialer, err := TorDialer(socksAddr)
	if err != nil {
		return nil, err
	}
	transport := &http.Transport{
		Dial: dialer.Dial,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}
	return client, nil
}
