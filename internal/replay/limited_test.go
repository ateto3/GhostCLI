package replay

import (
	"os"
	"testing"
)

func TestLimitedSessionStore_SaveLoad(t *testing.T) {
	dir := t.TempDir()
	store := NewLimitedSessionStore(dir)

	// Guardar y cargar
	store.Save([]byte("test-data"), "s1.ghost")
	data, err := store.Load("s1.ghost")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "test-data" {
		t.Error("data mismatch")
	}

	// Limite: 3 archivos, forzar eliminación del más antiguo
	store.Save([]byte("1"), "f1.ghost")
	store.Save([]byte("2"), "f2.ghost")
	store.Save([]byte("3"), "f3.ghost")
	store.Save([]byte("4"), "f4.ghost")
	files, _ := os.ReadDir(dir)
	if len(files) != 3 {
		t.Errorf("expected 3 files, got %d", len(files))
	}
}
