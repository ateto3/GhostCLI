package agent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ghostcli/ghostcli/internal/browser"
	"github.com/ghostcli/ghostcli/internal/fuzzer"
	"github.com/ghostcli/ghostcli/internal/har"
	"github.com/ghostcli/ghostcli/internal/proxy"
	"github.com/ghostcli/ghostcli/internal/workspace"
)

// MCPServer implements a Model Context Protocol server over stdio.
type MCPServer struct {
	history   *HistoryInterceptor
	proxyEng  *proxy.ProxyEngine
	discovery *DiscoveryInterceptor
	fuzzer    *fuzzer.Engine
	auto      *AutoPentest
	mu        sync.Mutex
	running   bool
}

// MCPRequest represents a JSON-RPC 2.0 request.
type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// MCPResponse represents a JSON-RPC 2.0 response.
type MCPResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *MCPError `json:"error,omitempty"`
}

// MCPError represents a JSON-RPC 2.0 error.
type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Replay function to avid import cycle

type Session struct {
	Timestamp time.Time        `json:"timestamp"`
	Requests  []proxy.Request  `json:"requests"`
	Responses []proxy.Response `json:"responses"`
}

// Load carga una sesión desde un archivo .ghost.
func Load(filename string) (*Session, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var s Session
	err = json.Unmarshal(data, &s)
	return &s, err
}

// NewMCPServer creates a new MCP server.
func NewMCPServer(history *HistoryInterceptor, eng *proxy.ProxyEngine, discovery *DiscoveryInterceptor) *MCPServer {
	return &MCPServer{
		history:   history,
		proxyEng:  eng,
		discovery: discovery,
		fuzzer:    fuzzer.NewEngine(),
		auto:      NewAutoPentest(NewSandbox("http://localhost:11434/api/generate", "mistral")),
	}
}

// Run starts the MCP server, reading from stdin and writing to stdout.
func (s *MCPServer) Run() error {
	s.running = true
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB buffer

	for s.running && scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var req MCPRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			s.sendError(nil, -32700, "Parse error", err.Error())
			continue
		}

		resp := s.handleRequest(req)
		out, err := json.Marshal(resp)
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stdout, string(out))
	}

	return scanner.Err()
}

// Stop gracefully stops the MCP server.
func (s *MCPServer) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = false
}

func (s *MCPServer) handleRequest(req MCPRequest) MCPResponse {
	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "tools/list":
		return s.handleToolsList(req)
	case "tools/call":
		return s.handleToolsCall(req)
	default:
		return s.errorResponse(req.ID, -32601, "Method not found", nil)
	}
}

func (s *MCPServer) handleInitialize(req MCPRequest) MCPResponse {
	return MCPResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]any{
			"protocolVersion": "0.1.0",
			"serverInfo": map[string]any{
				"name":    "GhostCLI",
				"version": "2.0.0",
			},
			"capabilities": map[string]any{
				"tools": map[string]any{},
			},
		},
	}
}

func (s *MCPServer) handleToolsList(req MCPRequest) MCPResponse {
	tools := []map[string]any{
		{
			"name":        "proxy.list",
			"description": "List intercepted HTTP requests. Returns an array of request objects with id, method, url, headers, body, and timestamp.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of requests to return (default: 50, max: 500)",
						"default":     50,
					},
					"filter": map[string]any{
						"type":        "string",
						"description": "Filter by URL pattern, HTTP method, or status code (e.g., 'GET', '/api', '200')",
					},
				},
			},
		},
		{
			"name":        "proxy.repeat",
			"description": "Resend a captured HTTP request with optional modifications. Returns the server's response with status code, headers, and body.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "string",
						"description": "ID of the request to repeat",
					},
					"modifications": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"method": map[string]any{
								"type":        "string",
								"description": "New HTTP method (GET, POST, PUT, DELETE, etc.)",
							},
							"headers": map[string]any{
								"type":        "object",
								"description": "Headers to add or modify (key-value pairs)",
							},
							"body": map[string]any{
								"type":        "string",
								"description": "New request body",
							},
						},
					},
				},
				"required": []string{"id"},
			},
		},
		{
			"name":        "proxy.intercept",
			"description": "Enable or disable HTTPS traffic interception (MITM mode). When enabled, encrypted traffic will be decrypted for inspection.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"enabled": map[string]any{
						"type":        "boolean",
						"description": "True to enable HTTPS interception, false to use transparent tunnel",
					},
				},
				"required": []string{"enabled"},
			},
		},
		{
			"name":        "discovery.graphql",
			"description": "List discovered GraphQL schemas",
			"inputSchema": map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			"name":        "discovery.rest",
			"description": "List discovered REST endpoints",
			"inputSchema": map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			"name":        "fuzzer.start",
			"description": "Start a fuzzing session with given payloads and positions",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"request_id": map[string]any{
						"type":        "string",
						"description": "ID of the base request to fuzz",
					},
					"payloads": map[string]any{
						"type":        "array",
						"items":       map[string]string{"type": "string"},
						"description": "List of payload strings",
					},
					"positions": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"type": map[string]string{"type": "string"},
								"name": map[string]string{"type": "string"},
							},
						},
						"description": "Positions to inject payloads",
					},
					"mode": map[string]any{
						"type":        "string",
						"description": "Fuzz mode (sniper, batteringram, pitchfork, clusterbomb)",
						"default":     "sniper",
					},
				},
				"required": []string{"request_id", "payloads", "positions"},
			},
		},
		{
			"name":        "fuzzer.status",
			"description": "Get the status and results of a fuzzing session",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"session_id": map[string]any{
						"type":        "string",
						"description": "ID of the fuzzing session",
					},
				},
				"required": []string{"session_id"},
			},
		},
		{
			"name":        "auto.start",
			"description": "Start an autonomous pentest against a target URL",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"url": map[string]any{"type": "string"},
				},
				"required": []string{"url"},
			},
		},
		{
			"name":        "browser.navigate",
			"description": "Open a URL in a headless browser using GhostCLI proxy",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"url": map[string]any{"type": "string"},
				},
				"required": []string{"url"},
			},
		},
		{
			"name":        "har.import",
			"description": "Import HTTP Archive (HAR) file",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filename": map[string]any{"type": "string"},
				},
				"required": []string{"filename"},
			},
		},
		{
			"name":        "har.export",
			"description": "Export captured traffic to HAR file",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filename": map[string]any{"type": "string"},
				},
				"required": []string{"filename"},
			},
		},
		{
			"name":        "diff.compare",
			"description": "Compare two session files (.ghost) and return differences",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"file_a": map[string]any{"type": "string"},
					"file_b": map[string]any{"type": "string"},
				},
				"required": []string{"file_a", "file_b"},
			},
		},
		{
			"name":        "workspace.list",
			"description": "List available workspaces",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			"name":        "workspace.create",
			"description": "Create a new workspace",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{"type": "string"},
				},
				"required": []string{"name"},
			},
		},
		{
			"name":        "workspace.use",
			"description": "Switch to a workspace",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{"type": "string"},
				},
				"required": []string{"name"},
			},
		},
	}

	return MCPResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]any{
			"tools": tools,
		},
	}
}

