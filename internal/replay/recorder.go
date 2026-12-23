package replay

import (
	"encoding/json"
	"os"
	"time"

	"github.com/ghostcli/ghostcli/internal/agent"
	"github.com/ghostcli/ghostcli/internal/proxy"
)

// Record guarda el historial de un interceptor en un archivo .ghost.
func Record(history *agent.HistoryInterceptor, filename string) error {
	reqs := history.ListRequests()
	resps := history.ListResponses()

	s := agent.Session{
		Timestamp: time.Now(),
		Requests:  make([]proxy.Request, len(reqs)),
		Responses: make([]proxy.Response, len(resps)),
	}
	for i, r := range reqs {
		s.Requests[i] = *r // copia superficial; si quieres copia profunda, copia también Headers y Body
	}
	for i, r := range resps {
		s.Responses[i] = *r
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// Load carga una sesión desde un archivo .ghost.
func Load(filename string) (*agent.Session, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var s agent.Session
	err = json.Unmarshal(data, &s)
	return &s, err
}
