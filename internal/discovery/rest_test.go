package discovery

import (
	"testing"

	"github.com/ghostcli/ghostcli/internal/proxy"
)

func TestDiscoverREST(t *testing.T) {
	req := &proxy.Request{Method: "POST", URL: "https://api.example.com/v1/users/123"}
	ep := DiscoverREST(req)
	if ep.Path != "/v1/users/123" {
		t.Errorf("expected /v1/users/123, got %s", ep.Path)
	}
}

func TestMergeEndpoints(t *testing.T) {
	eps := []RESTEndpoint{
		{Method: "GET", Path: "/a"},
		{Method: "GET", Path: "/a"},
		{Method: "POST", Path: "/b"},
	}
	merged := MergeEndpoints(eps)
	if len(merged) != 2 {
		t.Errorf("expected 2 unique endpoints, got %d", len(merged))
	}
}
