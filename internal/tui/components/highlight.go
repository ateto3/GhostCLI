package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	methodStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	headerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	valueStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
)

func HighlightHTTP(raw string) string {
	lines := strings.Split(raw, "\r\n")
	var result []string

	for _, line := range lines {
		// Primera línea: método o status
		if strings.HasPrefix(line, "GET ") || strings.HasPrefix(line, "POST ") ||
			strings.HasPrefix(line, "PUT ") || strings.HasPrefix(line, "DELETE ") {
			parts := strings.SplitN(line, " ", 2)
			if len(parts) == 2 {
				line = methodStyle.Render(parts[0]) + " " + parts[1]
			}
		} else if strings.HasPrefix(line, "HTTP/") {
			line = statusStyle.Render(line)
		} else if strings.Contains(line, ": ") {
			parts := strings.SplitN(line, ": ", 2)
			if len(parts) == 2 {
				line = headerStyle.Render(parts[0]) + ": " + valueStyle.Render(parts[1])
			}
		}
		result = append(result, line)
	}

	return strings.Join(result, "\r\n")
}
