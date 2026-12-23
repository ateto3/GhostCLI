package rag

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// RAGEngine implementa Retrieval-Augmented Generation para pentesting
type RAGEngine struct {
	cveClient     *CVEClient
	embeddings    map[string][]float64 // Cache de embeddings
	embeddingsMux sync.RWMutex
	cacheDir      string
	enabled       bool
}

// Document representa un documento en el índice RAG
type Document struct {
	ID        string         `json:"id"`
	Content   string         `json:"content"`
	Source    string         `json:"source"`
	Embedding []float64      `json:"embedding"`
	Timestamp time.Time      `json:"timestamp"`
	Metadata  map[string]any `json:"metadata"`
}

// SearchResult representa un resultado de búsqueda
type SearchResult struct {
	Document  Document `json:"document"`
	Score     float64  `json:"score"`
	Relevance string   `json:"relevance"`
}

// NewRAGEngine crea un nuevo motor RAG
func NewRAGEngine(cveAPIKey string) *RAGEngine {
	home, _ := os.UserHomeDir()
	cacheDir := filepath.Join(home, ".ghostcli", "rag_cache")
	os.MkdirAll(cacheDir, 0700)

	return &RAGEngine{
		cveClient:  NewCVEClient(cveAPIKey),
		embeddings: make(map[string][]float64),
		cacheDir:   cacheDir,
		enabled:    true, // Gratis en Community Edition
	}
}

// SetEnabled activa/desactiva el motor RAG
func (r *RAGEngine) SetEnabled(enabled bool) {
	r.enabled = enabled
}

// IsEnabled devuelve si el motor RAG está activo
func (r *RAGEngine) IsEnabled() bool {
	return r.enabled
}

// SearchCVEs busca CVEs relevantes para un contexto de pentesting
func (r *RAGEngine) SearchCVEs(context string, limit int) ([]SearchResult, error) {
	if !r.enabled {
		return nil, fmt.Errorf("RAG está deshabilitado")
	}

	// Extraer keywords del contexto
	keywords := r.extractKeywords(context)
	if len(keywords) == 0 {
		return nil, fmt.Errorf("no se pudieron extraer keywords del contexto")
	}

	// Buscar CVEs por keywords
	var allCVEs []CVE
	for _, keyword := range keywords {
		cves, err := r.cveClient.SearchCVE(keyword, 10)
		if err != nil {
			continue
		}
		allCVEs = append(allCVEs, cves...)
	}

	// Convertir CVEs a documentos
	var docs []Document
	for _, cve := range allCVEs {
		doc := Document{
			ID:      cve.ID,
			Content: fmt.Sprintf("%s - %s (Score: %.1f, Severity: %s)", cve.ID, cve.Description, cve.Score, cve.Severity),
			Source:  "NVD",
			Metadata: map[string]any{
				"severity":   cve.Severity,
				"score":      cve.Score,
				"references": cve.References,
			},
			Timestamp: time.Now(),
		}
		docs = append(docs, doc)
	}

	// Calcular embeddings y buscar por similitud
	return r.semanticSearch(context, docs, limit)
}

// SearchByTechnology busca CVEs para una tecnología específica
func (r *RAGEngine) SearchByTechnology(tech string, limit int) ([]SearchResult, error) {
	if !r.enabled {
		return nil, fmt.Errorf("RAG está deshabilitado")
	}

	// Buscar CVEs por CPE (Common Platform Enumeration)
	cpe := r.buildCPE(tech)
	cves, err := r.cveClient.SearchByCPE(cpe, limit)
	if err != nil {
		return nil, fmt.Errorf("error buscando CVEs por CPE: %w", err)
	}

	// Convertir a documentos
	var docs []Document
	for _, cve := range cves {
		doc := Document{
			ID:      cve.ID,
			Content: fmt.Sprintf("%s - %s (Score: %.1f, Severity: %s)", cve.ID, cve.Description, cve.Score, cve.Severity),
			Source:  "NVD",
			Metadata: map[string]any{
				"severity":   cve.Severity,
				"score":      cve.Score,
				"technology": tech,
			},
			Timestamp: time.Now(),
		}
		docs = append(docs, doc)
	}

	// Retornar sin búsqueda semántica (ya filtrado por tecnología)
	var results []SearchResult
	for _, doc := range docs {
		results = append(results, SearchResult{
			Document:  doc,
			Score:     1.0,
			Relevance: "exact",
		})
	}

	return results, nil
}

