package fuzzer

import (
	"testing"
	"time"

	"github.com/ghostcli/ghostcli/internal/proxy"
)

func TestEngine_StartSession(t *testing.T) {
	engine := NewEngine()
	config := FuzzConfig{
		BaseRequest: &proxy.Request{Method: "GET", URL: "http://example.com", Headers: map[string]string{}, Body: []byte{}},
		Payloads:    []string{"test", "test2"},
		Positions:   []Position{{Type: "param", Name: "id"}},
		Mode:        "sniper",
	}

	id, err := engine.StartSession(config)
	if err != nil {
		t.Fatalf("StartSession failed: %v", err)
	}
	if id == "" {
		t.Error("Session ID is empty")
	}

	// Esperar a que termine
	time.Sleep(1 * time.Second)
	session, err := engine.GetSession(id)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if !session.Completed {
		t.Error("Session did not complete")
	}
	if len(session.Results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(session.Results))
	}
}