func (s *MCPServer) handleToolsCall(req MCPRequest) MCPResponse {
	var params struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return s.errorResponse(req.ID, -32602, "Invalid params", err.Error())
	}

	var result any
	var errMsg string

	switch params.Name {
	case "proxy.list":
		result = s.executeProxyList(params.Arguments)
	case "proxy.repeat":
		resp, err := s.executeProxyRepeat(params.Arguments)
		if err != nil {
			return s.errorResponse(req.ID, -32000, "Proxy repeat failed", err.Error())
		}
		result = resp
	case "proxy.intercept":
		result = s.executeProxyIntercept(params.Arguments)
	case "discovery.graphql":
		if s.discovery != nil {
			result = s.discovery.GetGraphQLSchemas()
		} else {
			result = []any{}
		}
	case "discovery.rest":
		if s.discovery != nil {
			result = s.discovery.GetRESTEndpoints()
		} else {
			result = []any{}
		}
	case "fuzzer.start":
		requestID, _ := params.Arguments["request_id"].(string)
		req := s.history.GetRequest(requestID)
		if req == nil {
			errMsg = "request not found"
			break
		}
		payloadsRaw, _ := params.Arguments["payloads"].([]any)
		var payloads []string
		for _, p := range payloadsRaw {
			payloads = append(payloads, fmt.Sprint(p))
		}
		positionsRaw, _ := params.Arguments["positions"].([]any)
		var positions []fuzzer.Position
		for _, p := range positionsRaw {
			pMap := p.(map[string]any)
			positions = append(positions, fuzzer.Position{
				Type: fmt.Sprint(pMap["type"]),
				Name: fmt.Sprint(pMap["name"]),
			})
		}
		mode, _ := params.Arguments["mode"].(string)
		if mode == "" {
			mode = "sniper"
		}
		config := fuzzer.FuzzConfig{
			BaseRequest: req,
			Payloads:    payloads,
			Positions:   positions,
			Mode:        mode,
			Concurrency: 1,
		}
		sessionID, err := s.fuzzer.StartSession(config)
		if err != nil {
			errMsg = err.Error()
		} else {
			result = map[string]string{"session_id": sessionID}
		}
	case "fuzzer.status":
		sessionID, _ := params.Arguments["session_id"].(string)
		session, err := s.fuzzer.GetSession(sessionID)
		if err != nil {
			errMsg = err.Error()
		} else {
			result = map[string]any{
				"session_id": session.ID,
				"progress":   session.Progress,
				"total":      session.Total,
				"completed":  session.Completed,
				"results":    session.Results,
			}
		}
	case "auto.start":
		url, _ := params.Arguments["url"].(string)
		progress := s.auto.Start(url)
		// Como MCP es síncrono, esperamos a que termine y devolvemos el último mensaje
		var lastMsg string
		for msg := range progress {
			lastMsg = msg
		}
		result = map[string]string{"result": lastMsg}
	case "browser.navigate":
		url, _ := params.Arguments["url"].(string)
		err := browser.Run(browser.DefaultConfig(url, "127.0.0.1:8080"))
		if err != nil {
			errMsg = err.Error()
		} else {
			result = map[string]string{"result": "Navigation completed"}
		}
	case "har.import":
		filename, _ := params.Arguments["filename"].(string)
		reqs, resps, err := har.Import(filename)
		if err != nil {
			errMsg = err.Error()
		} else {
			result = map[string]int{"requests": len(reqs), "responses": len(resps)}
		}
	case "har.export":
		filename, _ := params.Arguments["filename"].(string)
		err := har.Export(s.history.ListRequests(), s.history.ListResponses(), filename)
		if err != nil {
			errMsg = err.Error()
		} else {
			result = map[string]string{"result": "Exported to " + filename}
		}
	case "diff.compare":
		fileA, _ := params.Arguments["file_a"].(string)
		fileB, _ := params.Arguments["file_b"].(string)
		a, err1 := Load(fileA)
		b, err2 := Load(fileB)
		if err1 != nil || err2 != nil {
			errMsg = fmt.Sprintf("Error loading sessions: %v, %v", err1, err2)
		} else {
			result = CompareSessions(a, b, fileA, fileB) // asumiendo que está en agent
		}
	case "workspace.list":
		ws, _ := workspace.NewManager()
		names, err := ws.List()
		if err != nil {
			errMsg = err.Error()
		} else {
			result = names
		}
	case "workspace.create":
		name, _ := params.Arguments["name"].(string)
		ws, _ := workspace.NewManager()
		err := ws.Create(name)
		if err != nil {
			errMsg = err.Error()
		} else {
			result = map[string]string{"created": name}
		}
	case "workspace.use":
		name, _ := params.Arguments["name"].(string)
		ws, _ := workspace.NewManager()
		err := ws.Use(name)
		if err != nil {
			errMsg = err.Error()
		} else {
			result = map[string]string{"active": name}
		}

	default:
		return s.errorResponse(req.ID, -32601, "Tool not found", params.Name)
	}

	if errMsg != "" {
		return s.errorResponse(req.ID, -32000, errMsg, nil)
	}

	return MCPResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]any{
			"content": []map[string]any{
				{
					"type": "text",
					"text": s.formatResult(result),
				},
			},
		},
	}
}