// GetHighRiskCVEs obtiene CVEs de alto riesgo recientes
func (r *RAGEngine) GetHighRiskCVEs(limit int) ([]SearchResult, error) {
	if !r.enabled {
		return nil, fmt.Errorf("RAG está deshabilitado")
	}

	cves, err := r.cveClient.GetHighSeverityCVEs(limit)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo CVEs de alta severidad: %w", err)
	}

	var results []SearchResult
	for _, cve := range cves {
		doc := Document{
			ID:      cve.ID,
			Content: fmt.Sprintf("%s - %s (Score: %.1f, Severity: %s)", cve.ID, cve.Description, cve.Score, cve.Severity),
			Source:  "NVD",
			Metadata: map[string]any{
				"severity": cve.Severity,
				"score":    cve.Score,
			},
			Timestamp: time.Now(),
		}
		results = append(results, SearchResult{
			Document:  doc,
			Score:     cve.Score / 10.0, // Normalizar a 0-1
			Relevance: "high_severity",
		})
	}

	return results, nil
}

// semanticSearch realiza búsqueda semántica usando similitud de coseno
func (r *RAGEngine) semanticSearch(query string, docs []Document, limit int) ([]SearchResult, error) {
	// Obtener o generar embedding para la query
	queryEmbedding, err := r.getEmbedding(query)
	if err != nil {
		// Fallback: búsqueda por keywords
		return r.keywordSearch(query, docs, limit)
	}

	// Calcular similitud para cada documento
	var results []SearchResult
	for _, doc := range docs {
		docEmbedding, err := r.getEmbedding(doc.Content)
		if err != nil {
			continue
		}

		similarity := cosineSimilarity(queryEmbedding, docEmbedding)

		relevance := "low"
		if similarity > 0.8 {
			relevance = "high"
		} else if similarity > 0.5 {
			relevance = "medium"
		}

		results = append(results, SearchResult{
			Document:  doc,
			Score:     similarity,
			Relevance: relevance,
		})
	}

	// Ordenar por score y limitar
	r.sortResults(results)
	if len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// keywordSearch realiza búsqueda por keywords (fallback)
func (r *RAGEngine) keywordSearch(query string, docs []Document, limit int) ([]SearchResult, error) {
	queryLower := strings.ToLower(query)
	keywords := strings.Fields(queryLower)

	var results []SearchResult
	for _, doc := range docs {
		docLower := strings.ToLower(doc.Content)
		score := 0.0
		matches := 0

		for _, keyword := range keywords {
			if strings.Contains(docLower, keyword) {
				matches++
				score += 0.2
			}
		}

		if matches > 0 {
			results = append(results, SearchResult{
				Document:  doc,
				Score:     math.Min(score, 1.0),
				Relevance: "keyword_match",
			})
		}
	}

	r.sortResults(results)
	if len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// getEmbedding obtiene o genera un embedding para un texto
func (r *RAGEngine) getEmbedding(text string) ([]float64, error) {
	r.embeddingsMux.RLock()
	if emb, exists := r.embeddings[text]; exists {
		r.embeddingsMux.RUnlock()
		return emb, nil
	}
	r.embeddingsMux.RUnlock()

	// Generar embedding simple (TF-IDF like)
	emb := r.generateSimpleEmbedding(text)

	r.embeddingsMux.Lock()
	r.embeddings[text] = emb
	r.embeddingsMux.Unlock()

	return emb, nil
}

// generateSimpleEmbedding genera un embedding simple basado en TF-IDF
func (r *RAGEngine) generateSimpleEmbedding(text string) []float64 {
	// Normalización simple: tokenización y hashing
	words := strings.Fields(strings.ToLower(text))
	embedding := make([]float64, 128) // Vector de 128 dimensiones

	for i, word := range words {
		if i >= 128 {
			break
		}
		// Hash simple del word
		hash := 0
		for _, c := range word {
			hash = (hash*31 + int(c)) % 128
		}
		embedding[hash] += 1.0
	}

	// Normalizar vector
	norm := 0.0
	for _, v := range embedding {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range embedding {
			embedding[i] /= norm
		}
	}

	return embedding
}

// cosineSimilarity calcula la similitud de coseno entre dos vectores
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}

	dotProduct := 0.0
	normA := 0.0
	normB := 0.0

	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// sortResults ordena los resultados por score descendente
func (r *RAGEngine) sortResults(results []SearchResult) {
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].Score > results[i].Score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
}

