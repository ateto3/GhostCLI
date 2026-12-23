package components

import (
	"regexp"
	"strings"
	"sync"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// HTTPEditor wraps a textarea with HTTP syntax highlighting and a cache to avoid flickering.
type HTTPEditor struct {
	textarea.Model
	highlightEnabled bool
	mu               sync.Mutex
	lastRaw          string
	lastHighlighted  string
}

var (
	urlStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	headerKey     = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	headerValue   = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	methodPattern = regexp.MustCompile(`^(GET|POST|PUT|DELETE|PATCH|HEAD|OPTIONS|CONNECT)\s+`)
	headerPattern = regexp.MustCompile(`^([\w-]+):\s*(.*)`)
)

func NewHTTPEditor() *HTTPEditor {
	ta := textarea.New()
	ta.ShowLineNumbers = true
	ta.Placeholder = "HTTP Request..."
	return &HTTPEditor{
		Model:            ta,
		highlightEnabled: true,
	}
}

// Init implementa tea.Model.
func (e *HTTPEditor) Init() tea.Cmd {
	return textarea.Blink
}

func (e *HTTPEditor) SetHighlight(on bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.highlightEnabled = on
}

func (e *HTTPEditor) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	e.Model, cmd = e.Model.Update(msg)
	return e, cmd
}

func (e *HTTPEditor) View() string {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.highlightEnabled {
		return e.Model.View()
	}

	raw := e.Model.Value()
	if raw == e.lastRaw {
		// Usar caché, solo reempaquetar el view con el estilo del border, etc.
		// Devolvemos el texto cacheado dentro de un borde simple.
		return lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Render(e.lastHighlighted)
	}

	// Recalcular resaltado
	highlighted := e.highlight(raw)
	e.lastRaw = raw
	e.lastHighlighted = highlighted

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("205")).
		Render(highlighted)
}

func (e *HTTPEditor) highlight(raw string) string {
	lines := strings.Split(raw, "\n")
	var out []string
	for i, line := range lines {
		if i == 0 {
			if strings.HasPrefix(line, "HTTP/") {
				out = append(out, statusStyle.Render(line))
			} else if matches := methodPattern.FindStringSubmatch(line); matches != nil {
				method := methodStyle.Render(matches[1])
				rest := urlStyle.Render(strings.TrimPrefix(line, matches[0]))
				out = append(out, method+" "+rest)
			} else {
				out = append(out, line)
			}
		} else {
			if matches := headerPattern.FindStringSubmatch(line); matches != nil {
				key := headerKey.Render(matches[1])
				value := headerValue.Render(matches[2])
				out = append(out, key+": "+value)
			} else {
				out = append(out, line)
			}
		}
	}
	return strings.Join(out, "\n")
}
