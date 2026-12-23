package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ghostcli/ghostcli/internal/agent"
)

// DiffView muestra las diferencias entre dos sesiones .ghost.
type DiffView struct {
	width    int
	height   int
	result   *agent.DiffResult
	selected int
	scroll   int
}

func NewDiffView() *DiffView {
	return &DiffView{}
}

func (v *DiffView) SetResult(r agent.DiffResult) {
	v.result = &r
	v.selected = 0
	v.scroll = 0
}

func (v *DiffView) SetSize(w, h int) {
	v.width = w
	v.height = h
}

func (v *DiffView) Init() tea.Cmd { return nil }

func (v *DiffView) Update(msg tea.Msg) (*DiffView, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if v.selected > 0 {
				v.selected--
			}
		case "down", "j":
			if v.result != nil && v.selected < len(v.result.Changes)-1 {
				v.selected++
			}
		}
	}
	return v, nil
}

func (v *DiffView) View() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	changeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("229"))
	var b strings.Builder

	if v.result == nil {
		return titleStyle.Render("📊 Session Diff") + "\n\nNo diff loaded. Use :diff <file1.ghost> <file2.ghost>"
	}

	b.WriteString(titleStyle.Render("📊 Session Diff") + "\n\n")
	b.WriteString(fmt.Sprintf("A: %s\nB: %s\n\n", v.result.FileA, v.result.FileB))

	if len(v.result.Changes) == 0 {
		b.WriteString("✅ No differences found. Both sessions are identical.")
		return b.String()
	}

	for i, c := range v.result.Changes {
		cursor := "  "
		if i == v.selected {
			cursor = "> "
		}
		symbol := "~"
		switch c.Type {
		case agent.ChangeAdded:
			symbol = "+"
		case agent.ChangeRemoved:
			symbol = "-"
		case agent.ChangeModified:
			symbol = "~"
		}
		line := fmt.Sprintf("%s%s %s (idx %d)", cursor, symbol, c.Field, c.Index)
		b.WriteString(changeStyle.Render(line) + "\n")
		if c.Old != "" {
			b.WriteString(fmt.Sprintf("    - %s\n", c.Old))
		}
		if c.New != "" {
			b.WriteString(fmt.Sprintf("    + %s\n", c.New))
		}
	}

	footer := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Align(lipgloss.Center)
	b.WriteString("\n" + footer.Render("[↑/↓] Navigate [Esc] Back"))

	return b.String()
}
