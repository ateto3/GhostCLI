package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ghostcli/ghostcli/internal/proxy"
)

type HeaderField struct {
	Key   textinput.Model
	Value textinput.Model
}

type RepeaterView struct {
	width        int
	height       int
	methodInput  textinput.Model
	urlInput     textinput.Model
	headers      []HeaderField
	bodyInput    textarea.Model
	response     textarea.Model
	active       int
	loading      bool
	scrollOffset int
	totalLines   int
	fieldLineMap []int
	tooltip      string
}

func NewRepeaterView() *RepeaterView {
	method := textinput.New()
	method.Placeholder = "GET"
	method.Width = 15
	url := textinput.New()
	url.Placeholder = "https://example.com"
	url.Width = 60
	body := textarea.New()
	body.Placeholder = "Request body..."
	body.ShowLineNumbers = true
	resp := textarea.New()
	resp.Placeholder = "Response will appear here..."
	resp.ShowLineNumbers = true
	resp.Blur()

	return &RepeaterView{
		methodInput: method,
		urlInput:    url,
		headers:     []HeaderField{},
		bodyInput:   body,
		response:    resp,
		active:      0,
	}
}

func (v *RepeaterView) SetTooltip(t string) {
	v.tooltip = t
}

func (v *RepeaterView) AddHeader() {
	key := textinput.New()
	key.Placeholder = "Header name"
	key.Width = 25
	value := textinput.New()
	value.Placeholder = "Header value"
	value.Width = 50
	v.headers = append(v.headers, HeaderField{Key: key, Value: value})
}

func (v *RepeaterView) RemoveHeader(index int) {
	if index >= 0 && index < len(v.headers) {
		v.headers = append(v.headers[:index], v.headers[index+1:]...)
	}
}

func (v *RepeaterView) SetRequest(req *proxy.Request) {
	v.methodInput.SetValue(req.Method)
	v.urlInput.SetValue(req.URL)
	v.headers = nil
	for k, val := range req.Headers {
		key := textinput.New()
		key.SetValue(k)
		key.Width = 25
		value := textinput.New()
		value.SetValue(val)
		value.Width = 50
		v.headers = append(v.headers, HeaderField{Key: key, Value: value})
	}
	v.bodyInput.SetValue(string(req.Body))
	v.active = 0
	v.updateFocus()
}

func (v *RepeaterView) SetResponse(res *proxy.Response) {
	v.loading = false
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("HTTP/1.1 %d\r\n", res.StatusCode))
	for k, val := range res.Headers {
		sb.WriteString(fmt.Sprintf("%s: %s\r\n", k, val))
	}
	sb.WriteString("\r\n")
	sb.WriteString(string(res.Body))
	v.response.SetValue(sb.String())
}

func (v *RepeaterView) SetSize(w, h int) {
	v.width = w
	v.height = h
	v.urlInput.Width = w - 14
	v.bodyInput.SetWidth(w/2 - 4)
	v.bodyInput.SetHeight(4)
	v.response.SetWidth(w/2 - 4)
	v.response.SetHeight(6)
}

func (v *RepeaterView) Init() tea.Cmd {
	return tea.Batch(textarea.Blink, textinput.Blink)
}

