package report

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/phpdave11/gofpdf"
)

// Finding representa una vulnerabilidad encontrada.
type Finding struct {
	Title       string `json:"title"`
	Severity    string `json:"severity"` // Critical, High, Medium, Low, Info
	Endpoint    string `json:"endpoint"`
	Description string `json:"description"`
	Remediation string `json:"remediation"`
	Evidence    string `json:"evidence"`
}

// Report agrupa los hallazgos de una auditoría.
type Report struct {
	Title    string    `json:"title"`
	Date     time.Time `json:"date"`
	Findings []Finding `json:"findings"`
}

// NewReport crea un informe vacío.
func NewReport(title string) *Report {
	return &Report{
		Title: title,
		Date:  time.Now(),
	}
}

// AddFinding añade un hallazgo al informe.
func (r *Report) AddFinding(f Finding) {
	r.Findings = append(r.Findings, f)
}

// SaveJSON guarda el informe en formato JSON.
func (r *Report) SaveJSON(filename string) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// SaveMarkdown guarda el informe en formato Markdown.
func (r *Report) SaveMarkdown(filename string) error {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s\n\n", r.Title))
	sb.WriteString(fmt.Sprintf("**Fecha:** %s\n\n", r.Date.Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("**Total de hallazgos:** %d\n\n", len(r.Findings)))

	for i, f := range r.Findings {
		sb.WriteString(fmt.Sprintf("## %d. %s\n\n", i+1, f.Title))
		sb.WriteString(fmt.Sprintf("**Severidad:** %s\n\n", f.Severity))
		sb.WriteString(fmt.Sprintf("**Endpoint:** %s\n\n", f.Endpoint))
		sb.WriteString(fmt.Sprintf("**Descripción:** %s\n\n", f.Description))
		sb.WriteString(fmt.Sprintf("**Remediación:** %s\n\n", f.Remediation))
		sb.WriteString(fmt.Sprintf("**Evidencia:**\n```\n%s\n```\n\n", f.Evidence))
	}

	return os.WriteFile(filename, []byte(sb.String()), 0644)
}

// SavePDF guarda el informe en formato PDF.
func (r *Report) SavePDF(filename string) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle(r.Title, false)
	pdf.AddPage()

	// Título
	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(0, 10, r.Title, "", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 10, fmt.Sprintf("Fecha: %s", r.Date.Format("2006-01-02")), "", 1, "C", false, 0, "")
	pdf.Ln(5)

	// Hallazgos
	for i, f := range r.Findings {
		pdf.SetFont("Helvetica", "B", 12)
		pdf.Cell(0, 7, fmt.Sprintf("%d. %s", i+1, f.Title))
		pdf.Ln(7)
		pdf.SetFont("Helvetica", "", 10)
		pdf.Cell(0, 5, fmt.Sprintf("Severidad: %s", f.Severity))
		pdf.Ln(5)
		pdf.Cell(0, 5, fmt.Sprintf("Endpoint: %s", f.Endpoint))
		pdf.Ln(5)
		pdf.Cell(0, 5, fmt.Sprintf("Descripción: %s", f.Description))
		pdf.Ln(5)
		pdf.Cell(0, 5, fmt.Sprintf("Remediación: %s", f.Remediation))
		pdf.Ln(5)
		pdf.Cell(0, 5, "Evidencia:")
		pdf.Ln(5)
		pdf.SetFont("Courier", "", 8)
		pdf.MultiCell(0, 4, f.Evidence, "", "L", false)
		pdf.Ln(3)
	}

	return pdf.OutputFileAndClose(filename)
}

// SuggestPatch genera un parche sugerido a partir de una vulnerabilidad y una respuesta del AI Sandbox.
func SuggestPatch(finding Finding, aiResponse string) string {
	if finding.Remediation != "" {
		return finding.Remediation
	}
	if strings.Contains(aiResponse, "parche") || strings.Contains(aiResponse, "patch") {
		return aiResponse
	}
	return "No se pudo generar un parche automático. Se recomienda revisión manual."
}
