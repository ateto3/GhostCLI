package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/ghostcli/ghostcli/internal/agent"
	"github.com/ghostcli/ghostcli/internal/browser"
	"github.com/ghostcli/ghostcli/internal/fuzzer"
	"github.com/ghostcli/ghostcli/internal/har"
	"github.com/ghostcli/ghostcli/internal/proxy"
	"github.com/ghostcli/ghostcli/internal/replay"
	"github.com/ghostcli/ghostcli/internal/report"
	"github.com/ghostcli/ghostcli/internal/tui/views"
	"github.com/ghostcli/ghostcli/internal/utils"
	"github.com/ghostcli/ghostcli/internal/workspace"
)

type AppModel struct {
	proxyView         *views.ProxyView
	repeaterView      *views.RepeaterView
	intruderView      *views.IntruderView
	onboardingView    *views.OnboardingView
	helpView          *views.HelpView
	settingsView      *views.SettingsView
	diffView          *views.DiffView
	activeView        string
	width             int
	height            int
	proxyEngine       *proxy.ProxyEngine
	sandbox           *agent.Sandbox
	commandMode       bool
	commandInput      textinput.Model
	fuzzer            *fuzzer.Engine
	attackPlan        *agent.AttackPlan
	stepIndex         int
	aiResults         strings.Builder
	attackRunning     bool
	aiThinking        bool
	showOnboarding    bool
	beginnerMode      bool
	aiCancel          context.CancelFunc
	discoveryView     *views.DiscoveryView
	discovery         *agent.DiscoveryInterceptor
	history           *agent.HistoryInterceptor
	Program           *tea.Program
	sessionStore      replay.SessionStore
	currentReport     *report.Report
	config            *utils.Config
	requestCount      int
	lastAIExplanation string
	showSettings      bool
	browserRunning    bool
	autoPentest       *agent.AutoPentest
	workspaceManager  *workspace.Manager
	currentWorkspace  string
	sessionFactory    func(name string) (replay.SessionStore, error)
	proxyPort         int
}

type VulnerabilityFoundMsg struct {
	Finding report.Finding
}

type AISuggestionsMsg struct {
	Suggestions []string
}

type StepResult struct {
	Response    *proxy.Response
	Explanation string
	Finding     *report.Finding
}

func NewAppModel(
	engine *proxy.ProxyEngine,
	sandbox *agent.Sandbox,
	discovery *agent.DiscoveryInterceptor,
	history *agent.HistoryInterceptor,
	session replay.SessionStore,
	beginner bool,
	cfg *utils.Config,
	ws *workspace.Manager,
	currentWS string,
	sessionFactory func(name string) (replay.SessionStore, error),
	proxyPort int,
) *AppModel {
	ci := textinput.New()
	ci.Placeholder = "ai: describe tu ataque..."
	ci.Width = 50
	fuzzerEngine := fuzzer.NewEngine()
	if cfg == nil {
		cfg, _ = utils.LoadConfig()
	}
	if beginner {
		cfg.BeginnerMode = true
		cfg.Save()
	}
	m := &AppModel{
		proxyView:        views.NewProxyView(),
		repeaterView:     views.NewRepeaterView(),
		intruderView:     views.NewIntruderView(fuzzerEngine),
		onboardingView:   views.NewOnboardingView(),
		helpView:         views.NewHelpView(),
		settingsView:     views.NewSettingsView(cfg),
		diffView:         views.NewDiffView(),
		activeView:       "proxy",
		proxyEngine:      engine,
		sandbox:          sandbox,
		commandInput:     ci,
		fuzzer:           fuzzerEngine,
		discoveryView:    views.NewDiscoveryView(),
		discovery:        discovery,
		history:          history,
		sessionStore:     session,
		showOnboarding:   !cfg.OnboardingDone,
		config:           cfg,
		workspaceManager: ws,
		currentWorkspace: currentWS,
		sessionFactory:   sessionFactory,
		proxyPort:        proxyPort,
	}
	// Sincronizar el estado inicial de interceptación con el ProxyView
	if engine != nil {
		m.proxyView.SetIntercept(engine.InterceptHTTPS)
	}
	m.autoPentest = agent.NewAutoPentest(sandbox)
	return m
}

