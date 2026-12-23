package utils

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ProxyPort      int    `yaml:"proxy_port"`
	Theme          string `yaml:"theme"`     // "dark" o "light"
	LogLevel       string `yaml:"log_level"` // "debug", "info", "warn", "error"
	BeginnerMode   bool   `yaml:"beginner_mode"`
	OnboardingDone bool   `yaml:"onboarding_done"`
	AIOllamaModel  string `yaml:"ai_ollama_model"` // "mistral", "llama3.2", etc.
	AIEnabled      bool   `yaml:"ai_enabled"`
	FilterEnabled  bool   `yaml:"filter_enabled"` // filtro de ruido por defecto
	InterceptOn    bool   `yaml:"intercept_on"`   // interceptación HTTPS por defecto
	TorRouting     bool   `yaml:"tor_routing"`
	VPNProxyURL    string `yaml:"vpn_proxy_url"`
	AnthropicModel string `yaml:"anthropic_model"` // Modelo de Anthropic
	RAGEnabled     bool   `yaml:"rag_enabled"`     // Habilitar RAG con CVE database
}

func LoadConfig() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".ghostcli", "config.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		// Valores por defecto
		return &Config{
			ProxyPort:      8080,
			Theme:          "dark",
			LogLevel:       "info",
			BeginnerMode:   true,
			AIEnabled:      false,
			FilterEnabled:  true,
			InterceptOn:    true,
			AIOllamaModel:  "mistral",
			RAGEnabled:     false,
			AnthropicModel: "claude-3-5-sonnet-20241022",
		}, nil
	}
	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	return &cfg, err
}

func (c *Config) Save() error {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".ghostcli")
	os.MkdirAll(dir, 0700)
	path := filepath.Join(dir, "config.yaml")
	data, _ := yaml.Marshal(c)
	return os.WriteFile(path, data, 0644)
}