func (v *RepeaterView) Update(msg tea.Msg) (*RepeaterView, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			if v.scrollOffset > 0 {
				v.scrollOffset--
			}
			return v, nil
		case tea.MouseButtonWheelDown:
			if v.scrollOffset < v.totalLines-v.height {
				v.scrollOffset++
			}
			return v, nil
		case tea.MouseButtonLeft:
			if msg.Action == tea.MouseActionPress {
				realLine := msg.Y + v.scrollOffset
				if realLine >= 0 && realLine < len(v.fieldLineMap) {
					fieldIdx := v.fieldLineMap[realLine]
					if fieldIdx >= 0 {
						v.active = fieldIdx
						v.updateFocus()
					}
				}
			}
			return v, nil
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if v.scrollOffset > 0 {
				v.scrollOffset--
			}
			return v, nil
		case "down", "j":
			if v.scrollOffset < v.totalLines-v.height {
				v.scrollOffset++
			}
			return v, nil
		case "tab":
			v.active = (v.active + 1) % v.totalFields()
			v.updateFocus()
			return v, nil
		case "ctrl+s":
			if !v.loading {
				v.loading = true
				req := v.parseRequest()
				return v, func() tea.Msg {
					resp, err := proxy.SendRequest(req)
					if err != nil {
						return err
					}
					return resp
				}
			}
		case "ctrl+a":
			v.AddHeader()
			return v, nil
		case "ctrl+d":
			if v.active >= 2 && v.active < 2+len(v.headers)*2 {
				headerIdx := (v.active - 2) / 2
				v.RemoveHeader(headerIdx)
				if v.active >= v.totalFields() {
					v.active = v.totalFields() - 1
				}
				v.updateFocus()
			}
			return v, nil
		}
	case *proxy.Response:
		v.loading = false
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("HTTP/1.1 %d\r\n", msg.StatusCode))
		for k, val := range msg.Headers {
			sb.WriteString(fmt.Sprintf("%s: %s\r\n", k, val))
		}
		sb.WriteString("\r\n")
		sb.WriteString(string(msg.Body))
		v.response.SetValue(sb.String())
		return v, nil
	case error:
		v.loading = false
		v.response.SetValue(fmt.Sprintf("Error: %v", msg))
		return v, nil
	}

	if v.active == 0 {
		v.methodInput, cmd = v.methodInput.Update(msg)
		cmds = append(cmds, cmd)
	} else if v.active == 1 {
		v.urlInput, cmd = v.urlInput.Update(msg)
		cmds = append(cmds, cmd)
	} else if v.active < 2+len(v.headers)*2 {
		headerIdx := (v.active - 2) / 2
		isKey := (v.active-2)%2 == 0
		if headerIdx < len(v.headers) {
			if isKey {
				v.headers[headerIdx].Key, cmd = v.headers[headerIdx].Key.Update(msg)
				cmds = append(cmds, cmd)
			} else {
				v.headers[headerIdx].Value, cmd = v.headers[headerIdx].Value.Update(msg)
				cmds = append(cmds, cmd)
			}
		}
	} else if v.active == 2+len(v.headers)*2 {
		v.bodyInput, cmd = v.bodyInput.Update(msg)
		cmds = append(cmds, cmd)
	}

	v.response, cmd = v.response.Update(msg)
	cmds = append(cmds, cmd)

	return v, tea.Batch(cmds...)
}

func (v *RepeaterView) parseRequest() *proxy.Request {
	req := &proxy.Request{
		Method:  v.methodInput.Value(),
		URL:     v.urlInput.Value(),
		Headers: make(map[string]string),
		Body:    []byte(v.bodyInput.Value()),
	}
	for _, h := range v.headers {
		if h.Key.Value() != "" {
			req.Headers[h.Key.Value()] = h.Value.Value()
		}
	}
	return req
}

func (v *RepeaterView) updateFocus() {
	v.methodInput.Blur()
	v.urlInput.Blur()
	for i := range v.headers {
		v.headers[i].Key.Blur()
		v.headers[i].Value.Blur()
	}
	v.bodyInput.Blur()

	switch {
	case v.active == 0:
		v.methodInput.Focus()
	case v.active == 1:
		v.urlInput.Focus()
	case v.active >= 2 && v.active < 2+len(v.headers)*2:
		headerIdx := (v.active - 2) / 2
		isKey := (v.active-2)%2 == 0
		if headerIdx < len(v.headers) {
			if isKey {
				v.headers[headerIdx].Key.Focus()
			} else {
				v.headers[headerIdx].Value.Focus()
			}
		}
	case v.active == 2+len(v.headers)*2:
		v.bodyInput.Focus()
	default:
	}
}

func (v *RepeaterView) totalFields() int {
	return 2 + len(v.headers)*2 + 2 // method, url, headers*2, body, send
}

