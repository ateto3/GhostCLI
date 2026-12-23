package routing

import (
	"testing"
)

func TestTorDialer_Invalid(t *testing.T) {
	dialer, err := TorDialer("invalid:9999")
	if err != nil {
		t.Logf("expected no immediate error, got: %v", err)
	}
	if dialer == nil {
		t.Error("dialer should not be nil")
	}
}

func TestNewTorClient(t *testing.T) {
	client, err := NewTorClient("127.0.0.1:9999")
	if err != nil {
		t.Logf("expected no immediate error, got: %v", err)
	}
	if client == nil {
		t.Error("client should not be nil")
	}
}

func TestNewCustomProxyClient(t *testing.T) {
	client, err := NewCustomProxyClient("http://invalid-proxy:9999")
	if err != nil {
		t.Fatal(err)
	}
	if client == nil {
		t.Error("expected client")
	}
}
