// internal/agent/history.go
package agent

import (
	"sync"

	"github.com/ghostcli/ghostcli/internal/plugin"
	"github.com/ghostcli/ghostcli/internal/proxy"
)

// HistoryInterceptor almacena peticiones y respuestas interceptadas
// para que el servidor MCP pueda consultarlas.
type HistoryInterceptor struct {
	mu            sync.RWMutex
	requests      []*proxy.Request
	responses     []*proxy.Response
	max           int
	PluginRuntime *plugin.Runtime
}

// NewHistoryInterceptor crea un nuevo interceptor con historial.
func NewHistoryInterceptor(max int) *HistoryInterceptor {
	return &HistoryInterceptor{max: max}
}

func (h *HistoryInterceptor) OnRequest(req *proxy.Request) (*proxy.Request, error) {
	// Ejecutar plugins
	if h.PluginRuntime != nil {
		newReq, _, err := h.PluginRuntime.RunHooks(plugin.HookOnRequest, req, nil)
		if err == nil && newReq != nil {
			req = newReq
		}
	}
	// Almacenar en historial
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.requests) >= h.max {
		h.requests = h.requests[1:]
	}
	h.requests = append(h.requests, req)
	return req, nil
}

func (h *HistoryInterceptor) OnResponse(resp *proxy.Response) (*proxy.Response, error) {
	// Ejecutar plugins
	if h.PluginRuntime != nil {
		_, newResp, err := h.PluginRuntime.RunHooks(plugin.HookOnResponse, nil, resp)
		if err == nil && newResp != nil {
			resp = newResp
		}
	}
	// Almacenar en historial
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.responses) >= h.max {
		h.responses = h.responses[1:]
	}
	h.responses = append(h.responses, resp)
	return resp, nil
}

// En internal/agent/history.go
func (h *HistoryInterceptor) ListResponses() []*proxy.Response {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]*proxy.Response, len(h.responses))
	copy(out, h.responses)
	return out
}

// ListRequests devuelve una copia de las peticiones recientes.
func (h *HistoryInterceptor) ListRequests() []*proxy.Request {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]*proxy.Request, len(h.requests))
	copy(out, h.requests)
	return out
}

// GetRequest busca una petición por ID.
func (h *HistoryInterceptor) GetRequest(id string) *proxy.Request {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, r := range h.requests {
		if r.ID == id {
			return r
		}
	}
	return nil
}
