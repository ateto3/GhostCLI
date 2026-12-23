package discovery

import (
	"strings"

	"github.com/ghostcli/ghostcli/internal/proxy"
)

// RESTEndpoint representa un endpoint REST descubierto.
type RESTEndpoint struct {
	Method   string   `json:"method"`
	Path     string   `json:"path"`
	Examples []string `json:"examples,omitempty"`
}

// DiscoverREST analiza una petición para inferir endpoints REST.
// Simplemente extrae método y ruta. Se llama por cada petición.
func DiscoverREST(req *proxy.Request) RESTEndpoint {
	return RESTEndpoint{
		Method: req.Method,
		Path:   extractPath(req.URL),
	}
}

// extractPath extrae la ruta de una URL completa.
func extractPath(rawURL string) string {
	// Quitar esquema y dominio
	if idx := strings.Index(rawURL, "://"); idx != -1 {
		rawURL = rawURL[idx+3:]
	}
	if idx := strings.Index(rawURL, "/"); idx != -1 {
		return rawURL[idx:]
	}
	return "/"
}

// MergeEndpoints combina una lista de endpoints únicos.
func MergeEndpoints(endpoints []RESTEndpoint) []RESTEndpoint {
	seen := make(map[string]bool)
	var unique []RESTEndpoint
	for _, ep := range endpoints {
		key := ep.Method + " " + ep.Path
		if !seen[key] {
			seen[key] = true
			unique = append(unique, ep)
		}
	}
	return unique
}
