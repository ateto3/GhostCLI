package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ghostcli/ghostcli/internal/proxy"
)

var (
	titleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	reqStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	resStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
)

// LogEntry representa una línea en el historial de tráfico
type LogEntry struct {
	Type    string // "REQ" o "RES"
	Method  string
	URL     string
	Status  int
	Headers map[string]string
	Body    []byte
}

// ProxyView es la vista principal de tráfico interceptado
type ProxyView struct {
	logs          []LogEntry
	lastReq       *proxy.Request // Última petición completa (para Repeater)
	lastResp      *proxy.Response
	width         int
	height        int
	interceptOn   bool
	scrollOffset  int // desplazamiento del scroll
	filterEnabled bool
	filterPattern string // dominio a mostrar, vacío = todo
	allowedHosts  []string
	blockedHosts  []string
	selectedIndex int // índice de la línea seleccionada
	statusMessage string
	statusTimer   int
	suggestions   []string
	tooltip       string
	workspaceName string
}

// NewProxyView crea una nueva vista de proxy
func NewProxyView() *ProxyView {
	return &ProxyView{
		logs:         make([]LogEntry, 0),
		allowedHosts: []string{}, // si no está vacío, solo mostrar estos
		blockedHosts: []string{
			"google.com",
			"google.es",
			"gstatic.com",
			"googleapis.com",
			"chromium.org",
			"chrome.com",
			"google-analytics.com",
			"googletagmanager.com",
			"fonts.googleapis.com",
			"fonts.gstatic.com",
			"accounts.google.com",
			"oauth2.googleapis.com",
			"play.google.com",
			"update.googleapis.com",
			"clientservices.googleapis.com",
			"clients2.google.com",
			"clients4.google.com",
			"clients5.google.com",
			"clients6.google.com",
			"optimizationguide-pa.googleapis.com",
			"safebrowsing.googleapis.com",
		},
		selectedIndex: 0,
	}
}

func (v *ProxyView) SetTooltip(t string) {
	v.tooltip = t
}

func (v *ProxyView) ToggleFilter() {
	v.filterEnabled = !v.filterEnabled
}

func (v *ProxyView) SetWorkspace(name string) {
	v.workspaceName = name
}

func (v *ProxyView) isBlocked(url string) bool {
	if !v.filterEnabled {
		return false
	}
	for _, host := range v.blockedHosts {
		if strings.Contains(url, host) {
			return true
		}
	}
	return false
}

// SetSize actualiza las dimensiones de la vista
func (v *ProxyView) SetSize(w, h int) {
	v.width = w
	v.height = h
}

// analyzeRequest genera sugerencias heurísticas basadas en la petición.
func (v *ProxyView) analyzeRequest(req *proxy.Request) {
	v.suggestions = nil

	// 1. Parámetros en URL (posible SQLi/XSS)
	if strings.Contains(req.URL, "?") {
		params := strings.Split(req.URL, "?")[1]
		if len(params) > 0 {
			v.suggestions = append(v.suggestions, fmt.Sprintf("🔍 Parameters detected: %s → Test SQLi/XSS", params))
		}
	}

	// 2. Cookies
	if _, ok := req.Headers["Cookie"]; ok {
		v.suggestions = append(v.suggestions, "🍪 Cookies present → Test session manipulation")
	}

	// 3. JWT
	if auth, ok := req.Headers["Authorization"]; ok && strings.HasPrefix(auth, "Bearer ") {
		token := strings.TrimPrefix(auth, "Bearer ")
		if strings.Count(token, ".") == 2 {
			v.suggestions = append(v.suggestions, "🔐 JWT detected → Test algorithm confusion, expiry, claims")
		}
	}

	// 4. GraphQL
	if strings.Contains(strings.ToLower(req.URL), "graphql") {
		v.suggestions = append(v.suggestions, "📊 GraphQL endpoint → Run introspection query")
	}

	// 5. POST con body
	if req.Method == "POST" && len(req.Body) > 0 {
		v.suggestions = append(v.suggestions, "📤 POST with body → Test parameter tampering, mass assignment")
	}

	// 6. Cabeceras de seguridad ausentes (solo sugerir si no están)
	if _, ok := req.Headers["Content-Security-Policy"]; !ok {
		v.suggestions = append(v.suggestions, "🛡️ No CSP header → Check for XSS protection")
	}

	// 7. File upload (Content-Type multipart)
	if ct, ok := req.Headers["Content-Type"]; ok && strings.Contains(ct, "multipart/form-data") {
		v.suggestions = append(v.suggestions, "📎 File upload detected → Test unrestricted upload, path traversal")
	}

	// Limitar a 5 sugerencias máximo
	if len(v.suggestions) > 5 {
		v.suggestions = v.suggestions[:5]
	}
}

// Init devuelve el comando inicial (ninguno)
func (v *ProxyView) Init() tea.Cmd {
	return nil
}

