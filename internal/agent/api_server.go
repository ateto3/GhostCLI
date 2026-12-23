package agent

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/ghostcli/ghostcli/internal/fuzzer"
	"github.com/ghostcli/ghostcli/internal/proxy"
)

// APIServer expone las mismas herramientas que el MCP pero vía HTTP JSON-RPC.
type APIServer struct {
	history   *HistoryInterceptor
	proxyEng  *proxy.ProxyEngine
	discovery *DiscoveryInterceptor
	fuzzer    *fuzzer.Engine
}

func NewAPIServer(history *HistoryInterceptor, eng *proxy.ProxyEngine, discovery *DiscoveryInterceptor) *APIServer {
	return &APIServer{
		history:   history,
		proxyEng:  eng,
		discovery: discovery,
		fuzzer:    fuzzer.NewEngine(),
	}
}

// ListenAndServe inicia el servidor HTTP en la dirección dada.
func (s *APIServer) ListenAndServe(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/rpc", s.handleRPC)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/metrics", s.handleMetrics)

	log.Printf("API server listening on %s", addr)
	return http.ListenAndServe(addr, mux)
}

func (s *APIServer) handleRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req MCPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, nil, -32700, "Parse error")
		return
	}

	// Reutilizamos la lógica del MCP server
	mcp := &MCPServer{
		history:   s.history,
		proxyEng:  s.proxyEng,
		discovery: s.discovery,
		fuzzer:    s.fuzzer,
	}
	resp := mcp.handleRequest(req)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *APIServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func (s *APIServer) handleMetrics(w http.ResponseWriter, r *http.Request) {
	// Métricas básicas de Prometheus
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP ghostcli_proxy_requests_total Total de peticiones procesadas.\n")
	fmt.Fprintf(w, "# TYPE ghostcli_proxy_requests_total counter\n")
	fmt.Fprintf(w, "ghostcli_proxy_requests_total %d\n", len(s.history.ListRequests()))
}

func (s *APIServer) writeError(w http.ResponseWriter, id any, code int, message string) {
	resp := MCPResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &MCPError{
			Code:    code,
			Message: message,
		},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
