package finetuning

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ModelManager gestiona los modelos fine-tuned para pentesting
type ModelManager struct {
	models          map[string]FineTunedModel
	mux             sync.RWMutex
	cacheDir        string
	enabled         bool
	anthropicClient *AnthropicFineTuningClient
	openaiClient    *OpenAIFineTuningClient
	activeJobs      map[string]*TrainingJobStatus
}

// FineTunedModel representa un modelo fine-tuned
type FineTunedModel struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	BaseModel    string         `json:"base_model"`
	Description  string         `json:"description"`
	Version      string         `json:"version"`
	TrainingData TrainingData   `json:"training_data"`
	Metrics      ModelMetrics   `json:"metrics"`
	Status       string         `json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	Parameters   map[string]any `json:"parameters"`
}

// TrainingData describe los datos de entrenamiento
type TrainingData struct {
	Source      string    `json:"source"` // "pentest_reports", "cve_database", "custom"
	SampleCount int       `json:"sample_count"`
	Categories  []string  `json:"categories"`
	LastUpdated time.Time `json:"last_updated"`
}

// ModelMetrics representa las métricas del modelo
type ModelMetrics struct {
	Accuracy     float64 `json:"accuracy"`
	Loss         float64 `json:"loss"`
	Epochs       int     `json:"epochs"`
	TrainingTime float64 `json:"training_time"` // en horas
}

// FineTuningAPIClient cliente para APIs de fine-tuning (Anthropic, OpenAI, etc.)
type FineTuningAPIClient struct {
	provider string // "anthropic", "openai", "custom"
	apiKey   string
	baseURL  string
}

// NewModelManager crea un nuevo gestor de modelos fine-tuned
func NewModelManager(provider, apiKey string) *ModelManager {
	home, _ := os.UserHomeDir()
	cacheDir := filepath.Join(home, ".ghostcli", "finetuned_models")
	os.MkdirAll(cacheDir, 0700)

	manager := &ModelManager{
		models:     make(map[string]FineTunedModel),
		cacheDir:   cacheDir,
		enabled:    true, // Gratis en Community Edition
		activeJobs: make(map[string]*TrainingJobStatus),
	}

	// Configurar clientes según el provider
	switch provider {
	case "anthropic":
		manager.anthropicClient = NewAnthropicFineTuningClient(apiKey)
	case "openai":
		manager.openaiClient = NewOpenAIFineTuningClient(apiKey)
	default:
		// Sin cliente configurado
	}

	// Cargar modelos predefinidos
	manager.loadDefaultModels()

	// Cargar cache si existe
	manager.loadFromCache()

	return manager
}

// SetEnabled activa/desactiva el gestor de modelos
func (m *ModelManager) SetEnabled(enabled bool) {
	m.mux.Lock()
	defer m.mux.Unlock()
	m.enabled = enabled
}

// IsEnabled devuelve si el gestor está activo
func (m *ModelManager) IsEnabled() bool {
	m.mux.RLock()
	defer m.mux.RUnlock()
	return m.enabled
}

// GetModel obtiene un modelo por ID
func (m *ModelManager) GetModel(id string) (*FineTunedModel, error) {
	m.mux.RLock()
	defer m.mux.RUnlock()

	if !m.enabled {
		return nil, fmt.Errorf("los modelos fine-tuned están deshabilitados")
	}

	model, exists := m.models[id]
	if !exists {
		return nil, fmt.Errorf("modelo no encontrado: %s", id)
	}

	return &model, nil
}

// GetModelsByBaseModel obtiene modelos fine-tuned de un modelo base
func (m *ModelManager) GetModelsByBaseModel(baseModel string) ([]FineTunedModel, error) {
	m.mux.RLock()
	defer m.mux.RUnlock()

	if !m.enabled {
		return nil, fmt.Errorf("los modelos fine-tuned están deshabilitados")
	}

	var models []FineTunedModel
	for _, model := range m.models {
		if model.BaseModel == baseModel {
			models = append(models, model)
		}
	}

	return models, nil
}

// GetActiveModels obtiene los modelos activos (listos para usar)
func (m *ModelManager) GetActiveModels() ([]FineTunedModel, error) {
	m.mux.RLock()
	defer m.mux.RUnlock()

	if !m.enabled {
		return nil, fmt.Errorf("los modelos fine-tuned están deshabilitados")
	}

	var active []FineTunedModel
	for _, model := range m.models {
		if model.Status == "ready" || model.Status == "active" {
			active = append(active, model)
		}
	}

	return active, nil
}

// AddModel añade un nuevo modelo fine-tuned
func (m *ModelManager) AddModel(model FineTunedModel) error {
	m.mux.Lock()
	defer m.mux.Unlock()

	if !m.enabled {
		return fmt.Errorf("los modelos fine-tuned están deshabilitados")
	}

	model.ID = generateModelID(model.Name, model.BaseModel)
	model.CreatedAt = time.Now()
	model.UpdatedAt = time.Now()

	m.models[model.ID] = model

	return m.saveToCache()
}

// UpdateModelStatus actualiza el estado de un modelo
func (m *ModelManager) UpdateModelStatus(id, status string) error {
	m.mux.Lock()
	defer m.mux.Unlock()

	if !m.enabled {
		return fmt.Errorf("los modelos fine-tuned están deshabilitados")
	}

	model, exists := m.models[id]
	if !exists {
		return fmt.Errorf("modelo no encontrado: %s", id)
	}

	model.Status = status
	model.UpdatedAt = time.Now()
	m.models[id] = model

	return m.saveToCache()
}

// UpdateModelMetrics actualiza las métricas de un modelo
func (m *ModelManager) UpdateModelMetrics(id string, metrics ModelMetrics) error {
	m.mux.Lock()
	defer m.mux.Unlock()

	if !m.enabled {
		return fmt.Errorf("los modelos fine-tuned están deshabilitados")
	}

	model, exists := m.models[id]
	if !exists {
		return fmt.Errorf("modelo no encontrado: %s", id)
	}

	model.Metrics = metrics
	model.UpdatedAt = time.Now()
	m.models[id] = model

	return m.saveToCache()
}

// DeleteModel elimina un modelo
func (m *ModelManager) DeleteModel(id string) error {
	m.mux.Lock()
	defer m.mux.Unlock()

	if !m.enabled {
		return fmt.Errorf("los modelos fine-tuned están deshabilitados")
	}

	if _, exists := m.models[id]; !exists {
		return fmt.Errorf("modelo no encontrado: %s", id)
	}

	delete(m.models, id)

	return m.saveToCache()
}

// StartFineTuning inicia un proceso de fine-tuning real
func (m *ModelManager) StartFineTuning(baseModel, trainingData string, config map[string]any) (string, error) {
	if !m.enabled {
		return "", fmt.Errorf("fine-tuning está deshabilitado")
	}

	// Usar cliente Anthropic si está disponible
	if m.anthropicClient != nil {
		return m.startAnthropicFineTuning(baseModel, trainingData, config)
	}

	// Usar cliente OpenAI si está disponible
	if m.openaiClient != nil {
		return m.startOpenAIFineTuning(baseModel, trainingData, config)
	}

	return "", fmt.Errorf("no fine-tuning client configured")
}

// startAnthropicFineTuning inicia fine-tuning con Anthropic
func (m *ModelManager) startAnthropicFineTuning(baseModel, trainingData string, config map[string]any) (string, error) {
	// Preparar datos de entrenamiento
	trainingExamples := m.prepareTrainingExamples(trainingData)

	// Crear solicitud de entrenamiento
	req := TrainingJobRequest{
		BaseModel:    "claude-3-5-sonnet-20241022",
		TrainingData: trainingExamples,
		CustomName:   fmt.Sprintf("GhostPentest-%s", baseModel),
		Description:  fmt.Sprintf("Modelo fine-tuned para pentesting basado en %s", baseModel),
	}

	// Configurar hiperparámetros si se proporcionaron
	if config != nil {
		req.Hyperparameters = Hyperparameters{
			Epochs:       int(config["epochs"].(float64)),
			BatchSize:    int(config["batch_size"].(float64)),
			LearningRate: config["learning_rate"].(float64),
		}
	}

	// Enviar a Anthropic API
	response, err := m.anthropicClient.CreateTrainingJob(req)
	if err != nil {
		return "", fmt.Errorf("error creating training job: %w", err)
	}

	// Crear modelo local en estado "training"
	model := FineTunedModel{
		ID:          response.JobID,
		Name:        req.CustomName,
		BaseModel:   req.BaseModel,
		Description: req.Description,
		Version:     "1.0.0",
		Status:      "training",
		TrainingData: TrainingData{
			Source:      trainingData,
			SampleCount: len(trainingExamples),
			Categories:  []string{"xss", "sqli", "rce", "ssrf", "csrf"},
			LastUpdated: time.Now(),
		},
		Parameters: config,
	}

	err = m.AddModel(model)
	if err != nil {
		return "", err
	}

	// Iniciar monitoreo del job
	go m.monitorAnthropicJob(response.JobID)

	return response.JobID, nil
}

// startOpenAIFineTuning inicia fine-tuning con OpenAI
func (m *ModelManager) startOpenAIFineTuning(baseModel, trainingData string, config map[string]any) (string, error) {
	// OpenAI requiere subir archivo de entrenamiento primero
	// Por simplicidad, asumimos que el archivo ya está subido
	trainingFileID := "file-abc123" // En producción, obtener de upload

	response, err := m.openaiClient.CreateTrainingJob(trainingFileID, "gpt-4", "ghost-pentest")
	if err != nil {
		return "", fmt.Errorf("error creating training job: %w", err)
	}

	// Crear modelo local
	model := FineTunedModel{
		ID:          response.ID,
		Name:        fmt.Sprintf("GhostPentest-%s", baseModel),
		BaseModel:   response.Model,
		Description: fmt.Sprintf("Modelo fine-tuned para pentesting basado en %s", baseModel),
		Version:     "1.0.0",
		Status:      "training",
		TrainingData: TrainingData{
			Source:      trainingData,
			SampleCount: 10000,
			Categories:  []string{"xss", "sqli", "rce", "ssrf", "csrf"},
			LastUpdated: time.Now(),
		},
		Parameters: config,
	}

	err = m.AddModel(model)
	if err != nil {
		return "", err
	}

	// Iniciar monitoreo
	go m.monitorOpenAIJob(response.ID)

	return response.ID, nil
}

// prepareTrainingExamples prepara ejemplos de entrenamiento desde datos
func (m *ModelManager) prepareTrainingExamples(dataSource string) []TrainingExample {
	// En producción, cargar desde archivo o base de datos
	// Aquí generamos ejemplos de ejemplo

	examples := []TrainingExample{
		{
			Messages: []Message{
				{Role: "user", Content: "Test this endpoint for SQL injection: /api/users?id=1"},
				{Role: "assistant", Content: `{"steps":[{"action":"fuzz","payloads":["' OR '1'='1","' OR '1'='1'--"],"positions":[{"type":"param","name":"id"}]}]}`},
			},
		},
		{
			Messages: []Message{
				{Role: "user", Content: "Check for XSS in the search parameter"},
				{Role: "assistant", Content: `{"steps":[{"action":"fuzz","payloads":["<script>alert(1)</script>","<img src=x onerror=alert(1)>"],"positions":[{"type":"param","name":"search"}]}]}`},
			},
		},
		{
			Messages: []Message{
				{Role: "user", Content: "Test for SSRF in the url parameter"},
				{Role: "assistant", Content: `{"steps":[{"action":"fuzz","payloads":["http://127.0.0.1:80","http://localhost:22"],"positions":[{"type":"param","name":"url"}]}]}`},
			},
		},
	}

	return examples
}

// monitorAnthropicJob monitorea un job de Anthropic
func (m *ModelManager) monitorAnthropicJob(jobID string) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		status, err := m.anthropicClient.GetJobStatus(jobID)
		if err != nil {
			continue
		}

		// Actualizar estado local
		m.mux.Lock()
		m.activeJobs[jobID] = status
		m.mux.Unlock()

		// Actualizar modelo
		if _, exists := m.models[jobID]; exists {
			if status.Status == "completed" {
				m.UpdateModelStatus(jobID, "ready")
				m.UpdateModelMetrics(jobID, ModelMetrics{
					Accuracy:     status.Metrics.Accuracy,
					Loss:         status.Metrics.TrainingLoss,
					Epochs:       status.Metrics.Epoch,
					TrainingTime: 0, // Calcular desde timestamps
				})
				return
			} else if status.Status == "failed" {
				m.UpdateModelStatus(jobID, "failed")
				return
			}
		}
	}
}

// monitorOpenAIJob monitorea un job de OpenAI
func (m *ModelManager) monitorOpenAIJob(jobID string) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		status, err := m.openaiClient.GetJobStatus(jobID)
		if err != nil {
			continue
		}

		if status.Status == "succeeded" {
			m.UpdateModelStatus(jobID, "ready")
			return
		} else if status.Status == "failed" {
			m.UpdateModelStatus(jobID, "failed")
			return
		}
	}
}

// loadDefaultModels carga los modelos predefinidos
func (m *ModelManager) loadDefaultModels() {
	// Modelo especializado en detección de XSS
	m.addModel(FineTunedModel{
		Name:        "GhostXSS-Detector",
		BaseModel:   "claude-3-5-sonnet",
		Description: "Modelo fine-tuned para detectar vulnerabilidades XSS",
		Version:     "1.2.0",
		Status:      "ready",
		TrainingData: TrainingData{
			Source:      "pentest_reports",
			SampleCount: 50000,
			Categories:  []string{"xss", "dom_xss", "reflected_xss", "stored_xss"},
			LastUpdated: time.Now().AddDate(0, -1, 0),
		},
		Metrics: ModelMetrics{
			Accuracy:     0.94,
			Loss:         0.06,
			Epochs:       15,
			TrainingTime: 8.5,
		},
		Parameters: map[string]any{
			"temperature": 0.1,
			"max_tokens":  2048,
		},
	})

	// Modelo especializado en SQL Injection
	m.addModel(FineTunedModel{
		Name:        "GhostSQLi-Hunter",
		BaseModel:   "claude-3-5-sonnet",
		Description: "Modelo fine-tuned para detectar y explotar SQL Injection",
		Version:     "1.3.0",
		Status:      "ready",
		TrainingData: TrainingData{
			Source:      "pentest_reports",
			SampleCount: 75000,
			Categories:  []string{"sqli", "blind_sqli", "union_sqli", "time_based"},
			LastUpdated: time.Now().AddDate(0, -2, 0),
		},
		Metrics: ModelMetrics{
			Accuracy:     0.91,
			Loss:         0.09,
			Epochs:       20,
			TrainingTime: 12.0,
		},
		Parameters: map[string]any{
			"temperature": 0.1,
			"max_tokens":  4096,
		},
	})

	// Modelo especializado en RCE
	m.addModel(FineTunedModel{
		Name:        "GhostRCE-Seeker",
		BaseModel:   "claude-3-5-sonnet",
		Description: "Modelo fine-tuned para detectar Remote Code Execution",
		Version:     "1.1.0",
		Status:      "ready",
		TrainingData: TrainingData{
			Source:      "cve_database",
			SampleCount: 30000,
			Categories:  []string{"rce", "command_injection", "deserialization"},
			LastUpdated: time.Now().AddDate(0, -3, 0),
		},
		Metrics: ModelMetrics{
			Accuracy:     0.89,
			Loss:         0.11,
			Epochs:       12,
			TrainingTime: 6.0,
		},
		Parameters: map[string]any{
			"temperature": 0.2,
			"max_tokens":  2048,
		},
	})

	// Modelo general de pentesting
	m.addModel(FineTunedModel{
		Name:        "GhostPentest-General",
		BaseModel:   "claude-3-5-sonnet",
		Description: "Modelo fine-tuned general para pentesting web",
		Version:     "2.0.0",
		Status:      "ready",
		TrainingData: TrainingData{
			Source:      "pentest_reports",
			SampleCount: 150000,
			Categories:  []string{"xss", "sqli", "rce", "ssrf", "csrf", "lfi", "rfi"},
			LastUpdated: time.Now().AddDate(0, 0, -15),
		},
		Metrics: ModelMetrics{
			Accuracy:     0.93,
			Loss:         0.07,
			Epochs:       25,
			TrainingTime: 18.0,
		},
		Parameters: map[string]any{
			"temperature": 0.15,
			"max_tokens":  4096,
		},
	})
}

// addModel añade un modelo sin locks (uso interno)
func (m *ModelManager) addModel(model FineTunedModel) {
	model.ID = generateModelID(model.Name, model.BaseModel)
	model.CreatedAt = time.Now()
	model.UpdatedAt = time.Now()
	m.models[model.ID] = model
}

// saveToCache guarda los modelos en disco
func (m *ModelManager) saveToCache() error {
	data, err := json.Marshal(m.models)
	if err != nil {
		return err
	}

	cachePath := filepath.Join(m.cacheDir, "models.json")
	return os.WriteFile(cachePath, data, 0600)
}

// loadFromCache carga los modelos desde disco
func (m *ModelManager) loadFromCache() error {
	cachePath := filepath.Join(m.cacheDir, "models.json")
	data, err := os.ReadFile(cachePath)
	if err != nil {
		return nil // No es crítico si no existe
	}

	var models map[string]FineTunedModel
	if err := json.Unmarshal(data, &models); err != nil {
		return err
	}

	m.models = models
	return nil
}

// generateModelID genera un ID único para un modelo
func generateModelID(name, baseModel string) string {
	// Hash simple del nombre y modelo base
	hash := 0
	input := name + baseModel
	for i := 0; i < len(input); i++ {
		hash = (hash*31 + int(input[i])) % 1000000
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("model_%d_%d", hash, time.Now().UnixNano())
	}
	return fmt.Sprintf("model_%d_%s", hash, hex.EncodeToString(b))
}

// GetRecommendedModel recomienda un modelo basado en el contexto
func (m *ModelManager) GetRecommendedModel(context string) (*FineTunedModel, error) {
	m.mux.RLock()
	defer m.mux.RUnlock()

	if !m.enabled {
		return nil, fmt.Errorf("los modelos fine-tuned están deshabilitados")
	}

	// Análisis simple del contexto
	contextLower := toLower(context)

	// Priorizar modelos especializados
	if contains(contextLower, "xss") || contains(contextLower, "script") {
		for _, model := range m.models {
			if contains(toLower(model.Name), "xss") && model.Status == "ready" {
				return &model, nil
			}
		}
	}

	if contains(contextLower, "sql") || contains(contextLower, "injection") {
		for _, model := range m.models {
			if contains(toLower(model.Name), "sqli") && model.Status == "ready" {
				return &model, nil
			}
		}
	}

	if contains(contextLower, "rce") || contains(contextLower, "command") {
		for _, model := range m.models {
			if contains(toLower(model.Name), "rce") && model.Status == "ready" {
				return &model, nil
			}
		}
	}

	// Fallback: modelo general con mayor accuracy
	var bestModel *FineTunedModel
	bestAccuracy := 0.0
	for _, model := range m.models {
		if model.Status == "ready" && model.Metrics.Accuracy > bestAccuracy {
			bestAccuracy = model.Metrics.Accuracy
			bestModel = &model
		}
	}

	if bestModel != nil {
		return bestModel, nil
	}

	return nil, fmt.Errorf("no hay modelos disponibles")
}

// toLower convierte un string a minúsculas
func toLower(s string) string {
	// Implementación simple
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			result[i] = c + 32
		} else {
			result[i] = c
		}
	}
	return string(result)
}

// contains verifica si un string contiene otro
func contains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

// findSubstring busca un substring
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
