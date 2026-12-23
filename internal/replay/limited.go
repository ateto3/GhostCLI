package replay

import (
	"log"
	"os"
	"path/filepath"
	"sort"
)

// LimitedSessionStore guarda sesiones localmente pero solo permite un máximo de archivos.
type LimitedSessionStore struct {
	baseDir  string
	maxFiles int
}

func NewLimitedSessionStore(baseDir string) *LimitedSessionStore {
	os.MkdirAll(baseDir, 0755)
	return &LimitedSessionStore{baseDir: baseDir, maxFiles: 3}
}

func (s *LimitedSessionStore) Save(session []byte, filename string) error {
	path := filepath.Join(s.baseDir, filename)
	// Si se alcanzó el límite, eliminar la más antigua
	if s.countFiles() >= s.maxFiles {
		s.removeOldest()
	}
	return os.WriteFile(path, session, 0644)
}

func (s *LimitedSessionStore) Load(filename string) ([]byte, error) {
	return os.ReadFile(filepath.Join(s.baseDir, filename))
}

func (s *LimitedSessionStore) countFiles() int {
	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		log.Println(err)
	}
	count := 0
	for _, e := range entries {
		if !e.IsDir() {
			count++
		}
	}
	return count
}

func (s *LimitedSessionStore) removeOldest() {
	entries, _ := os.ReadDir(s.baseDir)
	var files []os.FileInfo
	for _, e := range entries {
		if !e.IsDir() {
			info, err := e.Info()
			if err == nil {
				files = append(files, info)
			} else {
				continue
			}
		}
	}
	if len(files) == 0 {
		return
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].ModTime().Before(files[j].ModTime())
	})
	os.Remove(filepath.Join(s.baseDir, files[0].Name()))
}
