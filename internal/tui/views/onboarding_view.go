package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// OnboardingView guía al usuario paso a paso por las funcionalidades principales.
type OnboardingView struct {
	width    int
	height   int
	step     int // paso actual (0‑7)
	maxSteps int
	finished bool
}
type OnboardingFinishedMsg struct{}

var onboardingSteps = []struct {
	Title       string
	Description string
	Emoji       string
}{
	{
		Title:       "Proxy",
		Description: "This is the Proxy view.\nEvery HTTP request intercepted by GhostCLI appears here in real time.\n\nPress ↓ to continue.",
		Emoji:       "🌐",
	},
	{
		Title:       "Select a Request",
		Description: "Navigate with ↑/↓ or j/k to select a request.\nPress r to send it to the Repeater for editing.\nPress Ctrl+I to send it to the Intruder for fuzzing.",
		Emoji:       "👆",
	},
	{
		Title:       "Repeater",
		Description: "The Repeater lets you modify a request before resending it.\nEdit the method, URL, headers or body.\nPress Tab to move between fields.\nPress Ctrl+S to send the modified request.",
		Emoji:       "🔁",
	},
	{
		Title:       "Intruder",
		Description: "The Intruder automates fuzzing attacks.\nMark positions with § (like Burp Suite).\nAdd payloads (one per line) and press Ctrl+S to start.\nResults appear at the bottom of the screen.",
		Emoji:       "💥",
	},
	{
		Title:       "AI Sandbox",
		Description: "Press : to enter command mode.\nType :ai \"find SQLi in the id parameter\" to let the AI execute an attack plan.\nThe AI explains every step and suggests remediation.",
		Emoji:       "🤖",
	},
	{
		Title:       "Discovery",
		Description: "Press d to open the Discovery view.\nGhostCLI automatically finds GraphQL schemas and REST endpoints while you browse.\nSelect an endpoint and press Enter to test it in the Repeater.",
		Emoji:       "🕵️",
	},
	{
		Title:       "Reports",
		Description: "After an AI‑assisted audit, GhostCLI automatically generates a report in PDF, Markdown and JSON.\nReports are saved in ~/.ghostcli/reports/.",
		Emoji:       "📝",
	},
	{
		Title:       "Congratulations! 🎉",
		Description: "You now know:\n\n✓ Proxy\n✓ Repeater\n✓ Intruder\n✓ AI Sandbox\n✓ Discovery\n✓ Reports\n\nPress q to start using GhostCLI.",
		Emoji:       "🎉",
	},
}

func NewOnboardingView() *OnboardingView {
	return &OnboardingView{
		step:     0,
		maxSteps: len(onboardingSteps),
	}
}

func (v *OnboardingView) SetSize(w, h int) {
	v.width = w
	v.height = h
}

func (v *OnboardingView) Init() tea.Cmd {
	return nil
}

func (v *OnboardingView) Update(msg tea.Msg) (*OnboardingView, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "down", "j", "right", "l", "enter":
			if v.step < v.maxSteps-1 {
				v.step++
			} else {
				v.finished = true
			}
		case "up", "k", "left", "h":
			if v.step > 0 {
				v.step--
			}
		case "q", "esc":
			v.finished = true
		}
	}

	// En Update del OnboardingView, cuando finished sea true, devuelve:
	if v.finished {
		return v, func() tea.Msg { return OnboardingFinishedMsg{} }
	}
	return v, nil
}

func (v *OnboardingView) View() string {
	if v.finished {
		return ""
	}

	step := onboardingSteps[v.step]

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		PaddingBottom(1)

	emojiStyle := lipgloss.NewStyle().
		Width(40). // ancho fijo en caracteres
		Height(5). // alto fijo en líneas
		Align(lipgloss.Center, lipgloss.Center).
		Bold(true).
		Foreground(lipgloss.Color("205"))

	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("15")).
		PaddingBottom(1)

	progressStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Align(lipgloss.Center)

	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Align(lipgloss.Center)

	var b strings.Builder

	// Título con emoji
	b.WriteString(emojiStyle.Render(step.Emoji) + "\n")
	b.WriteString(titleStyle.Render(step.Title) + "\n")
	b.WriteString(descStyle.Render(step.Description) + "\n\n")

	// Barra de progreso
	progress := strings.Repeat("█", v.step+1) + strings.Repeat("░", v.maxSteps-v.step-1)
	b.WriteString(progressStyle.Render(fmt.Sprintf("Step %d / %d  %s", v.step+1, v.maxSteps, progress)) + "\n")
	if v.step == v.maxSteps-1 {
		b.WriteString("\n" + titleStyle.Render("🎉 Tutorial Complete! Press q to start."))
	}

	// Footer
	b.WriteString(footerStyle.Render("Press ↓ to continue, ↑ to go back, q to skip tutorial"))

	return b.String()
}

// IsFinished indica si el usuario ha completado o saltado el tutorial.
func (v *OnboardingView) IsFinished() bool {
	return v.finished
}
