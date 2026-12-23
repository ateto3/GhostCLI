package agent

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ghostcli/ghostcli/internal/proxy"
)

// getStreamBus devuelve el bus global de eventos.
func getStreamBus() *streamEventBus {
	busOnce.Do(func() {
		busInstance = &streamEventBus{writer: io.Discard} // sin salida hasta que se configure
	})
	return busInstance
}

// SetStreamOutput establece el destino de los eventos del stream.
// Debe llamarse en main antes de iniciar el proxy.
// PublishStreamEvent emite una notificación JSON-RPC al bus.
func PublishStreamEvent(method string, params any) {
	bus := getStreamBus()
	bus.mu.Lock()
	defer bus.mu.Unlock()

	if bus.writer == nil {
		return
	}

	event := StreamEvent{
		JSONRPC:   "2.0",
		Method:    method,
		Params:    params,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	data, err := json.Marshal(event)
	if err != nil {
		return
	}

	fmt.Fprintln(bus.writer, string(data))
}

// StreamInterceptor implementa proxy.Interceptor y emite eventos JSON-RPC
// por el bus de stream para que scripts y agentes de IA los procesen.
type StreamInterceptor struct{}

// NewStreamInterceptor crea un nuevo StreamInterceptor.
func NewStreamInterceptor() *StreamInterceptor {
	return &StreamInterceptor{}
}

// OnRequest intercepta peticiones y emite proxy.onRequest.
func (s *StreamInterceptor) OnRequest(req *proxy.Request) (*proxy.Request, error) {
	clone := *req
	clone.Body = optimizeBodyForAI(req.Headers, req.Body)
	PublishStreamEvent("proxy.onRequest", clone)
	return req, nil
}

// OnResponse intercepta respuestas y emite proxy.onResponse.
func (s *StreamInterceptor) OnResponse(res *proxy.Response) (*proxy.Response, error) {
	clone := *res
	clone.Body = optimizeBodyForAI(res.Headers, res.Body)
	PublishStreamEvent("proxy.onResponse", clone)
	return res, nil
}

// optimizeBodyForAI evita saturar al agente con binarios y cuerpos gigantes.
func optimizeBodyForAI(headers map[string]string, body []byte) []byte {
	if len(body) == 0 {
		return body
	}

	// Comprobar Content-Type de forma heurística.
	cType := ""
	for k, v := range headers {
		if strings.ToLower(k) == "content-type" {
			cType = strings.ToLower(v)
			break
		}
	}

	isText := strings.Contains(cType, "text") ||
		strings.Contains(cType, "json") ||
		strings.Contains(cType, "xml") ||
		strings.Contains(cType, "javascript") ||
		strings.Contains(cType, "form-urlencoded")

	if !isText && !utf8.Valid(body) {
		return []byte(fmt.Sprintf("<Binary or unknown data omitted: %d bytes>", len(body)))
	}

	// Truncar a 10 KB para respetar límites de contexto de LLMs.
	const maxContextLen = 10 * 1024
	if len(body) > maxContextLen {
		truncated := string(body[:maxContextLen]) + fmt.Sprintf("\n...<Truncated to save AI context tokens, total %d bytes>", len(body))
		return []byte(truncated)
	}

	return body
}