func (s *MCPServer) executeProxyList(args map[string]any) []map[string]any {
	limit := 50
	if l, ok := args["limit"].(float64); ok && l > 0 && l <= 500 {
		limit = int(l)
	}

	filter := ""
	if f, ok := args["filter"].(string); ok {
		filter = strings.ToLower(f)
	}

	reqs := s.history.ListRequests()
	var result []map[string]any

	for _, req := range reqs {
		if filter != "" && !matchesFilter(req, filter) {
			continue
		}

		result = append(result, map[string]any{
			"id":        req.ID,
			"method":    req.Method,
			"url":       req.URL,
			"headers":   req.Headers,
			"body":      string(req.Body),
			"timestamp": req.Timestamp,
		})

		if len(result) >= limit {
			break
		}
	}

	return result
}

func (s *MCPServer) executeProxyRepeat(args map[string]any) (*proxy.Response, error) {
	idStr, _ := args["id"].(string)
	req := s.history.GetRequest(idStr)
	if req == nil {
		return nil, fmt.Errorf("request with ID '%s' not found", idStr)
	}

	// Create a copy to avoid modifying the original
	clone := *req

	// Apply modifications if any
	if mods, ok := args["modifications"].(map[string]any); ok {
		if method, ok := mods["method"].(string); ok {
			clone.Method = method
		}
		if headers, ok := mods["headers"].(map[string]any); ok {
			for k, v := range headers {
				clone.Headers[k] = fmt.Sprint(v)
			}
		}
		if body, ok := mods["body"].(string); ok {
			clone.Body = []byte(body)
		}
	}

	return proxy.SendRequest(&clone)
}

func (s *MCPServer) executeProxyIntercept(args map[string]any) map[string]any {
	enabled, _ := args["enabled"].(bool)
	if s.proxyEng != nil {
		s.proxyEng.InterceptHTTPS = enabled
	}
	return map[string]any{
		"enabled": enabled,
		"message": fmt.Sprintf("HTTPS interception is now %v", enabled),
	}
}

func (s *MCPServer) formatResult(result any) string {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", result)
	}
	return string(data)
}

func (s *MCPServer) sendError(id any, code int, message string, data any) {
	resp := s.errorResponse(id, code, message, data)
	out, _ := json.Marshal(resp)
	fmt.Fprintln(os.Stdout, string(out))
}

func (s *MCPServer) errorResponse(id any, code int, message string, data any) MCPResponse {
	return MCPResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &MCPError{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
}

// matchesFilter checks if a request matches a simple filter string.
func matchesFilter(req *proxy.Request, filter string) bool {
	if filter == "" {
		return true
	}
	if strings.Contains(strings.ToLower(req.URL), filter) {
		return true
	}
	if strings.ToLower(req.Method) == filter {
		return true
	}
	return false
}
