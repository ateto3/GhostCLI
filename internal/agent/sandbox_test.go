package agent

import (
	"testing"
)

func TestSandbox_ParsePlan(t *testing.T) {
	raw := `{"steps": [{"action": "repeat", "modifications": {"method": "GET"}}]}`
	plan, err := parsePlan(raw)
	if err != nil {
		t.Fatalf("parsePlan error: %v", err)
	}
	if len(plan.Steps) != 1 {
		t.Errorf("Expected 1 step, got %d", len(plan.Steps))
	}
}