var currentReport *report.Report

func (m *AppModel) initReport() {
	currentReport = report.NewReport("GhostCLI Security Audit")
}

func (m *AppModel) addFinding(title, severity, endpoint, description, remediation, evidence string) {
	if m.currentReport == nil {
		m.initReport()
	}
	f := report.Finding{
		Title:       title,
		Severity:    severity,
		Endpoint:    endpoint,
		Description: description,
		Remediation: remediation,
		Evidence:    evidence,
	}
	m.currentReport.AddFinding(f)

	// Notificar a la TUI para mostrar la vulnerabilidad
	if m.Program != nil {
		m.Program.Send(VulnerabilityFoundMsg{Finding: f})
	}
}

func (m *AppModel) ShowVulnerability(f report.Finding) {
	content := fmt.Sprintf(
		"**Severity:** %s\n\n**Endpoint:** %s\n\n**Description:**\n%s\n\n**Impact:**\n%s\n\n**Remediation:**\n%s\n\n**Evidence:**\n```\n%s\n```",
		f.Severity,
		f.Endpoint,
		f.Description,
		getImpactForSeverity(f.Severity),
		f.Remediation,
		f.Evidence,
	)
	m.helpView.Show(f.Title, content)
}

func getImpactForSeverity(severity string) string {
	switch severity {
	case "Critical":
		return "This vulnerability can lead to complete system compromise."
	case "High":
		return "This vulnerability can expose sensitive data or allow unauthorized access."
	case "Medium":
		return "This vulnerability may be exploited under certain conditions."
	case "Low":
		return "This vulnerability poses limited risk but should be fixed."
	default:
		return "Impact unknown."
	}
}

func (m *AppModel) SetProxyEngine(pe *proxy.ProxyEngine) {
	m.proxyEngine = pe
	if pe != nil {
		m.proxyView.SetIntercept(pe.InterceptHTTPS)
	}
}

func (m *AppModel) Init() tea.Cmd {
	if m.showOnboarding {
		return m.onboardingView.Init()
	}
	return tea.Batch(m.proxyView.Init(), m.repeaterView.Init())
}

func (m *AppModel) switchWorkspace(name string) error {
	if m.workspaceManager == nil {
		return fmt.Errorf("workspace manager no disponible")
	}
	if err := m.workspaceManager.Use(name); err != nil {
		return err
	}
	store, err := m.sessionFactory(name)
	if err != nil {
		return err
	}
	m.currentWorkspace = name
	m.sessionStore = store
	m.proxyView.SetWorkspace(name)
	agent.PublishStreamEvent("workspace.changed", name)
	return nil
}

