package views

import (
	"testing"

	"github.com/ghostcli/ghostcli/internal/utils"
)

func TestSettingsView_Toggle(t *testing.T) {
	cfg := &utils.Config{BeginnerMode: true}
	sv := NewSettingsView(cfg)
	// Simular movimiento y edición
	sv.Update(fakeKeyMsg("down")) // Theme
	sv.Update(fakeKeyMsg("enter"))
	sv.Input.SetValue("light")
	sv.applyEdit()
	if cfg.Theme != "light" {
		t.Error("theme should be light")
	}
}
