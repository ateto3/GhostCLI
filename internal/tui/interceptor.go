package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/ghostcli/ghostcli/internal/agent"
	"github.com/ghostcli/ghostcli/internal/proxy"
)

type TUIInterceptor struct {
	Program *tea.Program
	History *agent.HistoryInterceptor // <-- nuevo campo
}

func (t *TUIInterceptor) OnRequest(req *proxy.Request) (*proxy.Request, error) {
	// Guardar en el historial compartido
	if t.History != nil {
		if _, err := t.History.OnRequest(req); err != nil {
			return req, err
		}
	}
	// Notificar a la TUI
	if t.Program != nil {
		t.Program.Send(req)
	}
	return req, nil
}

func (t *TUIInterceptor) OnResponse(resp *proxy.Response) (*proxy.Response, error) {
	if t.History != nil {
		if _, err := t.History.OnResponse(resp); err != nil {
			return resp, err
		}
	}
	if t.Program != nil {
		t.Program.Send(resp)
	}
	return resp, nil
}