// executeAttackPlan ejecuta paso a paso el plan de ataque generado por el AI Sandbox.
// Cada paso puede ser un "repeat" (modificar y reenviar petición) o un "fuzz" (fuzzing).
// Al finalizar, los hallazgos se añaden automáticamente al informe de auditoría.
func (m *AppModel) executeAttackPlan() tea.Cmd {
	// Si no hay plan o ya terminamos todos los pasos
	if m.attackPlan == nil || m.stepIndex >= len(m.attackPlan.Steps) {
		m.attackRunning = false
		// Guardar informe automáticamente si hay hallazgos
		if m.currentReport != nil && len(m.currentReport.Findings) > 0 {
			go func() {
				home, _ := os.UserHomeDir()
				reportDir := filepath.Join(home, ".ghostcli", "reports")
				os.MkdirAll(reportDir, 0755)
				timestamp := time.Now().Format("20060102-150405")
				baseName := filepath.Join(reportDir, fmt.Sprintf("audit-%s", timestamp))
				m.currentReport.SaveJSON(baseName + ".json")
				m.currentReport.SaveMarkdown(baseName + ".md")
				m.currentReport.SavePDF(baseName + ".pdf")
				log.Printf("Informe guardado en %s.{json,md,pdf}", baseName)
			}()
		}
		// Enviar resultado final acumulado al Repeater
		return func() tea.Msg {
			return &proxy.Response{
				StatusCode: 200,
				Headers:    map[string]string{"Content-Type": "text/plain"},
				Body:       []byte(m.aiResults.String()),
			}
		}
	}

	step := m.attackPlan.Steps[m.stepIndex]
	m.stepIndex++
	m.attackRunning = true

	baseReq := m.proxyView.GetLastRequest()
	if baseReq == nil {
		m.aiResults.WriteString("Error: no hay petición base para el ataque\n")
		return m.executeAttackPlan() // saltar al siguiente paso
	}

	switch step.Action {
	case "repeat":
		req := proxy.CloneRequest(baseReq)
		if step.Modifications != nil {
			if step.Modifications.Method != "" {
				req.Method = step.Modifications.Method
			}
			for k, v := range step.Modifications.Headers {
				req.Headers[k] = v
			}
			if step.Modifications.Body != "" {
				req.Body = []byte(step.Modifications.Body)
			}
		}
		return func() tea.Msg {
			resp, err := proxy.SendRequest(req)
			if err != nil {
				m.aiResults.WriteString(fmt.Sprintf("Error en repeat: %v\n", err))
				return err
			}
			// Analizar respuesta en busca de vulnerabilidades
			m.analyzeResponseForVulnerabilities(resp)
			explanation := generateRepeatExplanation(step, resp)
			return StepResult{Response: resp, Explanation: explanation}
		}

	case "fuzz":
		positions := make([]fuzzer.Position, len(step.Positions))
		for i, p := range step.Positions {
			positions[i] = fuzzer.Position{Type: p.Type, Name: p.Name}
		}
		config := fuzzer.FuzzConfig{
			BaseRequest: baseReq,
			Payloads:    step.Payloads,
			Positions:   positions,
			Mode:        "sniper",
			Concurrency: 1,
		}
		sessionID, err := m.fuzzer.StartSession(config)
		if err != nil {
			m.aiResults.WriteString(fmt.Sprintf("Error al iniciar fuzzing: %v\n", err))
			return m.executeAttackPlan()
		}

		return func() tea.Msg {
			deadline := time.After(60 * time.Second)
			for {
				select {
				case <-deadline:
					return &proxy.Response{
						StatusCode: 408,
						Headers:    map[string]string{"Content-Type": "text/plain"},
						Body:       []byte("Fuzzing timeout después de 60 segundos"),
					}
				default:
					session, err := m.fuzzer.GetSession(sessionID)
					if err == nil && session.Completed {
						var sb strings.Builder
						sb.WriteString(fmt.Sprintf("Fuzzing completado (%d payloads):\n", session.Total))
						for _, r := range session.Results {
							sb.WriteString(fmt.Sprintf("  Payload: %s -> Status: %d (Length: %d)\n",
								r.Payload, r.StatusCode, r.BodyLength))
							// Registrar hallazgo si el status code es anormal
							if r.StatusCode >= 500 || (r.StatusCode >= 200 && r.StatusCode < 300 && r.BodyLength > 0) {
								m.addFinding(
									fmt.Sprintf("Fuzzing anomalía en %s", step.Positions[0].Name),
									determineSeverity(r.StatusCode),
									baseReq.URL,
									fmt.Sprintf("El payload '%s' produjo una respuesta con status %d y longitud %d",
										r.Payload, r.StatusCode, r.BodyLength),
									"Revisar manualmente el parámetro para descartar falsos positivos",
									fmt.Sprintf("Payload: %s\nStatus: %d\nLength: %d", r.Payload, r.StatusCode, r.BodyLength),
								)
							}
						}
						explanation := generateFuzzExplanation(session, step)
						return StepResult{
							Response: &proxy.Response{
								StatusCode: 200,
								Headers:    map[string]string{"Content-Type": "text/plain"},
								Body:       []byte(sb.String()),
							},
							Explanation: explanation,
						}
					}
					time.Sleep(100 * time.Millisecond)
				}
			}
		}
	}
	return nil
}

