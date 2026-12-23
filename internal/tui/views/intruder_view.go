package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ghostcli/ghostcli/internal/fuzzer"
	"github.com/ghostcli/ghostcli/internal/proxy"
)

// AttackType define el modo de ataque (igual que Burp Suite).
type AttackType string

const (
	SniperAttack       AttackType = "sniper"
	BatteringRamAttack AttackType = "batteringram"
	PitchforkAttack    AttackType = "pitchfork"
	ClusterBombAttack  AttackType = "clusterbomb"
)

// FuzzResult representa un resultado de fuzzing.
type FuzzResult struct {
	Payload    string
	StatusCode int
	Length     int
	Error      string
}

type MarkerPosition struct {
	Type string
	Name string
}

// IntruderView es la vista de fuzzing estilo Burp Suite Intruder.
type IntruderView struct {
	width         int
	height        int
	request       *proxy.Request
	positions     []MarkerPosition // marcadores extraídos
	payloads      []string
	mode          AttackType
	results       []FuzzResult
	sessionID     string
	active        int // 0: payloads (textarea), 1: botón start
	payloadsInput textarea.Model
	engine        *fuzzer.Engine
	loading       bool
	message       string
	tooltip       string
}

// NewIntruderView crea una nueva vista de Intruder.
func NewIntruderView(engine *fuzzer.Engine) *IntruderView {
	ta := textarea.New()
	ta.Placeholder = "Carga payloads (uno por línea)..."
	ta.ShowLineNumbers = true
	ta.SetHeight(6)

	return &IntruderView{
		mode:          SniperAttack,
		payloadsInput: ta,
		engine:        engine,
	}
}

func (v *IntruderView) SetTooltip(t string) {
	v.tooltip = t
}

// SetRequest carga una petición en el Intruder y extrae los marcadores.
func (v *IntruderView) SetRequest(req *proxy.Request) {
	v.request = req
	urlProcessed, urlPos := fuzzer.ExtractMarkers(req.URL)
	bodyProcessed, bodyPos := fuzzer.ExtractMarkers(string(req.Body))
	v.request.URL = urlProcessed
	v.request.Body = []byte(bodyProcessed)

	v.positions = nil
	for _, p := range urlPos {
		v.positions = append(v.positions, MarkerPosition{Type: "param", Name: p})
	}
	for _, p := range bodyPos {
		v.positions = append(v.positions, MarkerPosition{Type: "body", Name: p})
	}
	v.results = nil
	v.sessionID = ""
	v.message = ""
	v.active = 0
}

// SetSize actualiza las dimensiones.
func (v *IntruderView) SetSize(w, h int) {
	v.width = w
	v.height = h
	v.payloadsInput.SetWidth(w - 4)
}

// Init implementa tea.Model.
func (v *IntruderView) Init() tea.Cmd {
	return textarea.Blink
}

// Update maneja eventos de teclado y mensajes.
func (v *IntruderView) Update(msg tea.Msg) (*IntruderView, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			v.active = (v.active + 1) % 2
			if v.active == 0 {
				v.payloadsInput.Focus()
			} else {
				v.payloadsInput.Blur()
			}
			return v, nil
		case "ctrl+s":
			if !v.loading {
				return v, v.startFuzzing()
			}
		case "ctrl+r":
			v.results = nil
			v.sessionID = ""
			v.message = ""
			return v, nil
		}
	}

	if v.active == 0 {
		v.payloadsInput, cmd = v.payloadsInput.Update(msg)
		cmds = append(cmds, cmd)
	}

	return v, tea.Batch(cmds...)
}

