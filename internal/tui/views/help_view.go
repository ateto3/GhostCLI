package views

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var HelpContents = map[string]struct{ Title, Content string }{
	"proxy": {
		Title: "Proxy View",
		Content: `This is the main traffic view.

Every HTTP request intercepted by GhostCLI appears here in real time.

Navigation:
  ↑/↓ or j/k  Select a request
  r           Send selected request to Repeater
  Ctrl+I      Send selected request to Intruder
  i           Toggle HTTPS interception
  f           Toggle noise filter (Google, etc.)
  d           Open Discovery view
  s           Save current session
  l           Load a saved session
  q           Quit GhostCLI`,
	},
	"repeater": {
		Title: "Repeater View",
		Content: `Edit and resend HTTP requests.

Navigation:
  Tab         Move between fields
  Ctrl+S      Send the modified request
  Ctrl+A      Add a new header
  Ctrl+D      Remove selected header
  Esc         Return to Proxy view

Typical uses:
  • Change parameters to test authentication
  • Modify headers to bypass filters
  • Replay requests to isolate server behavior`,
	},
	"intruder": {
		Title: "Intruder View",
		Content: `Automated fuzzing attacks.

Setup:
  1. Mark positions with § in the base request
  2. Add payloads (one per line) in the text area

Navigation:
  Tab         Switch focus
  Ctrl+S      Start fuzzing
  Ctrl+R      Clear results
  Esc         Return to Proxy view`,
	},
	"discovery": {
		Title: "Discovery View",
		Content: `Automatically discovered endpoints.

GhostCLI detects:
  • GraphQL schemas (introspection)
  • REST endpoints (from traffic)

Navigation:
  ↑/↓ or j/k  Select endpoint
  Enter       Test in Repeater
  Esc         Return to Proxy view`,
	},
	"ai": {
		Title: "AI Sandbox",
		Content: `Execute attacks using natural language.

Commands:
  :ai "find SQLi in the id parameter"
  :ai_results              Show accumulated results

The AI will:
  1. Generate an attack plan
  2. Execute each step
  3. Explain what it found
  4. Generate a report automatically`,
	},
}

// HelpView muestra ayuda contextual sobre la vista actual.
type HelpView struct {
	width   int
	height  int
	title   string
	content string
	visible bool
}

func NewHelpView() *HelpView {
	return &HelpView{}
}

func (v *HelpView) Show(title, content string) {
	v.title = title
	v.content = content
	v.visible = true
}

func (v *HelpView) Hide() {
	v.visible = false
}

func (v *HelpView) IsVisible() bool {
	return v.visible
}

func (v *HelpView) SetSize(w, h int) {
	v.width = w
	v.height = h
}

func (v *HelpView) Init() tea.Cmd {
	return nil
}

func (v *HelpView) Update(msg tea.Msg) (*HelpView, tea.Cmd) {
	if !v.visible {
		return v, nil
	}
	switch msg.(type) {
	case tea.KeyMsg:
		// Cualquier tecla cierra la ayuda
		v.visible = false
	}
	return v, nil
}

func (v *HelpView) View() string {
	if !v.visible {
		return ""
	}

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		PaddingBottom(1).
		Align(lipgloss.Center).
		Width(v.width)

	contentStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("15")).
		PaddingLeft(2).
		Width(v.width - 4)

	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Align(lipgloss.Center).
		Width(v.width)

	var b strings.Builder
	b.WriteString(titleStyle.Render(v.title) + "\n\n")
	b.WriteString(contentStyle.Render(v.content) + "\n\n")
	b.WriteString(footerStyle.Render("Press any key to close this help"))

	return lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("205")).
		Width(v.width - 2).
		Height(v.height - 2).
		Align(lipgloss.Center).
		Render(b.String())
}
