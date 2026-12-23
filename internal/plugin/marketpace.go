package plugin

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	MarketplaceRepo = "https://api.github.com/repos/ghostcli/plugins/contents"
	PluginsDir      = "plugins"
)

// PluginMeta representa la estructura de un plugin.json.
type PluginMeta struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Author      string   `json:"author"`
	Description string   `json:"description"`
	License     string   `json:"license"`
	Tags        []string `json:"tags"`
	Main        string   `json:"main"` // ruta al archivo .lua
	Downloads   int      `json:"downloads,omitempty"`
	Rating      float64  `json:"rating,omitempty"`
}

// SearchPlugins busca plugins en el marketplace.
func SearchPlugins(query string) ([]PluginMeta, error) {
	url := MarketplaceRepo
	if query != "" {
		url = fmt.Sprintf("https://api.github.com/search/code?q=%s+repo:ghostcli/plugins+path:plugin.json", query)
	}
	resp, err := httpGet(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var plugins []PluginMeta
	switch v := result.(type) {
	case []any: // listado de directorios
		for _, item := range v {
			itemMap := item.(map[string]any)
			name := itemMap["name"].(string)
			if itemMap["type"] == "dir" {
				// leer plugin.json dentro del directorio
				meta, err := fetchPluginMeta(fmt.Sprintf("%s/%s/plugin.json", MarketplaceRepo, name))
				if err == nil {
					plugins = append(plugins, meta)
				}
			}
		}
	case map[string]any: // búsqueda
		items := v["items"].([]any)
		for _, item := range items {
			itemMap := item.(map[string]any)
			htmlURL := itemMap["html_url"].(string)
			if strings.Contains(htmlURL, "plugin.json") {
				meta, err := fetchPluginMeta(htmlURL)
				if err == nil {
					plugins = append(plugins, meta)
				}
			}
		}
	}
	return plugins, nil
}

// InstallPlugin descarga e instala un plugin desde el marketplace.
func InstallPlugin(name string) error {
	// Buscar el plugin.json del plugin
	metaURL := fmt.Sprintf("%s/%s/plugin.json", MarketplaceRepo, name)
	meta, err := fetchPluginMeta(metaURL)
	if err != nil {
		return fmt.Errorf("plugin '%s' no encontrado: %w", name, err)
	}

	// Descargar el archivo .lua
	luaURL := fmt.Sprintf("%s/%s/%s", MarketplaceRepo, name, meta.Main)
	resp, err := httpGet(luaURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var fileInfo map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&fileInfo); err != nil {
		return err
	}
	downloadURL, ok := fileInfo["download_url"].(string)
	if !ok {
		return fmt.Errorf("no se pudo obtener la URL de descarga")
	}

	luaResp, err := httpGet(downloadURL)
	if err != nil {
		return err
	}
	defer luaResp.Body.Close()

	luaCode, err := io.ReadAll(luaResp.Body)
	if err != nil {
		return err
	}

	// Guardar en plugins/
	destPath := filepath.Join(PluginsDir, meta.Main)
	if err := os.WriteFile(destPath, luaCode, 0644); err != nil {
		return err
	}

	fmt.Printf("Plugin '%s' v%s instalado en %s\n", meta.Name, meta.Version, destPath)
	return nil
}

// PublishPlugin lee el plugin.json y el .lua, y los sube al repo usando la API de GitHub.
func PublishPlugin(pluginDir, token string) error {
	metaPath := filepath.Join(pluginDir, "plugin.json")
	metaBytes, err := os.ReadFile(metaPath)
	if err != nil {
		return fmt.Errorf("no se encontró plugin.json: %w", err)
	}

	var meta PluginMeta
	if err := json.Unmarshal(metaBytes, &meta); err != nil {
		return fmt.Errorf("plugin.json inválido: %w", err)
	}

	if meta.Main == "" {
		return fmt.Errorf("plugin.json requiere el campo 'main'")
	}

	luaPath := filepath.Join(pluginDir, meta.Main)
	luaBytes, err := os.ReadFile(luaPath)
	if err != nil {
		return fmt.Errorf("no se pudo leer %s: %w", meta.Main, err)
	}

	// Subir plugin.json
	if err := uploadToGitHub(token, meta.Name+"/plugin.json", metaBytes, "Add/update plugin.json"); err != nil {
		return fmt.Errorf("error subiendo plugin.json: %w", err)
	}

	// Subir el archivo .lua
	if err := uploadToGitHub(token, meta.Name+"/"+meta.Main, luaBytes, "Add/update Lua plugin"); err != nil {
		return fmt.Errorf("error subiendo %s: %w", meta.Main, err)
	}

	fmt.Printf("✅ Plugin '%s' publicado correctamente en el marketplace.\n", meta.Name)
	fmt.Printf("Los usuarios ya pueden instalarlo con: ghostcli plugin install %s\n", meta.Name)
	return nil
}

// uploadToGitHub sube un archivo al repositorio ghostcli/plugins.
func uploadToGitHub(token, path string, content []byte, message string) error {
	encoded := base64.StdEncoding.EncodeToString(content)

	// Verificar si el archivo ya existe (para obtener su SHA)
	sha := ""
	existURL := fmt.Sprintf("%s/%s", MarketplaceRepo, path)
	req, err := http.NewRequest("GET", existURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "token "+token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err == nil && resp.StatusCode == 200 {
		var existing map[string]any
		json.NewDecoder(resp.Body).Decode(&existing)
		if s, ok := existing["sha"].(string); ok {
			sha = s
		}
		resp.Body.Close()
	}

	body := map[string]any{
		"message": message,
		"content": encoded,
	}
	if sha != "" {
		body["sha"] = sha
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return err
	}
	putURL := fmt.Sprintf("%s/%s", MarketplaceRepo, path)

	req, err = http.NewRequest("PUT", putURL, bytes.NewReader(jsonBody))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "token "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err = client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("error %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// ReadLocalPluginJSON lee un plugin.json local y devuelve sus metadatos.
func ReadLocalPluginJSON(dir string) (*PluginMeta, error) {
	metaPath := filepath.Join(dir, "plugin.json")
	metaBytes, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, err
	}
	var meta PluginMeta
	if err := json.Unmarshal(metaBytes, &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

func fetchPluginMeta(url string) (PluginMeta, error) {
	resp, err := httpGet(url)
	if err != nil {
		return PluginMeta{}, err
	}
	defer resp.Body.Close()

	var meta PluginMeta
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return PluginMeta{}, err
	}
	return meta, nil
}

func httpGet(url string) (*http.Response, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	return client.Do(req)
}