func (v *RepeaterView) View() string {
	focusedStyle := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("205"))
	normalStyle := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("240"))
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	indentStyle := lipgloss.NewStyle().PaddingLeft(4)

	// ----- Panel izquierdo (Request) -----
	var leftLines []string
	var leftFieldMap []int

	// Título
	title := titleStyle.Render("🔁 Repeater")
	leftLines = append(leftLines, title, "", "")
	leftFieldMap = append(leftFieldMap, -1, -1, -1)

	// Method
	methodText := "Method: " + v.methodInput.View()
	if v.active == 0 {
		methodText = focusedStyle.Render(methodText)
	} else {
		methodText = normalStyle.Render(methodText)
	}
	leftLines = append(leftLines, methodText)
	leftFieldMap = append(leftFieldMap, 0)

	// URL
	urlText := "URL: " + v.urlInput.View()
	if v.active == 1 {
		urlText = focusedStyle.Render(urlText)
	} else {
		urlText = normalStyle.Render(urlText)
	}
	leftLines = append(leftLines, urlText, "", "")
	leftFieldMap = append(leftFieldMap, 1, -1, -1)

	// Headers label
	headerLabel := titleStyle.Render("Headers") + " (Ctrl+A add, Ctrl+D remove)"
	leftLines = append(leftLines, headerLabel)
	leftFieldMap = append(leftFieldMap, -1)

	// Headers
	for i, h := range v.headers {
		keyIdx := 2 + i*2
		valIdx := keyIdx + 1

		keyStyle := normalStyle
		if v.active == keyIdx {
			keyStyle = focusedStyle
		}
		valStyle := normalStyle
		if v.active == valIdx {
			valStyle = focusedStyle
		}

		// Clave
		keyLine := keyStyle.Render(h.Key.View())
		leftLines = append(leftLines, keyLine)
		leftFieldMap = append(leftFieldMap, keyIdx)

		// Valor indentado
		valLine := indentStyle.Render(valStyle.Render(h.Value.View()))
		leftLines = append(leftLines, valLine)
		leftFieldMap = append(leftFieldMap, valIdx)
	}

	// Espacio antes de Body
	leftLines = append(leftLines, "")
	leftFieldMap = append(leftFieldMap, -1)

	// Body label
	bodyLabel := titleStyle.Render("Body")
	leftLines = append(leftLines, bodyLabel)
	leftFieldMap = append(leftFieldMap, -1)

	// Body content
	bodyStyle := normalStyle
	if v.active == 2+len(v.headers)*2 {
		bodyStyle = focusedStyle
	}
	bodyText := bodyStyle.Render(v.bodyInput.View())
	leftLines = append(leftLines, bodyText)
	leftFieldMap = append(leftFieldMap, 2+len(v.headers)*2)

	// Botón enviar
	sendStyle := normalStyle
	if v.active == 2+len(v.headers)*2+1 {
		sendStyle = focusedStyle
	}
	var sendLine string
	if v.loading {
		sendLine = sendStyle.Render("⏳ Sending...")
	} else {
		sendLine = sendStyle.Render("[ Send (Ctrl+S) ]")
	}
	leftLines = append(leftLines, sendLine)
	leftFieldMap = append(leftFieldMap, 2+len(v.headers)*2+1)

	// Tooltip (si existe) se pone al final del panel izquierdo
	if v.tooltip != "" {
		tooltipStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true)
		leftLines = append(leftLines, tooltipStyle.Render("💡 "+v.tooltip))
		leftFieldMap = append(leftFieldMap, -1)
	}

	// ----- Panel derecho (Response) -----
	respRaw := v.response.Value()
	respHighlighted := highlightResponse(respRaw)
	respText := lipgloss.NewStyle().Render(respHighlighted)
	var rightLines []string
	respLabel := titleStyle.Render("📥 Response")
	rightLines = append(rightLines, respLabel)
	rightLines = append(rightLines, respText)

	// ----- Construir los dos bloques -----
	halfWidth := v.width/2 - 2
	if halfWidth < 20 {
		halfWidth = 20
	}
	leftHeight := v.height - 3 // dejar espacio para el footer
	if leftHeight < 5 {
		leftHeight = 5
	}
	rightHeight := leftHeight

	leftContent := lipgloss.NewStyle().
		Width(halfWidth).
		Height(leftHeight).
		Render(strings.Join(leftLines, "\n"))

	rightContent := lipgloss.NewStyle().
		Width(halfWidth).
		Height(rightHeight).
		Render(strings.Join(rightLines, "\n"))

	content := lipgloss.JoinHorizontal(lipgloss.Top, leftContent, rightContent)

	// ----- Footer -----
	footerStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("63")).
		Foreground(lipgloss.Color("255")).
		Bold(true).
		Width(v.width).
		Align(lipgloss.Center)
	footerText := footerStyle.Render("[Esc] Back | [Tab] Next | [Ctrl+S] Send | [Ctrl+A] Add header | [Ctrl+D] Remove header")

	// Construir la vista completa (paneles + footer)
	fullView := lipgloss.JoinVertical(lipgloss.Left, content, footerText)

	// Guardar el mapa de campos para el clic del ratón (solo las líneas del panel izquierdo tienen campos editables)
	v.totalLines = len(leftLines)
	v.fieldLineMap = leftFieldMap
	// Ajustar scroll vertical? No es necesario porque la altura está fijada.

	return fullView
}

func highlightResponse(raw string) string {
	lines := strings.Split(raw, "\r\n")
	var out []string
	for _, line := range lines {
		if strings.HasPrefix(line, "HTTP/") {
			out = append(out, lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true).Render(line))
		} else if strings.Contains(line, ": ") {
			parts := strings.SplitN(line, ": ", 2)
			out = append(out, lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Render(parts[0])+": "+parts[1])
		} else {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\r\n")
}
