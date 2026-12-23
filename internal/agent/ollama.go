package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"time"
)

type Model struct {
	Name  string `json:"name"`
	Model string `json:"model"`
}

func EnsureOllama() error {
	if isOllamaRunning() {
		return nil
	}
	cmd := exec.Command("ollama", "serve")
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("Ollama no está instalado o no se puede iniciar")
	}
	for i := 0; i < 20; i++ {
		if isOllamaRunning() {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("Ollama tardó demasiado tiempo en iniciar. Revisa 'ollama serve' manualmente")
}

func isOllamaRunning() bool {
	resp, err := http.Get("http://localhost:11434/api/tags")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}

func HasModel(model string) bool {
	resp, err := http.Get("http://localhost:11434/api/tags")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var result []Model
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false
	}
	for _, m := range result {
		if m.Name == model || m.Model == model {
			return true
		}
	}
	return false
}
