package views

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ghostcli/ghostcli/internal/utils"
)

// SettingsView permite al usuario modificar la configuración persistente de GhostCLI.
type SettingsView struct {
	config  *utils.Config
	Options []string        // texto que se muestra en cada línea
	Cursor  int             // índice de la opción seleccionada
	Editing bool            // true si se está editando un valor
	Input   textinput.Model // campo de entrada para valores editables
	width   int
	height  int
}

// NewSettingsView crea una vista de configuración a partir de un *utils.Config.
func NewSettingsView(cfg *utils.Config) *SettingsView {
	ti := textinput.New()
	ti.Width = 30
	sv := &SettingsView{
		config: cfg,
		Input:  ti,
	}
	sv.rebuildOptions()
	return sv
}

// rebuildOptions reconstruye la lista de opciones mostradas a partir del estado actual del config.
func (sv *SettingsView) rebuildOptions() {
	sv.Options = []string{
		fmt.Sprintf("Proxy Port: %d", sv.config.ProxyPort),
		fmt.Sprintf("Theme: %s", sv.config.Theme),
		fmt.Sprintf("Log Level: %s", sv.config.LogLevel),
		fmt.Sprintf("Beginner Mode: %s", boolToOnOff(sv.config.BeginnerMode)),
		fmt.Sprintf("AI Enabled: %s", boolToOnOff(sv.config.AIEnabled)),
		fmt.Sprintf("AI Ollama Model: %s", sv.config.AIOllamaModel),
		fmt.Sprintf("Anthropic Model: %s", sv.config.AnthropicModel),
		fmt.Sprintf("Filter Enabled: %s", boolToOnOff(sv.config.FilterEnabled)),
		fmt.Sprintf("Intercept On: %s", boolToOnOff(sv.config.InterceptOn)),
		fmt.Sprintf("Tor Routing: %s", boolToOnOff(sv.config.TorRouting)),
		fmt.Sprintf("VPN Proxy URL: %s", sv.config.VPNProxyURL),
		"Restart Tutorial",
		"Reset to Defaults",
	}
}

func boolToOnOff(b bool) string {
	if b {
		return "ON"
	}
	return "OFF"
}

func (sv *SettingsView) SetSize(w, h int) {
	sv.width = w
	sv.height = h
}

func (sv *SettingsView) Init() tea.Cmd {
	return textinput.Blink
}

// Update maneja eventos de teclado y ratón dentro de la vista de configuración.
func (sv *SettingsView) Update(msg tea.Msg) (*SettingsView, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if sv.Editing {
			switch msg.String() {
			case "enter":
				sv.applyEdit()
				sv.Editing = false
				sv.Input.Blur()
				sv.rebuildOptions()
			case "esc":
				sv.Editing = false
				sv.Input.Blur()
			default:
				var cmd tea.Cmd
				sv.Input, cmd = sv.Input.Update(msg)
				cmds = append(cmds, cmd)
			}
			return sv, tea.Batch(cmds...)
		}

		// Navegación normal
		switch msg.String() {
		case "up", "k":
			sv.Cursor = (sv.Cursor - 1 + len(sv.Options)) % len(sv.Options)
		case "down", "j":
			sv.Cursor = (sv.Cursor + 1) % len(sv.Options)
		case "enter":
			sv.startEditing()
		case "esc":
			// Salir de la vista de configuración (se gestiona desde AppModel)
			return sv, func() tea.Msg { return CloseSettingsMsg{} }
		}
	}

	return sv, tea.Batch(cmds...)
}

// startEditing prepara el campo de entrada según el tipo de opción seleccionada.
func (sv *SettingsView) startEditing() {
	if sv.Cursor < 0 || sv.Cursor >= len(sv.Options) {
		return
	}
	// Las últimas dos opciones son acciones, no editables
	if sv.Cursor == len(sv.Options)-2 { // Restart Tutorial
		sv.config.OnboardingDone = false
		sv.config.Save()
		sv.Editing = false
		return
	}
	if sv.Cursor == len(sv.Options)-1 { // Reset to Defaults
		defaults := defaultConfig()
		*sv.config = *defaults
		sv.config.Save()
		sv.rebuildOptions()
		sv.Editing = false
		return
	}

	// Para opciones editables
	sv.Editing = true
	sv.Input.SetValue(sv.currentValue())
	sv.Input.Focus()
}

