package views

import (
	"testing"
)

func TestHelpView_ShowHide(t *testing.T) {
	hv := NewHelpView()
	if hv.IsVisible() {
		t.Error("should not be visible initially")
	}
	hv.Show("Test", "Content")
	if !hv.IsVisible() {
		t.Error("should be visible after Show")
	}
	hv.Hide()
	if hv.IsVisible() {
		t.Error("should not be visible after Hide")
	}
}