func generateRepeatExplanation(step agent.AttackStep, resp *proxy.Response) string {
	var sb strings.Builder
	sb.WriteString("## Step: Repeating Request\n\n")
	sb.WriteString("**Action:** I resent the request")

	if step.Modifications != nil {
		if step.Modifications.Method != "" {
			sb.WriteString(fmt.Sprintf(" with method changed to **%s**", step.Modifications.Method))
		}
		if len(step.Modifications.Headers) > 0 {
			sb.WriteString(" with modified headers")
		}
		if step.Modifications.Body != "" {
			sb.WriteString(" with a modified body")
		}
	} else {
		sb.WriteString(" without modifications (baseline request)")
	}

	sb.WriteString(fmt.Sprintf(".\n\n**Result:** Server returned status **%d**.\n\n", resp.StatusCode))
	sb.WriteString("**Why?** Repeating requests helps us understand how the server responds under different conditions.\n")
	sb.WriteString("By isolating one change at a time, we can identify which parameter triggers an unexpected behavior.\n")

	return sb.String()
}

func generateFuzzExplanation(session *fuzzer.FuzzSession, step agent.AttackStep) string {
	var sb strings.Builder
	sb.WriteString("## Step: Fuzzing\n\n")
	sb.WriteString(fmt.Sprintf("**Action:** I tested **%d payloads** against **%v**.\n\n", len(session.Results), step.Positions))
	sb.WriteString("**Why?** Fuzzing helps discover vulnerabilities by sending unexpected or malicious input.\n")
	sb.WriteString("Each payload tests a different scenario (e.g., SQL injection, XSS, path traversal).\n\n")

	// Buscar anomalías
	anomalies := 0
	for _, r := range session.Results {
		if r.StatusCode >= 500 || (r.StatusCode >= 200 && r.StatusCode < 300 && r.BodyLength > 0) {
			anomalies++
		}
	}
	if anomalies > 0 {
		sb.WriteString(fmt.Sprintf("⚠️ **Found %d anomalous responses** (out of %d payloads).\n\n", anomalies, len(session.Results)))
	} else {
		sb.WriteString("✅ No anomalies detected in this fuzzing session.\n\n")
	}

	return sb.String()
}

// analyzeResponseForVulnerabilities analiza una respuesta HTTP en busca de vulnerabilidades comunes
// y añade hallazgos al informe automáticamente.
func (m *AppModel) analyzeResponseForVulnerabilities(resp *proxy.Response) {
	body := string(resp.Body)
	headers := resp.Headers

	// Detectar SQL injection
	if strings.Contains(body, "SQL syntax") || strings.Contains(body, "mysql_fetch") ||
		strings.Contains(body, "ORA-") || strings.Contains(body, "unclosed quotation mark") {
		m.addFinding(
			"Posible SQL Injection",
			"High",
			m.proxyView.GetLastRequest().URL,
			"La aplicación devuelve errores de base de datos en respuesta a payloads SQL.",
			"Usar consultas parametrizadas (prepared statements) en todas las consultas a base de datos.",
			body[:min(len(body), 500)],
		)
	}

	// Detectar XSS reflejado
	if strings.Contains(body, "<script>alert(1)</script>") || strings.Contains(body, "onerror=alert(1)") {
		m.addFinding(
			"Posible Cross-Site Scripting (XSS)",
			"Medium",
			m.proxyView.GetLastRequest().URL,
			"La aplicación refleja payloads JavaScript sin escaparlos.",
			"Escapar todas las salidas HTML usando entidades (ej. html/template en Go, esc_js en PHP).",
			body[:min(len(body), 500)],
		)
	}

	// Detectar falta de headers de seguridad
	if _, ok := headers["Content-Security-Policy"]; !ok {
		m.addFinding(
			"Falta Content-Security-Policy",
			"Low",
			m.proxyView.GetLastRequest().URL,
			"El servidor no envía el header Content-Security-Policy, lo que facilita ataques XSS.",
			"Añadir una política CSP restrictiva, por ejemplo: default-src 'self'; script-src 'self'",
			"",
		)
	}

	if _, ok := headers["X-Content-Type-Options"]; !ok {
		m.addFinding(
			"Falta X-Content-Type-Options",
			"Low",
			m.proxyView.GetLastRequest().URL,
			"El servidor no envía el header X-Content-Type-Options: nosniff.",
			"Añadir 'X-Content-Type-Options: nosniff' en la configuración del servidor.",
			"",
		)
	}
}

