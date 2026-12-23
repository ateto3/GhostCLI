package finetuning

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// AnthropicFineTuningClient cliente para fine-tuning de Anthropic
type AnthropicFineTuningClient struct {
	apiKey  string
	baseURL string
	timeout time.Duration
}

// NewAnthropicFineTuningClient crea un cliente para fine-tuning
func NewAnthropicFineTuningClient(apiKey string) *AnthropicFineTuningClient {
	return &AnthropicFineTuningClient{
		apiKey:  apiKey,
		baseURL: "https://api.anthropic.com/v1/fine-tuning",
		timeout: 300 * time.Second, // 5 minutos timeout
	}
}

// CreateTrainingJob crea un job de entrenamiento
func (c *AnthropicFineTuningClient) CreateTrainingJob(req TrainingJobRequest) (*TrainingJobResponse, error) {
	jsonBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("error encoding request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", c.baseURL+"/jobs", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: c.timeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var result TrainingJobResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	return &result, nil
}

// GetJobStatus obtiene el estado de un job
func (c *AnthropicFineTuningClient) GetJobStatus(jobID string) (*TrainingJobStatus, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/jobs/%s", c.baseURL, jobID), nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var status TrainingJobStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	return &status, nil
}

// ListJobs lista todos los jobs de entrenamiento
func (c *AnthropicFineTuningClient) ListJobs() ([]TrainingJobStatus, error) {
	req, err := http.NewRequest("GET", c.baseURL+"/jobs", nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Jobs []TrainingJobStatus `json:"jobs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	return result.Jobs, nil
}

// CancelJob cancela un job de entrenamiento
func (c *AnthropicFineTuningClient) CancelJob(jobID string) error {
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/jobs/%s/cancel", c.baseURL, jobID), nil)
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// TrainingJobRequest solicitud de entrenamiento
type TrainingJobRequest struct {
	BaseModel       string            `json:"base_model"`
	TrainingData    []TrainingExample `json:"training_data"`
	Hyperparameters Hyperparameters   `json:"hyperparameters,omitempty"`
	CustomName      string            `json:"custom_name,omitempty"`
	Description     string            `json:"description,omitempty"`
}

// TrainingExample ejemplo de entrenamiento
type TrainingExample struct {
	Messages []Message `json:"messages"`
}

// Message mensaje de entrenamiento
type Message struct {
	Role    string `json:"role"` // "user" o "assistant"
	Content string `json:"content"`
}

// Hyperparameters hiperparámetros de entrenamiento
type Hyperparameters struct {
	Epochs            int     `json:"epochs,omitempty"`
	BatchSize         int     `json:"batch_size,omitempty"`
	LearningRate      float64 `json:"learning_rate,omitempty"`
	EarlyStopPatience int     `json:"early_stop_patience,omitempty"`
}

// TrainingJobResponse respuesta de creación de job
type TrainingJobResponse struct {
	JobID     string `json:"job_id"`
	Status    string `json:"status"`
	BaseModel string `json:"base_model"`
	CreatedAt string `json:"created_at"`
}

// TrainingJobStatus estado de un job
type TrainingJobStatus struct {
	JobID       string          `json:"job_id"`
	Status      string          `json:"status"` // "pending", "running", "completed", "failed", "cancelled"
	BaseModel   string          `json:"base_model"`
	CustomName  string          `json:"custom_name,omitempty"`
	Progress    float64         `json:"progress"` // 0.0 a 1.0
	Metrics     TrainingMetrics `json:"metrics,omitempty"`
	Error       string          `json:"error,omitempty"`
	CreatedAt   string          `json:"created_at"`
	StartedAt   string          `json:"started_at,omitempty"`
	CompletedAt string          `json:"completed_at,omitempty"`
}

// TrainingMetrics métricas de entrenamiento
type TrainingMetrics struct {
	Epoch          int     `json:"epoch"`
	TotalEpochs    int     `json:"total_epochs"`
	TrainingLoss   float64 `json:"training_loss"`
	ValidationLoss float64 `json:"validation_loss"`
	Accuracy       float64 `json:"accuracy"`
	LearningRate   float64 `json:"learning_rate"`
}

// OpenAIFineTuningClient cliente para fine-tuning de OpenAI
type OpenAIFineTuningClient struct {
	apiKey  string
	baseURL string
	timeout time.Duration
}

// NewOpenAIFineTuningClient crea un cliente para fine-tuning de OpenAI
func NewOpenAIFineTuningClient(apiKey string) *OpenAIFineTuningClient {
	return &OpenAIFineTuningClient{
		apiKey:  apiKey,
		baseURL: "https://api.openai.com/v1/fine_tuning/jobs",
		timeout: 300 * time.Second,
	}
}

// CreateTrainingJob crea un job de entrenamiento en OpenAI
func (c *OpenAIFineTuningClient) CreateTrainingJob(trainingFileID string, model string, suffix string) (*OpenAITrainingJobResponse, error) {
	reqBody := map[string]interface{}{
		"training_file": trainingFileID,
		"model":         model,
	}
	if suffix != "" {
		reqBody["suffix"] = suffix
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("error encoding request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", c.baseURL, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	client := &http.Client{Timeout: c.timeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var result OpenAITrainingJobResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	return &result, nil
}

// GetJobStatus obtiene el estado de un job en OpenAI
func (c *OpenAIFineTuningClient) GetJobStatus(jobID string) (*OpenAITrainingJobStatus, error) {
	req, err := http.NewRequest("GET", c.baseURL+"/"+jobID, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var status OpenAITrainingJobStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	return &status, nil
}

// UploadTrainingFile sube un archivo de entrenamiento a OpenAI
func (c *OpenAIFineTuningClient) UploadTrainingFile(data []byte, purpose string) (string, error) {
	// OpenAI requiere subir el archivo primero
	// Implementación simplificada
	return "", fmt.Errorf("file upload not implemented")
}

// OpenAITrainingJobResponse respuesta de OpenAI
type OpenAITrainingJobResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Model  string `json:"model"`
}

// OpenAITrainingJobStatus estado de job OpenAI
type OpenAITrainingJobStatus struct {
	ID         string                `json:"id"`
	Status     string                `json:"status"`
	Model      string                `json:"model"`
	CreatedAt  int64                 `json:"created_at"`
	FinishedAt *int64                `json:"finished_at,omitempty"`
	Result     *OpenAITrainingResult `json:"result,omitempty"`
	Error      *OpenAIError          `json:"error,omitempty"`
}

// OpenAITrainingResult resultado del entrenamiento
type OpenAITrainingResult struct {
	File           string `json:"file"`
	BaseModel      string `json:"base_model"`
	FinishedAt     int64  `json:"finished_at"`
	FineTunedModel string `json:"fine_tuned_model"`
}

// OpenAIError error de OpenAI
type OpenAIError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}
