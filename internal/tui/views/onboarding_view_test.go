package views

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestOnboardingView_Progress(t *testing.T) {
	ov := NewOnboardingView()
	if ov.step != 0 {
		t.Error("expected step 0")
	}
	ov.Update(fakeKeyMsg("down"))
	if ov.step != 1 {
		t.Error("expected step 1 after down")
	}
	ov.Update(fakeKeyMsg("q"))
	if !ov.IsFinished() {
		t.Error("expected finished after q")
	}
}

// Helper para simular mensajes de teclado
func fakeKeyMsg(key string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
}