// determineSeverity asigna una severidad basada en el código de estado.
func determineSeverity(statusCode int) string {
	switch {
	case statusCode >= 500:
		return "High"
	case statusCode >= 400:
		return "Medium"
	case statusCode >= 200 && statusCode < 300:
		return "Low"
	default:
		return "Info"
	}
}

func (m *AppModel) startAISandbox(prompt string) {
	m.aiThinking = true
	_, cancel := context.WithCancel(context.Background())
	m.aiCancel = cancel

	lastReq := m.proxyView.GetLastRequest()
	go func() {
		plan, err := m.sandbox.Execute(prompt, lastReq)
		if err != nil {
			log.Printf("AI Sandbox error: %v", err)
		} else {
			m.attackPlan = plan
			m.stepIndex = 0
			m.aiResults.Reset()
			m.Program.Send(plan) // opcional, para iniciar ejecución
		}
		m.aiThinking = false
	}()
}

func (m *AppModel) showAIResults() {
	resp := &proxy.Response{
		StatusCode: 200,
		Headers:    map[string]string{"Content-Type": "text/plain"},
		Body:       []byte(m.aiResults.String()),
	}
	m.repeaterView.SetResponse(resp)
	m.activeView = "repeater"
}

func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.proxyView.SetSize(msg.Width, msg.Height)
		m.repeaterView.SetSize(msg.Width, msg.Height)
		m.intruderView.SetSize(msg.Width, msg.Height)
		m.discoveryView.SetSize(msg.Width, msg.Height)

	case tea.KeyMsg:
		k := msg.String()
		// Si la ayuda está visible, actualizar solo ella:
		if m.helpView.IsVisible() {
			m.helpView, cmd = m.helpView.Update(msg)
			return m, tea.Batch(cmd)
		}

		// --- Comportamiento especial: cancelar pensamiento del AI ---
		if m.aiThinking && (Matches(k, DefaultKeyMap.Quit)) {
			m.aiCancel()
			m.aiThinking = false
			return m, nil
		}

		// --- Modo comando ---
		if m.commandMode {
			switch {
			case Matches(k, DefaultKeyMap.BackToProxy):
				m.commandMode = false
				m.commandInput.Blur()
				return m, nil

			case k == "enter":
				prompt := m.commandInput.Value()
				m.commandInput.SetValue("")
				m.commandMode = false
				m.commandInput.Blur()
				args := strings.Fields(prompt)

				switch args[0] {
				case ":ai_results":
					m.showAIResults()
					return m, nil
				case ":settings":
					m.showSettings = true
					m.settingsView = views.NewSettingsView(m.config) // recargar por si hubo cambios
					return m, nil
				case ":workspace", ":ws":
					ws, _ := workspace.NewManager()
					names, _ := ws.List()
					m.proxyView.SetStatus(fmt.Sprintf("Workspaces: %v", names))
					return m, nil
				case ":workspace use", ":ws use":
					name := strings.TrimSpace(strings.TrimPrefix(prompt, "workspace use "))
					ws, _ := workspace.NewManager()
					if err := ws.Use(name); err != nil {
						m.proxyView.SetStatus(err.Error())
					} else {
						m.proxyView.SetStatus("Workspace cambiado a " + name)
					}
					return m, nil

				case ":workspace new", ":ws new":
					name := strings.TrimSpace(strings.TrimPrefix(prompt, "workspace new "))
					if m.workspaceManager == nil {
						m.proxyView.SetStatus("Workspace manager no disponible")
					} else if err := m.workspaceManager.Create(name); err != nil {
						m.proxyView.SetStatus(err.Error())
					} else {
						m.proxyView.SetStatus("Workspace creado: " + name)
					}
					return m, nil
				case ":workspace rm", ":ws rm":
					name := strings.TrimSpace(strings.TrimPrefix(prompt, "workspace rm "))
					if m.workspaceManager == nil {
						m.proxyView.SetStatus("Workspace manager no disponible")
					} else if err := m.workspaceManager.Remove(name); err != nil {
						m.proxyView.SetStatus(err.Error())
					} else {
						m.proxyView.SetStatus("Workspace eliminado: " + name)
					}
					return m, nil
				case ":auto":
					target := strings.TrimSpace(strings.TrimPrefix(prompt, "auto "))
					go m.runAutoPentest(target)
					return m, nil
				case ":import":
					filename := strings.TrimSpace(strings.TrimPrefix(prompt, "import "))
					reqs, resps, err := har.Import(filename)
					if err != nil {
						m.proxyView.SetStatus("Error importando: " + err.Error())
					} else {
						for _, req := range reqs {
							m.history.OnRequest(req)
							m.proxyView.AddLogEntry(req, nil)
						}
						for _, resp := range resps {
							m.history.OnResponse(resp)
							m.proxyView.AddLogEntry(nil, resp)
						}
						m.proxyView.SetStatus(fmt.Sprintf("Importados %d peticiones", len(reqs)))
					}
					return m, nil
				case ":export":
					filename := strings.TrimSpace(strings.TrimPrefix(prompt, "export "))
					reqs := m.history.ListRequests()
					resps := m.history.ListResponses()
					if err := har.Export(reqs, resps, filename); err != nil {
						m.proxyView.SetStatus("Error exportando: " + err.Error())
					} else {
						m.proxyView.SetStatus("Exportado a " + filename)
					}
					return m, nil
				case ":browse ":
					target := strings.TrimSpace(strings.TrimPrefix(prompt, "browse "))
					if m.browserRunning {
						m.proxyView.SetStatus("Browser already running")
					} else {
						m.browserRunning = true
						go func() {
							defer func() { m.browserRunning = false }()
							if err := browser.Run(browser.DefaultConfig(target, fmt.Sprintf("127.0.0.1:%d", m.proxyPort))); err != nil {
								m.Program.Send(fmt.Errorf("Browser error: %v", err))
							} else {
								m.Program.Send(proxy.Response{
									StatusCode: 200,
									Headers:    map[string]string{"Content-Type": "text/plain"},
									Body:       []byte("Navegación completada. Revisa el historial del Proxy."),
								})
							}
						}()
					}
					return m, nil
				case ":diff ":
					parts := strings.Fields(prompt)
					if len(parts) == 3 {
						a, err1 := replay.Load(parts[1])
						b, err2 := replay.Load(parts[2])
						if err1 != nil || err2 != nil {
							m.proxyView.SetStatus("error loading diff files")
						} else {
							result := agent.CompareSessions(a, b, parts[1], parts[2])
							m.diffView.SetResult(result)
							m.activeView = "diff"
						}
					}
					return m, nil
				}
				m.startAISandbox(prompt)
				return m, nil
			}

			var cmd tea.Cmd
			m.commandInput, cmd = m.commandInput.Update(msg)
			return m, tea.Batch(cmd)
		}
		if Matches(k, DefaultKeyMap.Help) {
			content, ok := views.HelpContents[m.activeView]
			if !ok {
				content = views.HelpContents["proxy"]
			}
			m.helpView.Show(content.Title, content.Content)
			return m, nil
		}

		// --- VISTA PROXY ---
		if m.activeView == "proxy" {
			switch {
			case Matches(k, DefaultKeyMap.Intercept):
				if m.proxyEngine != nil {
					enabled := m.proxyEngine.ToggleIntercept()
					log.Printf("HTTPS interception: %v", enabled)
					m.proxyView.SetIntercept(enabled)
				}

			case Matches(k, DefaultKeyMap.Filter):
				m.proxyView.ToggleFilter()

			case Matches(k, DefaultKeyMap.Repeat):
				req := m.proxyView.GetSelectedRequest()
				if req != nil {
					m.repeaterView.SetRequest(req)
					m.activeView = "repeater"
				}

			case Matches(k, DefaultKeyMap.SendToIntruder):
				req := m.proxyView.GetSelectedRequest()
				if req != nil {
					m.intruderView.SetRequest(req)
					m.activeView = "intruder"
				}

			case Matches(k, DefaultKeyMap.Discovery):
				if m.discovery != nil {
					m.discoveryView.UpdateData(
						m.discovery.GetGraphQLSchemas(),
						m.discovery.GetRESTEndpoints(),
					)
				}
				m.activeView = "discovery"

			case Matches(k, DefaultKeyMap.SaveSession):
				data, err := json.MarshalIndent(m.history, "", "  ") // necesitas serializar historial
				if err != nil {
					m.proxyView.SetStatus("Error al guardar: " + err.Error())
					break
				}
				if err := m.sessionStore.Save(data, "session.ghost"); err != nil {
					m.proxyView.SetStatus("Error al guardar: " + err.Error())
				} else {
					m.proxyView.SetStatus("Sesión guardada")
				}

			case Matches(k, DefaultKeyMap.LoadSession):
				sess, err := replay.Load("session.ghost")
				if err != nil {
					m.proxyView.SetStatus("Error al cargar: " + err.Error())
				} else {
					for i := range sess.Requests {
						req := &sess.Requests[i]
						m.history.OnRequest(req)
					}
					for i := range sess.Responses {
						resp := &sess.Responses[i]
						m.history.OnResponse(resp)
					}
					m.proxyView.SetStatus(fmt.Sprintf("Sesión cargada (%d peticiones)", len(sess.Requests)))
				}

			case Matches(k, DefaultKeyMap.CommandMode):
				m.commandMode = true
				m.commandInput.Focus()

			case Matches(k, DefaultKeyMap.Quit):
				return m, tea.Quit

			case Matches(k, DefaultKeyMap.ShowVulnerability):
				if m.currentReport != nil && len(m.currentReport.Findings) > 0 {
					last := m.currentReport.Findings[len(m.currentReport.Findings)-1]
					m.ShowVulnerability(last)
				}
			case Matches(k, DefaultKeyMap.Why):
				if m.lastAIExplanation != "" {
					m.helpView.Show("Why did the AI do this?", m.lastAIExplanation)
				} else {
					m.helpView.Show("AI Explanation", "No AI action has been performed yet. Execute an AI attack to get an explanation")
				}
			}
			return m, nil
		}

		// --- VISTA REPEATER ---
		if m.activeView == "repeater" {
			if Matches(k, DefaultKeyMap.BackToProxy) {
				m.activeView = "proxy"
				return m, nil
			}
			// El resto de teclas (Send, AddHeader, etc.) se manejan dentro de RepeaterView
		}

		// --- VISTA INTRUDER ---
		if m.activeView == "intruder" {
			if Matches(k, DefaultKeyMap.BackToProxy) {
				m.activeView = "proxy"
				return m, nil
			}
			// StartFuzz y ClearResults se manejan dentro de IntruderView
		}

		// --- VISTA DISCOVERY ---
		if m.activeView == "discovery" {
			if Matches(k, DefaultKeyMap.BackToProxy) {
				m.activeView = "proxy"
				return m, nil
			}
			if Matches(k, DefaultKeyMap.TestInRepeater) {
				req := m.discoveryView.GetSelectedRequest()
				if req != nil {
					m.repeaterView.SetRequest(req)
					m.activeView = "repeater"
				}
				return m, nil
			}
		}

		//--- VISTA DIFF ---
		if m.activeView == "diff" {
			if k == "esc" {
				m.activeView = "proxy"
				return m, nil
			}
		}
		if m.showSettings {
			switch k {
			case "up":
				m.settingsView.Cursor = (m.settingsView.Cursor - 1 + len(m.settingsView.Options)) % len(m.settingsView.Options)
			case "down":
				m.settingsView.Cursor = (m.settingsView.Cursor + 1) % len(m.settingsView.Options)
			case "enter":
				m.settingsView.Editing = true
				m.settingsView.Input.Focus()
			case "esc":
				if m.settingsView.Editing {
					m.settingsView.Editing = false
					m.settingsView.Input.Blur()
				} else {
					m.showSettings = false
					m.config.Save()
				}
			}
			return m, nil
		}

	// --- Mensajes del proxy ---
	case *proxy.Request:
		m.requestCount++
		m.proxyView.Update(msg)

		if m.requestCount%5 == 0 && m.sandbox != nil {
			go m.requestAISuggestions(msg)
		}
		return m, nil

	case *agent.AttackPlan:
		m.attackPlan = msg
		m.stepIndex = 0
		m.aiResults.Reset()
		m.attackRunning = true
		return m, m.executeAttackPlan()
	case StepResult:
		m.lastAIExplanation = msg.Explanation
		m.aiResults.WriteString(msg.Explanation + "\n\n")
		if msg.Response != nil {
			m.repeaterView.SetResponse(msg.Response)
			m.activeView = "repeater"
		}
		return m, m.executeAttackPlan()
	case VulnerabilityFoundMsg:
		m.ShowVulnerability(msg.Finding)
		return m, nil
	case AISuggestionsMsg:
		m.proxyView.SetAISuggestions(msg.Suggestions)
		return m, nil
	case *views.OnboardingFinishedMsg:
		m.showOnboarding = false
		m.config.OnboardingDone = true
		m.config.Save()
		return m, tea.Batch(m.proxyView.Init(), m.repeaterView.Init())
	}

	// --- Actualizar la vista activa ---
	switch m.activeView {
	case "proxy":
		m.proxyView, cmd = m.proxyView.Update(msg)
		m.proxyView.SetTooltip("Proxy view – All intercepted HTTP requests appear here")
	case "repeater":
		m.repeaterView, cmd = m.repeaterView.Update(msg)
		m.repeaterView.SetTooltip("Repeater – Edit and resend HTTP requests")
	case "intruder":
		m.intruderView, cmd = m.intruderView.Update(msg)
		m.intruderView.SetTooltip("Intruder – Automated fuzzing with custom payloads")
	case "discovery":
		m.discoveryView, cmd = m.discoveryView.Update(msg)
		m.discoveryView.SetTooltip("Discovery – Automatically found GraphQL and REST endpoints")
	case "onboarding":
		m.onboardingView, cmd = m.onboardingView.Update(msg)
	case "diff":
		m.diffView, cmd = m.diffView.Update(msg)
	}
	if m.showSettings {
		sv, cmd := m.settingsView.Update(msg)
		m.settingsView = sv
		cmds = append(cmds, cmd)
	} else if cmd != nil {
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *AppModel) runAutoPentest(target string) {
	m.aiThinking = true
	progress := m.autoPentest.Start(target)
	go func() {
		for msg := range progress {
			m.Program.Send(proxy.Response{
				StatusCode: 200,
				Headers:    map[string]string{"Content-Type": "test/plain"},
				Body:       []byte(msg),
			})
		}
		m.aiThinking = false
	}()
}

