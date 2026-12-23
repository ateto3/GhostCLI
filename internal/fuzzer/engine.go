package fuzzer

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ghostcli/ghostcli/internal/proxy"
)

// Position representa dónde inyectar un payload.
type Position struct {
	Type string // "param", "header", "body", "url"
	Name string // nombre del parámetro o cabecera
}

// FuzzConfig define una tarea de fuzzing.
type FuzzConfig struct {
	BaseRequest *proxy.Request
	Payloads    []string
	Positions   []Position
	Mode        string // "sniper", "batteringram", "pitchfork", "clusterbomb"
	Concurrency int
	RateLimit   time.Duration // delay entre peticiones (0 = sin límite)
	ProxyURL    string
	UserAgent   string
}

// FuzzResult contiene el resultado de un intento de fuzzing.
type FuzzResult struct {
	Payload    string
	StatusCode int
	BodyLength int
	Error      error
}

// Engine ejecuta tareas de fuzzing.
type Engine struct {
	mu       sync.Mutex
	sessions map[string]*FuzzSession
}

// FuzzSession representa una sesión de fuzzing en curso.
type FuzzSession struct {
	ID        string
	Config    FuzzConfig
	Results   []FuzzResult
	Progress  int
	Total     int
	Completed bool
}

// NewEngine crea un nuevo motor de fuzzing.
func NewEngine() *Engine {
	return &Engine{
		sessions: make(map[string]*FuzzSession),
	}
}

// StartSession inicia una nueva sesión de fuzzing.
func (e *Engine) StartSession(cfg FuzzConfig) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	sessionID := fmt.Sprintf("fuzz_%d", time.Now().UnixNano())
	session := &FuzzSession{
		ID:     sessionID,
		Config: cfg,
		Total:  len(cfg.Payloads),
	}
	// Default rate limit if not set
	if cfg.RateLimit == 0 {
		cfg.RateLimit = 50 * time.Millisecond
	}
	e.sessions[sessionID] = session

	go e.runSession(sessionID)
	return sessionID, nil
}

// GetSession devuelve el estado de una sesión.
func (e *Engine) GetSession(id string) (*FuzzSession, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	s, ok := e.sessions[id]
	if !ok {
		return nil, fmt.Errorf("sesión no encontrada: %s", id)
	}
	return s, nil
}

func (e *Engine) runSession(sessionID string) {
	e.mu.Lock()
	session := e.sessions[sessionID]
	e.mu.Unlock()

	for i, payload := range session.Config.Payloads {
		req := cloneRequest(session.Config.BaseRequest)
		applyPayload(req, session.Config.Positions, payload)

		if session.Config.UserAgent != "" {
			req.Headers["User-Agent"] = session.Config.UserAgent
		}

		var resp *proxy.Response
		var err error

		if session.Config.ProxyURL != "" {
			resp, err = proxy.SendRequestWithProxy(req, session.Config.ProxyURL)
		} else {
			resp, err = proxy.SendRequest(req)
		}

		result := FuzzResult{Payload: payload}
		if err != nil {
			result.Error = err
		} else {
			result.StatusCode = resp.StatusCode
			result.BodyLength = len(resp.Body)
		}

		e.mu.Lock()
		session.Results = append(session.Results, result)
		session.Progress = i + 1
		e.mu.Unlock()

		if session.Config.RateLimit > 0 {
			time.Sleep(session.Config.RateLimit)
		}
	}

	e.mu.Lock()
	session.Completed = true
	e.mu.Unlock()
}

func cloneRequest(req *proxy.Request) *proxy.Request {
	clone := *req
	clone.Headers = make(map[string]string)
	for k, v := range req.Headers {
		clone.Headers[k] = v
	}
	clone.Body = make([]byte, len(req.Body))
	copy(clone.Body, req.Body)
	return &clone
}

// applyPayload inyecta el payload en todas las posiciones marcadas de la petición.
func applyPayload(req *proxy.Request, positions []Position, payload string) {
	// Reemplazar en URL si hay marcadores
	if strings.Contains(req.URL, "{{MARKER}}") {
		req.URL = replaceMarker(req.URL, payload)
	}
	// Reemplazar en cada cabecera marcada
	for k, v := range req.Headers {
		if strings.Contains(v, "{{MARKER}}") {
			req.Headers[k] = replaceMarker(v, payload)
		}
	}
	// Reemplazar en el body
	if strings.Contains(string(req.Body), "{{MARKER}}") {
		req.Body = []byte(replaceMarker(string(req.Body), payload))
	}
}

// extractMarkers busca todas las posiciones marcadas con §...§ en un texto.
// Devuelve el texto con marcadores reemplazados por {{MARKER}} y la lista de marcadores.
func ExtractMarkers(raw string) (string, []string) {
	var markers []string
	for {
		start := strings.Index(raw, "§")
		if start == -1 {
			break
		}
		end := strings.Index(raw[start+1:], "§")
		if end == -1 {
			break
		}
		end += start + 1
		markers = append(markers, raw[start+1:end])
		raw = raw[:start] + "{{MARKER}}" + raw[end+1:]
	}
	return raw, markers
}

// replaceMarker reemplaza todas las apariciones de {{MARKER}} en raw por el payload.
func replaceMarker(raw, payload string) string {
	return strings.ReplaceAll(raw, "{{MARKER}}", payload)
}