// Update procesa mensajes de Bubble Tea
func (v *ProxyView) Update(msg tea.Msg) (*ProxyView, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			if v.scrollOffset > 0 {
				v.scrollOffset--
			}
			return v, nil
		case tea.MouseButtonWheelDown:
			maxScroll := len(v.logs) - (v.height - 6)
			if maxScroll < 0 {
				maxScroll = 0
			}
			if v.scrollOffset < maxScroll {
				v.scrollOffset++
			}
			return v, nil
		case tea.MouseButtonLeft:
			if msg.Action == tea.MouseActionPress {
				line := msg.Y - 1 // ajusta según tu cabecera
				if line >= 0 {
					clickedIndex := v.scrollOffset + line
					if clickedIndex >= 0 && clickedIndex < len(v.logs) {
						v.selectedIndex = clickedIndex
					}
				}
			}
			return v, nil
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if v.selectedIndex > 0 {
				v.selectedIndex--
			}
			if v.scrollOffset > v.selectedIndex {
				v.scrollOffset = v.selectedIndex
			}
			return v, nil
		case "down", "j":
			if v.selectedIndex < len(v.logs)-1 {
				v.selectedIndex++
			}
			// Ajustar scroll para mantener visible la selección
			maxLogs := 50
			if v.selectedIndex >= v.scrollOffset+maxLogs {
				v.scrollOffset = v.selectedIndex - maxLogs + 1
			}
			return v, nil
		}
	case *proxy.Request:
		// Si está dentro del filtro se ignora
		if v.filterEnabled && v.isBlocked(msg.URL) {
			return v, nil // ignorar esta petición
		}
		v.lastReq = msg
		headers := make(map[string]string)
		for k, val := range msg.Headers {
			headers[k] = val
		}
		v.logs = append(v.logs, LogEntry{
			Type:    "REQ",
			Method:  msg.Method,
			URL:     msg.URL,
			Headers: headers,
			Body:    msg.Body,
		})
		maxScroll := len(v.logs) - (v.height - 6)
		if maxScroll < 0 {
			maxScroll = 0
		}
		if v.scrollOffset >= maxScroll-1 {
			v.scrollOffset = maxScroll
		}
		v.analyzeRequest(msg)
	case *proxy.Response:
		v.lastResp = msg
		headers := make(map[string]string)
		for k, val := range msg.Headers {
			headers[k] = val
		}
		v.logs = append(v.logs, LogEntry{
			Type:    "RES",
			Status:  msg.StatusCode,
			Headers: headers,
			Body:    msg.Body,
		})
		maxScroll := len(v.logs) - (v.height - 6)
		if maxScroll < 0 {
			maxScroll = 0
		}
		if v.scrollOffset >= maxScroll-1 {
			v.scrollOffset = maxScroll
		}
	}
	var maxLogs int
	// Limitar número de logs
	if v.height > 10 {
		maxLogs = v.height - 8
	}
	if len(v.logs) > maxLogs {
		removed := len(v.logs) - maxLogs
		v.logs = v.logs[removed:]
		v.selectedIndex -= removed
		if v.selectedIndex < 0 {
			v.selectedIndex = 0
		}
		v.scrollOffset -= removed
		if v.scrollOffset < 0 {
			v.scrollOffset = 0
		}
	}

	return v, nil
}

// GetLastRequest devuelve la última petición completa
func (v *ProxyView) GetLastRequest() *proxy.Request {
	return v.lastReq
}

// AddLogEntry añade una entrada manualmente (llamado por el interceptor)
func (v *ProxyView) AddLogEntry(req *proxy.Request, resp *proxy.Response) {
	if req != nil {
		v.lastReq = req
		headers := make(map[string]string)
		for k, val := range req.Headers {
			headers[k] = val
		}
		v.logs = append(v.logs, LogEntry{
			Type:    "REQ",
			Method:  req.Method,
			URL:     req.URL,
			Headers: headers,
			Body:    req.Body,
		})
	}
	if resp != nil {
		v.lastResp = resp
		headers := make(map[string]string)
		for k, val := range resp.Headers {
			headers[k] = val
		}
		v.logs = append(v.logs, LogEntry{
			Type:    "RES",
			Status:  resp.StatusCode,
			Headers: headers,
			Body:    resp.Body,
		})
	}
	// Limitar logs
	if len(v.logs) > 100 {
		v.logs = v.logs[len(v.logs)-100:]
	}
}

func (v *ProxyView) GetSelectedRequest() *proxy.Request {
	if v.selectedIndex < 0 || v.selectedIndex >= len(v.logs) {
		return nil
	}
	entry := v.logs[v.selectedIndex]
	if entry.Type != "REQ" {
		// buscar la petición más cercana hacia atrás
		for i := v.selectedIndex - 1; i >= 0; i-- {
			if v.logs[i].Type == "REQ" {
				entry = v.logs[i]
				break
			}
		}
		if entry.Type != "REQ" {
			return nil
		}
	}
	// Reconstruir request desde el log
	return &proxy.Request{
		Method:  entry.Method,
		URL:     entry.URL,
		Headers: entry.Headers,
		Body:    entry.Body,
	}
}

