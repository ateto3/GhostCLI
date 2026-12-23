package tui

import (
	"testing"
)

func TestKeyMap_Matches(t *testing.T) {
	if !Matches("q", DefaultKeyMap.Quit) {
		t.Error("q should match quit")
	}
	if Matches("x", DefaultKeyMap.Quit) {
		t.Error("x should not match quit")
	}
	if !Matches("?", DefaultKeyMap.Help) {
		t.Error("? should match help")
	}
}