func (m *AppModel) requestAISuggestions(req *proxy.Request) {
	prompt := fmt.Sprintf(`Eres un experto en seguridad de aplicaciones web. Dada la siguiente petición HTTP, sugiere exactamente 3 pruebas de seguridad específicas que deberían realizarse. Sé conciso y directo. Responde ÚNICAMENTE en formato JSON con la clave "suggestions", por ejemplo: {"suggestions": ["Probar SQLi en el parámetro id","Verificar el token JWT","Comprobar CORS misconfiguration"]}.

    Petición:
    %s %s
    %v`, req.Method, req.URL, req.Headers)

	resp, err := m.sandbox.GetSuggestions(prompt, req)
	if err != nil {
		log.Printf("AI suggestions error: %v", err)
		return
	}

	// Parsear respuesta (esperamos JSON)
	var result struct {
		Suggestions []string `json:"suggestions"`
	}
	if err := json.Unmarshal([]byte(resp), &result); err != nil {
		log.Printf("AI suggestions parse error: %v", err)
		return
	}

	m.Program.Send(AISuggestionsMsg{Suggestions: result.Suggestions})
}

func (m *AppModel) View() string {
	if m.showOnboarding {
		return m.onboardingView.View()
	} else if m.aiThinking {
		return m.proxyView.View() + "\n Pensando... (Esc para cancelar)"
	} else if m.activeView == "repeater" {
		return m.repeaterView.View()
	} else if m.activeView == "discovery" {
		return m.discoveryView.View()
	} else if m.activeView == "intruder" {
		return m.intruderView.View()
	} else if m.activeView == "diff" {
		return m.diffView.View()
	} else if m.helpView.IsVisible() {
		return m.helpView.View()
	} else if m.showSettings {
		return m.settingsView.View()
	} else if m.commandMode {
		return m.proxyView.View() + "\n" + m.commandInput.View()
	} else {
		return m.proxyView.View()
	}
}