func (v *ProxyView) SetAISuggestions(suggestions []string) {
	// Reemplazar sugerencias anteriores del AI, manteniendo las heurísticas
	// o simplemente añadir al slice existente
	v.suggestions = append(v.suggestions, suggestions...)
}

func (v *ProxyView) SetStatus(msg string) {
	v.statusMessage = msg
	v.statusTimer = 3 // segundos, puedes usar un goroutine para limpiarlo después
}

// View renderiza la vista de tráfico
func (v *ProxyView) View() string {
	if v.width == 0 || v.height == 0 {
		return "Initializing UI..."
	}

	var s strings.Builder

	// Cabecera
	headerStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("62")).
		Foreground(lipgloss.Color("255")).
		Bold(true).
		Align(lipgloss.Center).
		Width(v.width)
	s.WriteString(headerStyle.Render("GhostCLI Proxy Traffic (Live)") + "\n")

	contentHeight := v.height - 4
	if contentHeight < 2 {
		contentHeight = 2
	}

	logBox := lipgloss.NewStyle().
		Height(contentHeight).
		Width(v.width).
		PaddingLeft(2)

	var logContent strings.Builder
	if len(v.logs) == 0 {
		logContent.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Italic(true).Render("Waiting for traffic... 🌐"))
	} else {
		// Determinar el rango visible
		maxVisible := v.height - 6
		if maxVisible < 1 {
			maxVisible = 1
		}
		start := v.scrollOffset
		end := start + maxVisible
		if end > len(v.logs) {
			end = len(v.logs)
		}
		if start > len(v.logs) {
			start = 0
		}

		visibleLogs := v.logs[start:end]

		for i, l := range visibleLogs {
			realIndex := start + i
			lineStyle := lipgloss.NewStyle()
			if realIndex == v.selectedIndex {
				lineStyle = lineStyle.
					Background(lipgloss.Color("#0F172A")). // morado // blanco
					Bold(true)
			}
			switch l.Type {
			case "REQ":
				logContent.WriteString(lineStyle.Render(reqStyle.Render(fmt.Sprintf("▶  %s\t%s\n", l.Method, l.URL))))
			case "RES":
				statusColor := "42"
				if l.Status >= 400 && l.Status < 500 {
					statusColor = "214"
				} else if l.Status >= 500 {
					statusColor = "196"
				}
				statusStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(statusColor))
				logContent.WriteString(lineStyle.Render(statusStyle.Render(fmt.Sprintf("◀  Status: %d\n", l.Status))))
			default:
				statusColor := "42"
				if l.Status >= 400 && l.Status < 500 {
					statusColor = "214"
				} else if l.Status >= 500 {
					statusColor = "196"
				}
				statusStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(statusColor))
				logContent.WriteString(lineStyle.Render(statusStyle.Render(fmt.Sprintf("◀  Status: %d\n", l.Status))))
			}
		}
	}

	s.WriteString(logBox.Render(logContent.String()) + "\n")

	if v.statusTimer > 0 {
		statusStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Background(lipgloss.Color("236")).
			Width(v.width).
			Align(lipgloss.Center)
		s.WriteString(statusStyle.Render(v.statusMessage) + "\n")
		v.statusTimer--
	}

	if len(v.suggestions) > 0 {
		sugStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")). // amarillo claro
			Background(lipgloss.Color("236")). // fondo oscuro
			Width(v.width - 2).
			PaddingLeft(2)

		var sugText strings.Builder
		sugText.WriteString("💡 Suggestions:\n")
		for _, s := range v.suggestions {
			sugText.WriteString("  • " + s + "\n")
		}
		s.WriteString(sugStyle.Render(sugText.String()) + "\n")
	}

	// Footer mejorado
	interceptStatus := "ON"
	if !v.interceptOn {
		interceptStatus = "OFF"
	}
	filterStatus := "ON"
	if !v.filterEnabled {
		filterStatus = "OFF"
	}

	footerBg := lipgloss.NewStyle().
		Background(lipgloss.Color("63")).
		Foreground(lipgloss.Color("255")).
		Bold(true).
		Padding(0, 1).
		Width(v.width).
		Align(lipgloss.Center)

	keyStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("63")).
		Foreground(lipgloss.Color("229")).
		Bold(true)

	workspaceLabel := "workspace: default"
	if v.workspaceName != "" {
		workspaceLabel = "workspace: " + v.workspaceName
	}
	footerText := fmt.Sprintf("%s salir | %s repetir | %s %s | %s filtro (%s) | %s",
		keyStyle.Render("[Q]"),
		keyStyle.Render("[R]"),
		keyStyle.Render("[I]"),
		interceptStatus,
		keyStyle.Render("[F]"),
		filterStatus,
		workspaceLabel,
	)
	s.WriteString(footerBg.Render(footerText))
	if v.tooltip != "" {
		tooltipStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true).
			Width(v.width).
			Align(lipgloss.Center)
		s.WriteString(tooltipStyle.Render("💡 "+v.tooltip) + "\n")
	}
	return s.String()
}

func (v *ProxyView) SetIntercept(on bool) {
	v.interceptOn = on
}
