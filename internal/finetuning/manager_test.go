package finetuning

import (
	"testing"
)

func TestNewModelManager(t *testing.T) {
	manager := NewModelManager("anthropic", "test-api-key")

	if manager == nil {
		t.Fatal("Expected non-nil manager")
	}

	if manager.anthropicClient == nil {
		t.Error("Expected Anthropic client to be configured")
	}
}

func TestModelManagerGetModel(t *testing.T) {
	manager := NewModelManager("anthropic", "test-api-key")

	// Try to get a non-existent model
	_, err := manager.GetModel("non-existent")
	if err == nil {
		t.Error("Expected error for non-existent model")
	}
}

func TestModelManagerGetActiveModels(t *testing.T) {
	manager := NewModelManager("anthropic", "test-api-key")

	models, err := manager.GetActiveModels()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(models) == 0 {
		t.Error("Expected at least one active model from default models")
	}
}

func TestModelManagerGetRecommendedModel(t *testing.T) {
	manager := NewModelManager("anthropic", "test-api-key")

	// Test XSS context
	model, err := manager.GetRecommendedModel("test for XSS vulnerability")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if model == nil {
		t.Error("Expected a recommended model")
	}
}

func TestGenerateModelID(t *testing.T) {
	id1 := generateModelID("test", "base")
	id2 := generateModelID("test", "base")

	if id1 == id2 {
		t.Error("Expected different IDs for same inputs")
	}
}
