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

// AnthropicClient implementa la interfaz para la API de Anthropic Claude
type AnthropicClient struct {
	apiKey    string
	model     string // ej. "claude-3-5-sonnet-20241022"
	baseURL   string
	timeout   time.Duration
	maxTokens int
}

// AnthropicMessage representa un mensaje en la API de Anthropic
type AnthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// AnthropicRequest representa una petición a la API de Anthropic
type AnthropicRequest struct {
	Model       string             `json:"model"`
	MaxTokens   int                `json:"max_tokens"`
	Messages    []AnthropicMessage `json:"messages"`
	System      string             `json:"system,omitempty"`
	Temperature float64            `json:"temperature,omitempty"`
}

// AnthropicResponse representa una respuesta de la API de Anthropic
type AnthropicResponse struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StopReason string `json:"stop_reason"`
	Usage      struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// NewAnthropicClient crea un nuevo cliente para la API de Anthropic
func NewAnthropicClient(apiKey, model string) *AnthropicClient {
	return &AnthropicClient{
		apiKey:    apiKey,
		model:     model,
		baseURL:   "https://api.anthropic.com/v1/messages",
		timeout:   60 * time.Second,
		maxTokens: 4096,
	}
}

// SetTimeout configura el timeout para las peticiciones
func (c *AnthropicClient) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
}

// SetMaxTokens configura el máximo de tokens para la respuesta
func (c *AnthropicClient) SetMaxTokens(maxTokens int) {
	c.maxTokens = maxTokens
}

// Execute envía un prompt a Anthropic Claude y devuelve la respuesta
func (c *AnthropicClient) Execute(prompt string, baseReq *proxy.Request) (string, error) {
	// Construir el contexto de la petición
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

	// Construir la petición a Anthropic
	reqBody := AnthropicRequest{
		Model: c.model,
		Messages: []AnthropicMessage{
			{
				Role:    "user",
				Content: fullPrompt,
			},
		},
		MaxTokens:   c.maxTokens,
		System:      "Eres un experto en pentesting y seguridad web. Genera planes de ataque JSON válidos.",
		Temperature: 0.1,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("error codificando petición: %w", err)
	}

	client := &http.Client{Timeout: c.timeout}
	req, err := http.NewRequest("POST", c.baseURL, bytes.NewReader(jsonBody))
	if err != nil {
		return "", fmt.Errorf("error creando petición HTTP: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("anthropic-dangerous-direct-browser-access", "true")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error llamando a Anthropic API (timeout %v): %w", c.timeout, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Anthropic API devolvió %d: %s", resp.StatusCode, string(body))
	}

	var result AnthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("error decodificando respuesta: %w", err)
	}

	if len(result.Content) == 0 {
		return "", fmt.Errorf("Anthropic no devolvió contenido")
	}

	response := result.Content[0].Text

	// Limpiar posibles markdown
	response = strings.TrimSpace(response)
	response = strings.TrimPrefix(response, "```json")
	response = strings.TrimPrefix(response, "```")
	response = strings.TrimSuffix(response, "```")
	response = strings.TrimSpace(response)

	return response, nil
}

// ExecuteSimple envía un prompt simple sin contexto de petición
func (c *AnthropicClient) ExecuteSimple(prompt string) (string, error) {
	reqBody := AnthropicRequest{
		Model: c.model,
		Messages: []AnthropicMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		MaxTokens:   c.maxTokens,
		Temperature: 0.7,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("error codificando petición: %w", err)
	}

	client := &http.Client{Timeout: c.timeout}
	req, err := http.NewRequest("POST", c.baseURL, bytes.NewReader(jsonBody))
	if err != nil {
		return "", fmt.Errorf("error creando petición HTTP: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error llamando a Anthropic API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Anthropic API devolvió %d: %s", resp.StatusCode, string(body))
	}

	var result AnthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("error decodificando respuesta: %w", err)
	}

	if len(result.Content) == 0 {
		return "", fmt.Errorf("Anthropic no devolvió contenido")
	}

	return result.Content[0].Text, nil
}

// ValidateKey verifica si la API key es válida
func (c *AnthropicClient) ValidateKey() error {
	reqBody := AnthropicRequest{
		Model: c.model,
		Messages: []AnthropicMessage{
			{
				Role:    "user",
				Content: "Hello",
			},
		},
		MaxTokens: 10,
	}

	jsonBody, _ := json.Marshal(reqBody)

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("POST", c.baseURL, bytes.NewReader(jsonBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("API key inválida (status %d)", resp.StatusCode)
	}

	return nil
}