// extractKeywords extrae keywords relevantes del contexto
func (r *RAGEngine) extractKeywords(context string) []string {
	// Keywords comunes en pentesting
	pentestingKeywords := []string{
		"sql", "xss", "csrf", "rce", "lfi", "rfi", "ssrf",
		"injection", "authentication", "authorization", "session",
		"deserialization", "buffer", "overflow", "memory",
		"jwt", "oauth", "saml", "ldap", "xml", "json",
		"api", "rest", "graphql", "websocket", "http",
		"nginx", "apache", "iis", "tomcat", "jetty",
		"php", "java", "python", "ruby", "go", "node",
		"mysql", "postgresql", "mongodb", "redis", "sqlite",
		"docker", "kubernetes", "aws", "azure", "gcp",
	}

	contextLower := strings.ToLower(context)
	var keywords []string

	for _, keyword := range pentestingKeywords {
		if strings.Contains(contextLower, keyword) {
			keywords = append(keywords, keyword)
		}
	}

	return keywords
}

// buildCPE construye un CPE a partir de un nombre de tecnología
func (r *RAGEngine) buildCPE(tech string) string {
	techLower := strings.ToLower(tech)

	// Mapeo simple de tecnologías a CPEs
	cpeMap := map[string]string{
		"nginx":    "cpe:2.3:a:nginx:nginx:*:*:*:*:*:*:*:*",
		"apache":   "cpe:2.3:a:apache:http_server:*:*:*:*:*:*:*:*",
		"php":      "cpe:2.3:a:php:php:*:*:*:*:*:*:*:*",
		"mysql":    "cpe:2.3:a:mysql:mysql:*:*:*:*:*:*:*:*",
		"postgres": "cpe:2.3:a:postgresql:postgresql:*:*:*:*:*:*:*:*",
		"redis":    "cpe:2.3:a:redis:redis:*:*:*:*:*:*:*:*",
		"docker":   "cpe:2.3:a:docker:docker:*:*:*:*:*:*:*:*",
	}

	if cpe, exists := cpeMap[techLower]; exists {
		return cpe
	}

	// Fallback: intentar construir CPE genérico
	return fmt.Sprintf("cpe:2.3:a:*:%s:*:*:*:*:*:*:*:*", techLower)
}

// SaveCache guarda el cache de embeddings en disco
func (r *RAGEngine) SaveCache() error {
	r.embeddingsMux.RLock()
	defer r.embeddingsMux.RUnlock()

	data, err := json.Marshal(r.embeddings)
	if err != nil {
		return err
	}

	cachePath := filepath.Join(r.cacheDir, "embeddings.json")
	return os.WriteFile(cachePath, data, 0600)
}

// LoadCache carga el cache de embeddings desde disco
func (r *RAGEngine) LoadCache() error {
	cachePath := filepath.Join(r.cacheDir, "embeddings.json")
	data, err := os.ReadFile(cachePath)
	if err != nil {
		return nil // No es crítico si no existe
	}

	r.embeddingsMux.Lock()
	defer r.embeddingsMux.Unlock()

	return json.Unmarshal(data, &r.embeddings)
}
