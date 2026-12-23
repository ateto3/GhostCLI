package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

const (
	baseDir         = "ghostcli/workspaces"
	currentFileName = "CURRENT"
)

// Manager gestiona workspaces locales en ~/.ghostcli/workspaces.
type Manager struct {
	home string
}

// NewManager crea un Manager usando el home del usuario.
func NewManager() (*Manager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return &Manager{home: home}, nil
}

// base devuelve la ruta raíz de workspaces.
func (m *Manager) base() string {
	return filepath.Join(m.home, baseDir)
}

// Create crea un workspace nuevo y sus subdirectorios.
func (m *Manager) Create(name string) error {
	if name == "" {
		return fmt.Errorf("workspace name cannot be empty")
	}
	wsPath := m.path(name)
	for _, sub := range []string{"sessions", "reports", "notes"} {
		if err := os.MkdirAll(filepath.Join(wsPath, sub), 0700); err != nil {
			return err
		}
	}
	return nil
}

// path devuelve la ruta del workspace.
func (m *Manager) path(name string) string {
	return filepath.Join(m.base(), name)
}

// SessionsDir devuelve la carpeta sessions de un workspace.
func (m *Manager) SessionsDir(name string) string {
	return filepath.Join(m.path(name), "sessions")
}

// ReportsDir devuelve la carpeta reports de un workspace.
func (m *Manager) ReportsDir(name string) string {
	return filepath.Join(m.path(name), "reports")
}

// List devuelve los nombres de workspaces existentes.
func (m *Manager) List() ([]string, error) {
	entries, err := os.ReadDir(m.base())
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// Current devuelve el workspace activo.
func (m *Manager) Current() (string, error) {
	data, err := os.ReadFile(filepath.Join(m.base(), currentFileName))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Use establece el workspace activo.
func (m *Manager) Use(name string) error {
	if _, err := os.Stat(m.path(name)); err != nil {
		return fmt.Errorf("workspace '%s' does not exist", name)
	}
	os.MkdirAll(m.base(), 0700)
	return os.WriteFile(filepath.Join(m.base(), currentFileName), []byte(name), 0600)
}

// Remove elimina un workspace completo.
func (m *Manager) Remove(name string) error {
	current, _ := m.Current()
	if current == name {
		return fmt.Errorf("cannot remove active workspace")
	}
	return os.RemoveAll(m.path(name))
}
