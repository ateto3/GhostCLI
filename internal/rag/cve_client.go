package rag

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// CVEClient conecta con la National Vulnerability Database (NVD) API
type CVEClient struct {
	apiKey    string
	baseURL   string
	timeout   time.Duration
	userAgent string
}

// CVE representa una vulnerabilidad CVE
type CVE struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"`
	Score       float64   `json:"score"`
	Published   time.Time `json:"published"`
	Modified    time.Time `json:"modified"`
	References  []string  `json:"references"`
	Affected    []string  `json:"affected"`
}

// NVDCVEResponse representa la respuesta de la API de NVD
type NVDCVEResponse struct {
	TotalResults    int `json:"totalResults"`
	StartIndex      int `json:"startIndex"`
	ResultsPerPage  int `json:"resultsPerPage"`
	Vulnerabilities []struct {
		CVE struct {
			ID      string `json:"id"`
			Metrics struct {
				CvssMetricV31 []struct {
					CvssData struct {
						BaseScore    float64 `json:"baseScore"`
						BaseSeverity string  `json:"baseSeverity"`
					} `json:"cvssData"`
				} `json:"cvssMetricV31"`
			} `json:"metrics"`
			Descriptions []struct {
				Lang  string `json:"lang"`
				Value string `json:"value"`
			} `json:"descriptions"`
			References []struct {
				URL string `json:"url"`
			} `json:"references"`
		} `json:"cve"`
	} `json:"vulnerabilities"`
}

// NewCVEClient crea un nuevo cliente para la API de NVD
func NewCVEClient(apiKey string) *CVEClient {
	return &CVEClient{
		apiKey:    apiKey,
		baseURL:   "https://services.nvd.nist.gov/rest/json/cves/2.0",
		timeout:   30 * time.Second,
		userAgent: "GhostCLI/2.0",
	}
}

// SetTimeout configura el timeout para las peticiciones
func (c *CVEClient) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
}

// SearchCVE busca CVEs por keyword
func (c *CVEClient) SearchCVE(keyword string, limit int) ([]CVE, error) {
	url := fmt.Sprintf("%s?keywordSearch=%s&resultsPerPage=%d", c.baseURL, keyword, limit)
	return c.queryNVD(url)
}

// SearchByCPE busca CVEs por Common Platform Enumeration (software específico)
func (c *CVEClient) SearchByCPE(cpe string, limit int) ([]CVE, error) {
	url := fmt.Sprintf("%s?cpeName=%s&resultsPerPage=%d", c.baseURL, cpe, limit)
	return c.queryNVD(url)
}

// SearchByCVEID busca un CVE específico por ID
func (c *CVEClient) SearchByCVEID(cveID string) (*CVE, error) {
	url := fmt.Sprintf("%s?cveId=%s", c.baseURL, cveID)
	cves, err := c.queryNVD(url)
	if err != nil {
		return nil, err
	}
	if len(cves) == 0 {
		return nil, fmt.Errorf("CVE no encontrado: %s", cveID)
	}
	return &cves[0], nil
}

// queryNVD realiza una consulta a la API de NVD
func (c *CVEClient) queryNVD(url string) ([]CVE, error) {
	client := &http.Client{Timeout: c.timeout}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creando petición: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)
	if c.apiKey != "" {
		req.Header.Set("apiKey", c.apiKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error llamando a NVD API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("NVD API devolvió %d: %s", resp.StatusCode, string(body))
	}

	var nvdResp NVDCVEResponse
	if err := json.NewDecoder(resp.Body).Decode(&nvdResp); err != nil {
		return nil, fmt.Errorf("error decodificando respuesta: %w", err)
	}

	return c.parseNVDCVEs(nvdResp)
}

// parseNVDCVEs convierte la respuesta de NVD a formato CVE interno
func (c *CVEClient) parseNVDCVEs(nvdResp NVDCVEResponse) ([]CVE, error) {
	var cves []CVE

	for _, vuln := range nvdResp.Vulnerabilities {
		cveData := vuln.CVE

		// Obtener descripción en inglés
		var description string
		for _, desc := range cveData.Descriptions {
			if desc.Lang == "en" {
				description = desc.Value
				break
			}
		}

		// Obtener score y severidad
		var score float64
		var severity string
		if len(cveData.Metrics.CvssMetricV31) > 0 {
			score = cveData.Metrics.CvssMetricV31[0].CvssData.BaseScore
			severity = cveData.Metrics.CvssMetricV31[0].CvssData.BaseSeverity
		}

		// Obtener referencias
		var references []string
		for _, ref := range cveData.References {
			references = append(references, ref.URL)
		}

		cves = append(cves, CVE{
			ID:          cveData.ID,
			Description: description,
			Severity:    severity,
			Score:       score,
			References:  references,
		})
	}

	return cves, nil
}

// GetRecentCVEs obtiene los CVEs más recientes
func (c *CVEClient) GetRecentCVEs(limit int) ([]CVE, error) {
	url := fmt.Sprintf("%s?resultsPerPage=%d&sortBy=publishedDate", c.baseURL, limit)
	return c.queryNVD(url)
}

// GetHighSeverityCVEs obtiene CVEs de alta severidad
func (c *CVEClient) GetHighSeverityCVEs(limit int) ([]CVE, error) {
	cves, err := c.GetRecentCVEs(limit * 3) // Obtener más para filtrar
	if err != nil {
		return nil, err
	}

	var highSev []CVE
	for _, cve := range cves {
		if cve.Severity == "HIGH" || cve.Severity == "CRITICAL" {
			highSev = append(highSev, cve)
			if len(highSev) >= limit {
				break
			}
		}
	}

	return highSev, nil
}
