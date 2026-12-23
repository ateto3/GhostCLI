package agent

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"
)

// StreamEvent es el formato estándar de evento emitido por el stream.
type StreamEvent struct {
	JSONRPC   string `json:"jsonrpc"`
	Method    string `json:"method"`
	Params    any    `json:"params,omitempty"`
	Timestamp string `json:"timestamp"`
}

// streamEventBus concentra la publicación de eventos a un writer (por defecto stdout).
type streamEventBus struct {
	mu     sync.Mutex
	writer io.Writer
}

var (
	busInstance *streamEventBus
	busOnce     sync.Once
)

// getEventBus devuelve el bus de eventos global.
func getEventBus() *streamEventBus {
	busOnce.Do(func() {
		busInstance = &streamEventBus{writer: io.Discard} // por defecto no escribe nada
	})
	return busInstance
}

// SetStreamOutput establece el destino de los eventos (usado en main y tests).
func SetStreamOutput(w io.Writer) {
	getEventBus().mu.Lock()
	defer getEventBus().mu.Unlock()
	getEventBus().writer = w
}

// PublishEvent emite un evento formateado como JSON‑RPC notification.
func PublishEvent(event string, data any) {
	bus := getEventBus()
	bus.mu.Lock()
	defer bus.mu.Unlock()

	if bus.writer == nil {
		return
	}

	payload := map[string]any{
		"event":     event,
		"data":      data,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return
	}

	fmt.Fprintln(bus.writer, string(encoded))
}
