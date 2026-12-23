package workspace

import (
	"os"
	"testing"
)

func TestManager_CreateListUseRemove(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	m, err := NewManager()
	if err != nil {
		t.Fatal(err)
	}

	// Crear workspaces
	if err := m.Create("alpha"); err != nil {
		t.Fatal(err)
	}
	if err := m.Create("beta"); err != nil {
		t.Fatal(err)
	}

	// Listar
	names, err := m.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 {
		t.Errorf("esperaba 2 workspaces, obtuve %d", len(names))
	}

	// Usar alpha
	if err := m.Use("alpha"); err != nil {
		t.Fatal(err)
	}
	cur, _ := m.Current()
	if cur != "alpha" {
		t.Errorf("workspace activo incorrecto: %s", cur)
	}

	// Verificar directorios de sesiones
	sessionsDir := m.SessionsDir("alpha")
	if _, err := os.Stat(sessionsDir); os.IsNotExist(err) {
		t.Error("falta directorio de sesiones")
	}

	// Eliminar beta
	if err := m.Remove("beta"); err != nil {
		t.Fatal(err)
	}
	names, _ = m.List()
	if len(names) != 1 {
		t.Errorf("esperaba 1 workspace, obtuve %d", len(names))
	}
}
