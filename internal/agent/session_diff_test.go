package agent

import (
	"testing"

	"github.com/ghostcli/ghostcli/internal/proxy"
)

func TestCompareSessions_ModifiedRequest(t *testing.T) {
	a := &Session{
		Requests: []proxy.Request{
			{Method: "GET", URL: "http://example.com", Headers: map[string]string{"X": "1"}, Body: []byte("old")},
		},
		Responses: []proxy.Response{
			{StatusCode: 200, Body: []byte("same")},
		},
	}
	b := &Session{
		Requests: []proxy.Request{
			{Method: "POST", URL: "http://example.com", Headers: map[string]string{"X": "2"}, Body: []byte("new")},
		},
		Responses: []proxy.Response{
			{StatusCode: 201, Body: []byte("same")},
		},
	}

	result := CompareSessions(a, b, "a.ghost", "b.ghost")
	if len(result.Changes) == 0 {
		t.Error("esperaba cambios")
	}

	hasMethodChange := false
	hasStatusChange := false
	for _, c := range result.Changes {
		if c.Field == "request.method" && c.Old == "GET" && c.New == "POST" {
			hasMethodChange = true
		}
		if c.Field == "response.status" && c.Old == "200" && c.New == "201" {
			hasStatusChange = true
		}
	}
	if !hasMethodChange {
		t.Error("falta cambio de método")
	}
	if !hasStatusChange {
		t.Error("falta cambio de status")
	}
}