// currentValue devuelve el valor actual de la opción seleccionada como string.
func (sv *SettingsView) currentValue() string {
	switch sv.Cursor {
	case 0:
		return strconv.Itoa(sv.config.ProxyPort)
	case 1:
		return sv.config.Theme
	case 2:
		return sv.config.LogLevel
	case 3:
		return boolToOnOff(sv.config.BeginnerMode)
	case 4:
		return boolToOnOff(sv.config.AIEnabled)
	case 5:
		return sv.config.AIOllamaModel
	case 6:
		return sv.config.AnthropicModel
	case 7:
		return boolToOnOff(sv.config.FilterEnabled)
	case 8:
		return boolToOnOff(sv.config.InterceptOn)
	case 9:
		return boolToOnOff(sv.config.TorRouting)
	case 10:
		return sv.config.VPNProxyURL
	default:
		return ""
	}
}

// applyEdit guarda el valor introducido en la configuración.
func (sv *SettingsView) applyEdit() {
	val := sv.Input.Value()
	switch sv.Cursor {
	case 0:
		port, err := strconv.Atoi(val)
		if err == nil {
			sv.config.ProxyPort = port
		}
	case 1:
		sv.config.Theme = val
	case 2:
		sv.config.LogLevel = val
	case 3:
		sv.config.BeginnerMode = strings.EqualFold(val, "on") || strings.EqualFold(val, "true")
	case 4:
		sv.config.AIEnabled = strings.EqualFold(val, "on") || strings.EqualFold(val, "true")
	case 5:
		sv.config.AIOllamaModel = val
	case 6:
		sv.config.AnthropicModel = val
	case 7:
		sv.config.FilterEnabled = strings.EqualFold(val, "on") || strings.EqualFold(val, "true")
	case 8:
		sv.config.InterceptOn = strings.EqualFold(val, "on") || strings.EqualFold(val, "true")
	case 9:
		sv.config.TorRouting = strings.EqualFold(val, "on") || strings.EqualFold(val, "true")
	case 10:
		sv.config.VPNProxyURL = val
	}
	sv.config.Save()
}

// View renderiza el menú de configuración.
func (sv *SettingsView) View() string {
	if sv.width == 0 || sv.height == 0 {
		return "Loading..."
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).PaddingBottom(1).Align(lipgloss.Center)
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("229")).Background(lipgloss.Color("236"))
	normalStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	footerStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Align(lipgloss.Center).PaddingTop(1)

	var b strings.Builder
	b.WriteString(titleStyle.Render("⚙️ Settings") + "\n\n")

	for i, opt := range sv.Options {
		cursor := "  "
		style := normalStyle
		if i == sv.Cursor {
			cursor = "> "
			style = selectedStyle
		}
		b.WriteString(style.Render(cursor+opt) + "\n")
	}

	if sv.Editing {
		b.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Render("Enter new value: ") + sv.Input.View())
	}

	b.WriteString("\n" + footerStyle.Render("↑/↓: move  Enter: edit/apply  Esc: back"))

	return lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("205")).
		Width(sv.width - 4).
		Padding(1).
		Render(b.String())
}

// CloseSettingsMsg se envía cuando el usuario sale de la configuración.
type CloseSettingsMsg struct{}

// defaultConfig devuelve una configuración por defecto.
func defaultConfig() *utils.Config {
	return &utils.Config{
		ProxyPort:      8080,
		Theme:          "dark",
		LogLevel:       "info",
		BeginnerMode:   true,
		AIEnabled:      false,
		AIOllamaModel:  "mistral",
		AnthropicModel: "claude-3-5-sonnet-20241022",
		FilterEnabled:  false,
		InterceptOn:    false,
		TorRouting:     false,
		VPNProxyURL:    "",
	}
}
