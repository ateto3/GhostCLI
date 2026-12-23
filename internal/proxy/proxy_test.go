package proxy

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

func TestProxyEngine_HTTP(t *testing.T) {
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello from target"))
	}))
	defer targetServer.Close()

	caCert, caKey := "test_ca.crt", "test_ca.key"
	defer os.Remove(caCert)
	defer os.Remove(caKey)

	cm, err := NewCertManager(caCert, caKey)
	if err != nil {
		t.Fatalf("CertManager error: %v", err)
	}

	engine := NewProxyEngine(cm, &DefaultInterceptor{})
	proxyServer := httptest.NewServer(engine.Server.Handler)
	defer proxyServer.Close()

	proxyURL, _ := url.Parse(proxyServer.URL)
	client := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
		Timeout:   5 * time.Second,
	}

	req, _ := http.NewRequest("GET", targetServer.URL, nil)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}
}
