package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ghostcli/ghostcli/internal/proxy"
)

// Sandbox traduce lenguaje natural a acciones de GhostCLI.
type Sandbox struct {
	llmEndpoint  string // URL de Ollama (http://localhost:11434/api/generate)
	model        string // ej. "mistral"
	timeout      time.Duration
	anthropic    *AnthropicClient // Cliente de Anthropic Claude
	useAnthropic bool             // Usar Anthropic en lugar de Ollama
}

func NewSandbox(endpoint, model string) *Sandbox {
	return &Sandbox{
		llmEndpoint: endpoint,
		model:       model,
		timeout:     30 * time.Second,
	}
}

// GetSuggestions pide al LLM sugerencias en texto plano (JSON crudo).
func (s *Sandbox) GetSuggestions(prompt string, baseReq *proxy.Request) (string, error) {
	if s.useAnthropic && s.anthropic != nil {
		return s.anthropic.Execute(prompt, baseReq)
	}
	return s.callOllama(prompt)
}

// Execute recibe un prompt del usuario y una petición base, y devuelve un plan de ataque en JSON.
func (s *Sandbox) Execute(prompt string, baseReq *proxy.Request) (*AttackPlan, error) {
	if s.useAnthropic && s.anthropic != nil {
		resp, err := s.anthropic.Execute(prompt, baseReq)
		if err != nil {
			return nil, err
		}
		plan, err := parsePlan(resp)
		if err == nil {
			PublishEvent("ai.sandbox.result", plan)
		}
		return plan, err
	}
	// Construir contexto de la petición
	context := map[string]any{
		"method":  baseReq.Method,
		"url":     baseReq.URL,
		"headers": baseReq.Headers,
		"body":    string(baseReq.Body),
	}
	ctxJSON, _ := json.Marshal(context)

	systemPrompt := `Eres GhostAI, el asistente de pentesting de GhostCLI. Genera ÚNICAMENTE el JSON del plan de ataque, sin markdown ni explicaciones.

Estructura del JSON:
{
  "steps": [
    {
      "action": "repeat",
      "modifications": { "method": "GET", "headers": {"X": "Y"}, "body": "..." }
    },
    {
      "action": "fuzz",
      "payloads": ["p1", "p2"],
      "positions": [{"type": "param", "name": "id"}, {"type": "header", "name": "User-Agent"}]
    }
  ]
}

Tipos de posición: "param", "header", "body", "url".

Ejemplos reales:
1. Usuario: "busca XSS en el parámetro search"
   {"steps":[{"action":"fuzz","payloads":["<script>alert(1)</script>","<img src=x onerror=alert(1)>"],"positions":[{"type":"param","name":"search"}]}]}

2. Usuario: "cambia el User-Agent a iPhone y fuzzea el ID con números"
   {"steps":[{"action":"repeat","modifications":{"headers":{"User-Agent":"Mozilla/5.0 (iPhone..."}}},{"action":"fuzz","payloads":["1","2","100"],"positions":[{"type":"param","name":"id"}]}]}

Petición actual:
%s

Instrucción del usuario:
%s

Responde solo con el JSON.`

	fullPrompt := fmt.Sprintf(systemPrompt, string(ctxJSON), prompt)

	// Llamar a Ollama
	resp, err := s.callOllama(fullPrompt)
	if err != nil {
		return nil, err
	}

	// Limpiar posibles markdown
	resp = strings.TrimSpace(resp)
	resp = strings.TrimPrefix(resp, "```json")
	resp = strings.TrimPrefix(resp, "```")
	resp = strings.TrimSuffix(resp, "```")
	resp = strings.TrimSpace(resp)

	var plan AttackPlan
	if err := json.Unmarshal([]byte(resp), &plan); err != nil {
		return nil, fmt.Errorf("error parseando plan: %w\nRespuesta del LLM: %s", err, resp)
	}
	return &plan, nil
}

func (s *Sandbox) callOllama(prompt string) (string, error) {
	reqBody := map[string]any{
		"model":  s.model,
		"prompt": prompt,
		"stream": false,
		"options": map[string]any{
			"temperature": 0.1,
			"num_predict": 500,
		},
	}
	jsonBody, _ := json.Marshal(reqBody)

	client := &http.Client{Timeout: s.timeout}
	req, err := http.NewRequest("POST", s.llmEndpoint, bytes.NewReader(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error llamando a Ollama (timeout %v): %w", s.timeout, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Ollama devolvió %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	response, ok := result["response"].(string)
	if !ok || response == "" {
		return "", fmt.Errorf("Ollama no devolvió respuesta")
	}
	return strings.TrimSpace(response), nil
}

func parsePlan(raw string) (*AttackPlan, error) {
	// Limpiar posibles markdown
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var plan AttackPlan
	if err := json.Unmarshal([]byte(cleaned), &plan); err != nil {
		return nil, fmt.Errorf("error parseando plan: %w\nRespuesta del LLM: %s", err, cleaned)
	}
	return &plan, nil
}