// startFuzzing inicia el proceso de fuzzing.
func (v *IntruderView) startFuzzing() tea.Cmd {
	v.loading = true
	v.results = nil

	// Parsear payloads desde el textarea
	lines := strings.Split(v.payloadsInput.Value(), "\n")
	var payloads []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			payloads = append(payloads, line)
		}
	}

	if len(payloads) == 0 || len(v.positions) == 0 || v.request == nil {
		v.loading = false
		v.message = "Necesitas payloads y al menos un marcador §"
		return nil
	}

	// Construir posiciones para el fuzzer
	var positions []fuzzer.Position
	for _, p := range v.positions {
		positions = append(positions, fuzzer.Position{Type: p.Type, Name: p.Name})
	}

	config := fuzzer.FuzzConfig{
		BaseRequest: v.request,
		Payloads:    payloads,
		Positions:   positions,
		Mode:        string(v.mode),
		Concurrency: 1,
	}

	return func() tea.Msg {
		sessionID, err := v.engine.StartSession(config)
		if err != nil {
			return err
		}
		// Esperar a que termine (modo síncrono para MVP)
		for {
			session, err := v.engine.GetSession(sessionID)
			if err == nil && session.Completed {
				var results []FuzzResult
				for _, r := range session.Results {
					errStr := ""
					if r.Error != nil {
						errStr = r.Error.Error()
					}
					results = append(results, FuzzResult{
						Payload:    r.Payload,
						StatusCode: r.StatusCode,
						Length:     r.BodyLength,
						Error:      errStr,
					})
				}
				return struct {
					sessionID string
					results   []FuzzResult
				}{sessionID, results}
			}
			// time.Sleep(100 * time.Millisecond)
		}
	}
}

// View renderiza la vista del Intruder.
func (v *IntruderView) View() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	focusedStyle := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("205"))
	normalStyle := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("240"))

	var b strings.Builder
	b.WriteString(titleStyle.Render("💥 Intruder") + "\n\n")

	// Mostrar petición base y marcadores
	b.WriteString(titleStyle.Render("Base Request") + "\n")
	if v.request != nil {
		b.WriteString(fmt.Sprintf("%s %s\n", v.request.Method, v.request.URL))
		b.WriteString(fmt.Sprintf("Posiciones: %v\n\n", v.positions))
	} else {
		b.WriteString("(sin petición cargada)\n\n")
	}

	// Payloads
	payloadStyle := normalStyle
	if v.active == 0 {
		payloadStyle = focusedStyle
	}
	b.WriteString(titleStyle.Render("Payloads") + " (Ctrl+S para iniciar, Ctrl+R limpiar)\n")
	b.WriteString(payloadStyle.Render(v.payloadsInput.View()) + "\n")

	// Botón enviar y progreso
	startStyle := normalStyle
	if v.active == 1 {
		startStyle = focusedStyle
	}
	if v.loading {
		progress := 0
		if v.sessionID != "" {
			progress = int(float64(len(v.results)) / float64(len(v.payloadsInput.Value())) * 100)
		}
		b.WriteString(startStyle.Render(fmt.Sprintf("⏳ Fuzzing... %d%%", progress)) + "\n")
	} else {
		b.WriteString(startStyle.Render("[ Start Fuzz (Ctrl+S) ]") + "\n")
	}

	// Mensajes
	if v.message != "" {
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render(v.message) + "\n")
	}

	// Resultados
	if len(v.results) > 0 {
		b.WriteString("\n" + titleStyle.Render("Results") + "\n")
		b.WriteString(fmt.Sprintf("%-30s %6s %8s\n", "Payload", "Status", "Length"))
		for _, r := range v.results {
			b.WriteString(fmt.Sprintf("%-30s %6d %8d\n", r.Payload, r.StatusCode, r.Length))
		}
	}

	// Footer
	footerStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("63")).
		Foreground(lipgloss.Color("255")).
		Bold(true).
		Width(v.width).
		Align(lipgloss.Center)

	footerText := "[Esc] Volver | [Tab] Cambiar foco | [Ctrl+S] Iniciar | [Ctrl+R] Limpiar resultados"
	b.WriteString("\n" + footerStyle.Render(footerText))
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

// GetSelectedRequest devuelve la petición seleccionada (no aplica).
func (v *IntruderView) GetSelectedRequest() *proxy.Request {
	return v.request
}
