package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ghostcli/ghostcli/internal/discovery"
	"github.com/ghostcli/ghostcli/internal/proxy"
)

type DiscoveryView struct {
	width    int
	height   int
	schemas  []*discovery.GraphQLSchema
	rest     []discovery.RESTEndpoint
	selected int
	scroll   int
	tooltip  string
}

func NewDiscoveryView() *DiscoveryView {
	return &DiscoveryView{}
}

func (v *DiscoveryView) SetTooltip(t string) {
	v.tooltip = t
}

func (v *DiscoveryView) UpdateData(schemas []*discovery.GraphQLSchema, rest []discovery.RESTEndpoint) {
	v.schemas = schemas
	v.rest = rest
}

func (v *DiscoveryView) SetSize(w, h int) {
	v.width = w
	v.height = h
}

func (v *DiscoveryView) Init() tea.Cmd { return nil }

func (v *DiscoveryView) Update(msg tea.Msg) (*DiscoveryView, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if v.selected > 0 {
				v.selected--
			}
		case "down", "j":
			if v.selected < len(v.schemas)+len(v.rest)-1 {
				v.selected++
			}
		}
	}
	return v, nil
}

func (v *DiscoveryView) View() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	var b strings.Builder
	b.WriteString(titleStyle.Render("🕵️ Discovered GraphQL & REST") + "\n\n")

	if len(v.schemas) == 0 && len(v.rest) == 0 {
		b.WriteString("No se ha descubierto nada aún. Intercepta tráfico con GraphQL o REST para empezar.")
		return b.String()
	}

	index := 0
	for _, schema := range v.schemas {
		cursor := " "
		if index == v.selected {
			cursor = ">"
		}
		b.WriteString(fmt.Sprintf("%s GraphQL: %s (%d queries)\n", cursor, schema.Endpoint, len(schema.Queries)))
		index++
	}
	for _, ep := range v.rest {
		cursor := " "
		if index == v.selected {
			cursor = ">"
		}
		b.WriteString(fmt.Sprintf("%s REST: %s %s\n", cursor, ep.Method, ep.Path))
		index++
	}

	b.WriteString("\n[Enter] probar en Repeater  [Esc] volver")
	if v.tooltip != "" {
		tooltipStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true).
			Width(v.width).
			Align(lipgloss.Center)
		b.WriteString(tooltipStyle.Render("💡 "+v.tooltip) + "\n")
	}
	return b.String()
}

func (v *DiscoveryView) GetSelectedRequest() *proxy.Request {
	index := 0
	for _, schema := range v.schemas {
		if index == v.selected {
			return &proxy.Request{
				Method:  "POST",
				URL:     schema.Endpoint,
				Headers: map[string]string{"Content-Type": "application/json"},
				Body:    []byte(`{"query":"{ __schema { types { name } } }"}`),
			}
		}
		index++
	}
	for _, ep := range v.rest {
		if index == v.selected {
			return &proxy.Request{
				Method: ep.Method,
				URL:    ep.Path,
			}
		}
		index++
	}
	return nil
}
