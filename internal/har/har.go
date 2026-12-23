package har

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/ghostcli/ghostcli/internal/proxy"
)

// HAR es la estructura raíz del formato HTTP Archive.
type HAR struct {
	Log Log `json:"log"`
}

// Log contiene la información del tráfico.
type Log struct {
	Version string  `json:"version"`
	Creator Creator `json:"creator"`
	Entries []Entry `json:"entries"`
}

// Creator identifica la herramienta que generó el HAR.
type Creator struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Entry representa una petición/respuesta individual.
type Entry struct {
	StartedDateTime string  `json:"startedDateTime"`
	Time            float64 `json:"time"`
	Request         Req     `json:"request"`
	Response        Res     `json:"response"`
	Cache           *Cache  `json:"cache,omitempty"`
	Timings         *Timing `json:"timings,omitempty"`
}

// Req es la parte de petición de una entrada HAR.
type Req struct {
	Method      string    `json:"method"`
	URL         string    `json:"url"`
	HTTPVersion string    `json:"httpVersion"`
	Headers     []NVP     `json:"headers"`
	QueryString []NVP     `json:"queryString,omitempty"`
	PostData    *PostData `json:"postData,omitempty"`
	BodySize    int64     `json:"bodySize"`
}

// Res es la parte de respuesta de una entrada HAR.
type Res struct {
	Status      int      `json:"status"`
	StatusText  string   `json:"statusText"`
	HTTPVersion string   `json:"httpVersion"`
	Headers     []NVP    `json:"headers"`
	Content     *Content `json:"content,omitempty"`
	RedirectURL string   `json:"redirectURL,omitempty"`
	BodySize    int64    `json:"bodySize"`
}

// NVP es un par nombre-valor (headers, queryString, etc.)
type NVP struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// PostData representa el cuerpo de una petición POST.
type PostData struct {
	MimeType string `json:"mimeType,omitempty"`
	Text     string `json:"text,omitempty"`
}

// Content representa el contenido de una respuesta.
type Content struct {
	Size     int    `json:"size"`
	MimeType string `json:"mimeType,omitempty"`
	Text     string `json:"text,omitempty"`
	Encoding string `json:"encoding,omitempty"`
}

// Cache y Timing son estructuras opcionales; se omiten si no existen.
type Cache struct{}
type Timing struct{}

// Import lee un archivo HAR y devuelve las peticiones y respuestas como slices de proxy.
func Import(filename string) ([]*proxy.Request, []*proxy.Response, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, nil, fmt.Errorf("error leyendo %s: %w", filename, err)
	}

	var har HAR
	if err := json.Unmarshal(data, &har); err != nil {
		return nil, nil, fmt.Errorf("error parseando HAR: %w", err)
	}

	reqs := make([]*proxy.Request, 0, len(har.Log.Entries))
	resps := make([]*proxy.Response, 0, len(har.Log.Entries))

	for i, entry := range har.Log.Entries {
		// Convertir headers HAR a map[string]string
		headers := nvpToMap(entry.Request.Headers)
		body := []byte{}
		if entry.Request.PostData != nil {
			body = []byte(entry.Request.PostData.Text)
		}

		req := &proxy.Request{
			ID:        fmt.Sprintf("har_req_%d", i),
			Method:    entry.Request.Method,
			URL:       entry.Request.URL,
			Headers:   headers,
			Body:      body,
			Timestamp: entry.StartedDateTime,
		}
		reqs = append(reqs, req)

		// Respuesta
		respHeaders := nvpToMap(entry.Response.Headers)
		respBody := []byte{}
		if entry.Response.Content != nil {
			respBody = []byte(entry.Response.Content.Text)
		}
		resp := &proxy.Response{
			ID:         fmt.Sprintf("har_res_%d", i),
			RequestID:  req.ID,
			StatusCode: entry.Response.Status,
			Headers:    respHeaders,
			Body:       respBody,
			Timestamp:  entry.StartedDateTime,
		}
		resps = append(resps, resp)
	}

	return reqs, resps, nil
}

// Export genera un archivo HAR a partir de peticiones y respuestas.
func Export(reqs []*proxy.Request, resps []*proxy.Response, filename string) error {
	entries := make([]Entry, 0, len(reqs))

	for i, req := range reqs {
		entry := Entry{
			StartedDateTime: time.Now().UTC().Format(time.RFC3339),
			Time:            0,
			Request: Req{
				Method:      req.Method,
				URL:         req.URL,
				HTTPVersion: "HTTP/1.1",
				Headers:     mapToNVP(req.Headers),
				BodySize:    int64(len(req.Body)),
			},
		}
		if len(req.Body) > 0 {
			entry.Request.PostData = &PostData{
				MimeType: "text/plain",
				Text:     string(req.Body),
			}
		}

		// Buscar respuesta correspondiente
		if i < len(resps) {
			resp := resps[i]
			entry.Response = Res{
				Status:      resp.StatusCode,
				StatusText:  httpStatusText(resp.StatusCode),
				HTTPVersion: "HTTP/1.1",
				Headers:     mapToNVP(resp.Headers),
				BodySize:    int64(len(resp.Body)),
				Content: &Content{
					Size:     len(resp.Body),
					MimeType: "text/plain",
					Text:     string(resp.Body),
				},
			}
		} else {
			entry.Response = Res{Status: 0, StatusText: ""}
		}

		entries = append(entries, entry)
	}

	har := HAR{
		Log: Log{
			Version: "1.2",
			Creator: Creator{Name: "GhostCLI", Version: "2.0"},
			Entries: entries,
		},
	}

	data, err := json.MarshalIndent(har, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// nvpToMap convierte una lista de NVP en un map[string]string.
func nvpToMap(nvps []NVP) map[string]string {
	m := make(map[string]string, len(nvps))
	for _, n := range nvps {
		m[n.Name] = n.Value
	}
	return m
}

// mapToNVP convierte un map[string]string en una lista de NVP.
func mapToNVP(m map[string]string) []NVP {
	nvps := make([]NVP, 0, len(m))
	for k, v := range m {
		nvps = append(nvps, NVP{Name: k, Value: v})
	}
	return nvps
}

// httpStatusText devuelve el texto estándar para un código HTTP.
func httpStatusText(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 204:
		return "No Content"
	case 301:
		return "Moved Permanently"
	case 302:
		return "Found"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 500:
		return "Internal Server Error"
	case 502:
		return "Bad Gateway"
	case 503:
		return "Service Unavailable"
	default:
		return fmt.Sprintf("%d", code)
	}
}
