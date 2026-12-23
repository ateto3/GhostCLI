package proxy

import (
	"bytes"
	"io"
)

// Request represents an intercepted HTTP request.
// This structure will be used for JSON-RPC and Lua plugins.
type Request struct {
	ID        string
	Method    string
	URL       string
	Headers   map[string]string
	Body      []byte
	Timestamp string
}

// Response represents an intercepted HTTP response.
type Response struct {
	ID         string
	RequestID  string
	StatusCode int
	Headers    map[string]string
	Body       []byte
	Timestamp  string
}

// Interceptor defines the hooks for modifying traffic.
type Interceptor interface {
	OnRequest(req *Request) (*Request, error)
	OnResponse(res *Response) (*Response, error)
}

// DefaultInterceptor implements a pass-through interceptor.
type DefaultInterceptor struct{}

func (d *DefaultInterceptor) OnRequest(req *Request) (*Request, error) {
	return req, nil
}

func (d *DefaultInterceptor) OnResponse(res *Response) (*Response, error) {
	return res, nil
}

// Helper to read the body safely and restore it without exhausting memory
func readBody(body io.ReadCloser) ([]byte, io.ReadCloser, error) {
	if body == nil {
		return []byte{}, nil, nil
	}

	// Limit to 2MB to prevent OOM on high concurrency and large files (e.g. video streams)
	const maxMem = 2 * 1024 * 1024
	limitReader := io.LimitReader(body, maxMem)

	buf, err := io.ReadAll(limitReader)
	if err != nil {
		return nil, body, err
	}

	// Reconstruct the stream: the 2MB we read + anything left in the original body socket.
	// This makes it completely transparent to the client but saves the Go runtime from allocating giant slices.
	multi := io.MultiReader(bytes.NewReader(buf), body)
	restoredBody := &streamReadCloser{
		Reader: multi,
		Closer: body,
	}

	return buf, restoredBody, nil
}

type streamReadCloser struct {
	io.Reader
	io.Closer
}
