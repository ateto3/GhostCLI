package agent

import (
	"fmt"

	"github.com/ghostcli/ghostcli/internal/proxy"
)

// ChangeType describe el tipo de cambio detectado.
type ChangeType string

const (
	ChangeAdded    ChangeType = "added"
	ChangeRemoved  ChangeType = "removed"
	ChangeModified ChangeType = "modified"
)

// Change representa una diferencia concreta entre dos sesiones.
type Change struct {
	Type  ChangeType `json:"type"`
	Field string     `json:"field"` // "request.method", "request.url", "response.status", etc.
	Old   string     `json:"old,omitempty"`
	New   string     `json:"new,omitempty"`
	Index int        `json:"index"` // índice en la secuencia de peticiones/respuestas
}

// DiffResult contiene todos los cambios detectados.
type DiffResult struct {
	FileA   string   `json:"file_a"`
	FileB   string   `json:"file_b"`
	Changes []Change `json:"changes"`
}

// CompareSessions compara dos sesiones y devuelve un DiffResult.
func CompareSessions(a, b *Session, nameA, nameB string) DiffResult {
	res := DiffResult{
		FileA: nameA,
		FileB: nameB,
	}

	maxReq := len(a.Requests)
	if len(b.Requests) > maxReq {
		maxReq = len(b.Requests)
	}

	// Comparar peticiones por índice
	for i := 0; i < maxReq; i++ {
		if i >= len(a.Requests) {
			res.Changes = append(res.Changes, Change{Type: ChangeAdded, Field: "request", New: describeRequest(&b.Requests[i]), Index: i})
			continue
		}
		if i >= len(b.Requests) {
			res.Changes = append(res.Changes, Change{Type: ChangeRemoved, Field: "request", Old: describeRequest(&a.Requests[i]), Index: i})
			continue
		}
		compareRequests(&a.Requests[i], &b.Requests[i], i, &res.Changes)
	}

	// Comparar respuestas por índice
	maxResp := len(a.Responses)
	if len(b.Responses) > maxResp {
		maxResp = len(b.Responses)
	}
	for i := 0; i < maxResp; i++ {
		if i >= len(a.Responses) {
			res.Changes = append(res.Changes, Change{Type: ChangeAdded, Field: "response", New: describeResponse(&b.Responses[i]), Index: i})
			continue
		}
		if i >= len(b.Responses) {
			res.Changes = append(res.Changes, Change{Type: ChangeRemoved, Field: "response", Old: describeResponse(&a.Responses[i]), Index: i})
			continue
		}
		compareResponses(&a.Responses[i], &b.Responses[i], i, &res.Changes)
	}

	return res
}

func compareRequests(a, b *proxy.Request, idx int, changes *[]Change) {
	if a.Method != b.Method {
		*changes = append(*changes, Change{Type: ChangeModified, Field: "request.method", Old: a.Method, New: b.Method, Index: idx})
	}
	if a.URL != b.URL {
		*changes = append(*changes, Change{Type: ChangeModified, Field: "request.url", Old: a.URL, New: b.URL, Index: idx})
	}
	compareMaps(a.Headers, b.Headers, "request.headers", idx, changes)
	if string(a.Body) != string(b.Body) {
		*changes = append(*changes, Change{Type: ChangeModified, Field: "request.body", Old: truncate(string(a.Body)), New: truncate(string(b.Body)), Index: idx})
	}
}

func compareResponses(a, b *proxy.Response, idx int, changes *[]Change) {
	if a.StatusCode != b.StatusCode {
		*changes = append(*changes, Change{Type: ChangeModified, Field: "response.status", Old: fmt.Sprint(a.StatusCode), New: fmt.Sprint(b.StatusCode), Index: idx})
	}
	compareMaps(a.Headers, b.Headers, "response.headers", idx, changes)
	if string(a.Body) != string(b.Body) {
		*changes = append(*changes, Change{Type: ChangeModified, Field: "response.body", Old: truncate(string(a.Body)), New: truncate(string(b.Body)), Index: idx})
	}
}

func compareMaps(a, b map[string]string, field string, idx int, changes *[]Change) {
	for k, va := range a {
		vb, ok := b[k]
		if !ok {
			*changes = append(*changes, Change{Type: ChangeRemoved, Field: field + "." + k, Old: va, Index: idx})
		} else if va != vb {
			*changes = append(*changes, Change{Type: ChangeModified, Field: field + "." + k, Old: va, New: vb, Index: idx})
		}
	}
	for k, vb := range b {
		if _, ok := a[k]; !ok {
			*changes = append(*changes, Change{Type: ChangeAdded, Field: field + "." + k, New: vb, Index: idx})
		}
	}
}

func describeRequest(req *proxy.Request) string {
	return fmt.Sprintf("%s %s", req.Method, req.URL)
}

func describeResponse(resp *proxy.Response) string {
	return fmt.Sprintf("Status %d", resp.StatusCode)
}

func truncate(s string) string {
	if len(s) > 200 {
		return s[:200] + "..."
	}
	return s
}
