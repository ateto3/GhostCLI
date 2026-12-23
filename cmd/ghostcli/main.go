package main

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ghostcli/ghostcli/internal/agent"
	"github.com/ghostcli/ghostcli/internal/browser"
	"github.com/ghostcli/ghostcli/internal/har"
	"github.com/ghostcli/ghostcli/internal/plugin"
	"github.com/ghostcli/ghostcli/internal/proxy"
	"github.com/ghostcli/ghostcli/internal/replay"
	"github.com/ghostcli/ghostcli/internal/routing"
	"github.com/ghostcli/ghostcli/internal/tui"
	"github.com/ghostcli/ghostcli/internal/utils"
	"github.com/ghostcli/ghostcli/internal/workspace"
)

var (
	Version   = "dev"     // se inyecta con -ldflags
	CommitSHA = "unknown" // opcional
	BuildDate = "unknown" // opcional
)

type Release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func getLatestRelease(owner, repo string) (*Release, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", owner, repo)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	var rel Release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

func downloadAndReplace(url, targetPath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download status %d", resp.StatusCode)
	}

	// Descomprimir tar.gz
	gzReader, err := gzip.NewReader(resp.Body)
	if err != nil {
		return err
	}
	defer gzReader.Close()
	tarReader := tar.NewReader(gzReader)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if header.Name == "ghostcli" || header.Name == "ghostcli.exe" {
			// Extraer a un archivo temporal
			tmpFile, err := os.CreateTemp("", "ghostcli-update")
			if err != nil {
				return err
			}
			defer os.Remove(tmpFile.Name())
			if _, err := io.Copy(tmpFile, tarReader); err != nil {
				tmpFile.Close()
				return err
			}
			tmpFile.Close()
			// Hacer ejecutable
			os.Chmod(tmpFile.Name(), 0755)
			// Reemplazar el binario actual
			return os.Rename(tmpFile.Name(), targetPath)
		}
	}
	return fmt.Errorf("binary not found in archive")
}

func updateSelf() error {
	currentExe, err := os.Executable()
	if err != nil {
		return err
	}
	rel, err := getLatestRelease("ghostcli", "ghostcli")
	if err != nil {
		return err
	}
	// Construir el nombre del asset esperado: ghostcli_<version>_<os>_<arch>.tar.gz
	assetName := fmt.Sprintf("ghostcli_%s_%s_%s.tar.gz", rel.TagName, runtime.GOOS, runtime.GOARCH)
	var downloadURL string
	for _, asset := range rel.Assets {
		if asset.Name == assetName {
			downloadURL = asset.BrowserDownloadURL
			break
		}
	}
	if downloadURL == "" {
		return fmt.Errorf("no asset found for %s/%s/%s", rel.TagName, runtime.GOOS, runtime.GOARCH)
	}
	return downloadAndReplace(downloadURL, currentExe)
}

func bindAddr(port int, bindAll bool) string {
	if bindAll {
		return fmt.Sprintf("0.0.0.0:%d", port)
	}
	return fmt.Sprintf("127.0.0.1:%d", port)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}
	cmd.Start()
}

func main() {
	// Crear archivo de log
	f, err := os.OpenFile("ghostcli.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("error opening log file: %v", err)
	}
	defer f.Close()
	log.SetOutput(f)
	log.Println("GhostCLI v2 iniciando...")

	// Flags
	port := flag.Int("port", 8080, "Port for the HTTP proxy")
	caCert := flag.String("ca-cert", "ca.crt", "Path to the CA certificate")
	caKey := flag.String("ca-key", "ca.key", "Path to the CA private key")
	stream := flag.Bool("stream", false, "Enable Agent Mode (JSON-RPC stream to stdout)")
	lazy := flag.Bool("lazy", false, "Enable Lazy Mode (interactive TUI)")
	mcpMode := flag.Bool("mcp", false, "Start MCP server on stdio for Claude Code integration")
	aiMode := flag.Bool("ai", false, "Enable AI Sandbox (requires Ollama)")
	aiModel := flag.String("ai-model", "mistral", "LLM model for AI Sandbox (requires Ollama)")
	useTor := flag.Bool("tor", false, "Route traffic through Tor (requires Tor service on port 9050)")
	apiMode := flag.Bool("api", false, "Start HTTP API server")
	apiPort := flag.Int("api-port", 9090, "Port for the API server")
	beginnerMode := flag.Bool("beginner", false, "Start in beginner mode (hide advanced features)")
	bindAll := flag.Bool("bind-all", false, "Bind proxy to all interfaces (0.0.0.0) instead of localhost")
	autoURL := flag.String("auto", "", "Run autonomous pentest against the given URL")
	browseURL := flag.String("browse", "", "Open URL in headless browser")
	importHAR := flag.String("import", "", "Import HAR file")
	exportHAR := flag.String("export", "", "Export HAR file")
	diffFiles := flag.String("diff", "", "Compare two .ghost files (format: fileA:fileB)")
	flag.Parse()

	// Comandos independientes (plugin, workspace, etc.)
	if len(os.Args) > 1 {
		switch os.Args[1] {

		// Dentro del case "update":
		case "update":
			if err := updateSelf(); err != nil {
				fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("GhostCLI updated successfully.")
			os.Exit(0)
		case "version":
			fmt.Printf("GhostCLI v%s (commit %s, built %s)\n", Version, CommitSHA, BuildDate)
			os.Exit(0)
		case "plugin":
			if len(os.Args) < 3 {
				fmt.Println("Uso: ghostcli plugin [search|install|publish]")
				os.Exit(1)
			}
			switch os.Args[2] {
			case "search":
				query := ""
				if len(os.Args) > 3 {
					query = os.Args[3]
				}
				plugins, err := plugin.SearchPlugins(query)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
					os.Exit(1)
				}
				for _, p := range plugins {
					fmt.Printf("- %s v%s by %s (%s)\n", p.Name, p.Version, p.Author, p.Description)
				}
			case "install":
				if len(os.Args) < 4 {
					fmt.Println("Uso: ghostcli plugin install <nombre>")
					os.Exit(1)
				}
				if err := plugin.InstallPlugin(os.Args[3]); err != nil {
					fmt.Printf("Error: %v\n", err)
					os.Exit(1)
				}
			case "publish":
				if len(os.Args) < 4 {
					fmt.Println("Uso: ghostcli plugin publish <directorio_plugin> [token_github]")
					os.Exit(1)
				}
				token := ""
				if len(os.Args) > 4 {
					token = os.Args[4]
				}
				if err := plugin.PublishPlugin(os.Args[3], token); err != nil {
					fmt.Printf("Error: %v\n", err)
					os.Exit(1)
				}
			default:
				fmt.Println("Comando desconocido. Usa: search, install, publish")
			}
			os.Exit(0)
		case "auto":
			if len(os.Args) < 3 {
				fmt.Println("Uso: ghostcli auto <url>")
				os.Exit(1)
			}
			runAutoPentestCLI(os.Args[2])
			os.Exit(0)
		case "browse":
			if len(os.Args) < 3 {
				fmt.Println("Uso: ghostcli browse <url>")
				os.Exit(1)
			}
			if err := browser.Run(browser.DefaultConfig(os.Args[2], "127.0.0.1:8080")); err != nil {
				fmt.Fprintf(os.Stderr, "Error de navegación: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("Navegación completada.")
			os.Exit(0)
		case "import":
			if len(os.Args) < 3 {
				fmt.Println("Uso: ghostcli import <archivo.har>")
				os.Exit(1)
			}
			runImportCLI(os.Args[2])
			os.Exit(0)
		case "export":
			if len(os.Args) < 3 {
				fmt.Println("Uso: ghostcli export <archivo.har>")
				os.Exit(1)
			}
			runExportCLI(os.Args[2])
			os.Exit(0)
		case "diff":
			if len(os.Args) < 4 {
				fmt.Println("Uso: ghostcli diff <sesion1.ghost> <sesion2.ghost>")
				os.Exit(1)
			}
			runDiffCLI(os.Args[2], os.Args[3])
			os.Exit(0)
		case "workspace":
			if len(os.Args) < 3 {
				fmt.Println("Uso: ghostcli workspace [new|list|use|current|rm]")
				os.Exit(1)
			}
			ws, _ := workspace.NewManager()
			switch os.Args[2] {
			case "new":
				if len(os.Args) < 4 {
					fmt.Println("Uso: ghostcli workspace new <nombre>")
					os.Exit(1)
				}
				ws.Create(os.Args[3])
				fmt.Println("Workspace creado.")
			case "list":
				names, _ := ws.List()
				for _, n := range names {
					fmt.Println(n)
				}
			case "use":
				if len(os.Args) < 4 {
					fmt.Println("Uso: ghostcli workspace use <nombre>")
					os.Exit(1)
				}
				ws.Use(os.Args[3])
				agent.PublishStreamEvent("workspace.changed", os.Args[3])
				fmt.Printf("Workspace cambiado a %s\n", os.Args[3])
			case "current":
				cur, _ := ws.Current()
				fmt.Println(cur)
			case "rm":
				if len(os.Args) < 4 {
					fmt.Println("Uso: ghostcli workspace rm <nombre>")
					os.Exit(1)
				}
				ws.Remove(os.Args[3])
				fmt.Println("Workspace eliminado.")
			}
			os.Exit(0)
		}
	}

	// Validar flags
	if *stream && *lazy {
		fmt.Fprintln(os.Stderr, "Error: cannot use --stream and --lazy together")
		os.Exit(1)
	}
	if !*stream && !*lazy && !*mcpMode && !*apiMode {
		fmt.Println("GhostCLI v2 - AI-Native Terminal Pentesting Suite")
		fmt.Println("\nUsage:")
		flag.PrintDefaults()
		fmt.Println("\nExamples:")
		fmt.Println("  ghostcli --lazy               # Interactive TUI mode")
		fmt.Println("  ghostcli --stream | analyzer  # Agent mode (JSON-RPC)")
		fmt.Println("  ghostcli --mcp                # MCP server mode (for Claude Code)")
		os.Exit(0)
	}

	// Inicializar gestor de certificados
	cm, err := proxy.NewCertManager(*caCert, *caKey)
	if err != nil {
		log.Fatalf("Failed to initialize cert manager: %v", err)
	}

	// Interceptor de historial compartido
	history := agent.NewHistoryInterceptor(1000)

	// Cargar plugins automáticamente
	pr := plugin.NewRuntime()
	if err := pr.LoadPluginsFromDir("plugins"); err != nil {
		log.Printf("Warning: could not load plugins: %v", err)
	}
	history.PluginRuntime = pr

	// Workspace manager global para todos los modos
	ws, err := workspace.NewManager()
	if err != nil {
		log.Fatalf("Workspace manager error: %v", err)
	}
	currentWS, _ := ws.Current()
	if currentWS == "" {
		currentWS = "default"
		if err := ws.Create(currentWS); err != nil {
			log.Printf("Could not create default workspace: %v", err)
		} else {
			ws.Use(currentWS)
		}
	}

	sessionFactory := func(name string) (replay.SessionStore, error) {
		return replay.NewLimitedSessionStore(ws.SessionsDir(name)), nil
	}

	var program *tea.Program
	var proxyEngine *proxy.ProxyEngine
	var sandbox *agent.Sandbox

	if *stream {
		if *autoURL != "" {
			go func() {
				sandbox := agent.NewSandbox("http://localhost:11434/api/generate", "mistral")
				auto := agent.NewAutoPentest(sandbox)
				for msg := range auto.Start(*autoURL) {
					agent.PublishEvent("auto.pentest.progress", msg)
				}
				agent.PublishEvent("auto.pentest.done", nil)
			}()
		}

		if *browseURL != "" {
			go func() {
				if err := browser.Run(browser.DefaultConfig(*browseURL, "127.0.0.1:8080")); err != nil {
					agent.PublishEvent("browser.error", err.Error())
				} else {
					agent.PublishEvent("browser.navigation", *browseURL)
				}
			}()
		}

		if *importHAR != "" {
			go func() {
				reqs, resps, err := har.Import(*importHAR)
				if err != nil {
					agent.PublishEvent("har.import.error", err.Error())
				} else {
					agent.PublishEvent("har.import.done", map[string]int{"requests": len(reqs), "responses": len(resps)})
				}
			}()
		}

		if *exportHAR != "" {
			go func() {
				if err := har.Export(history.ListRequests(), history.ListResponses(), *exportHAR); err != nil {
					agent.PublishEvent("har.export.error", err.Error())
				} else {
					agent.PublishEvent("har.export.done", *exportHAR)
				}
			}()
		}

		if *diffFiles != "" {
			go func() {
				parts := strings.SplitN(*diffFiles, ":", 2)
				if len(parts) != 2 {
					agent.PublishEvent("diff.error", "invalid diff format, use fileA:fileB")
					return
				}
				a, err1 := replay.Load(parts[0])
				b, err2 := replay.Load(parts[1])
				if err1 != nil || err2 != nil {
					agent.PublishEvent("diff.error", fmt.Sprintf("%v; %v", err1, err2))
					return
				}
				result := agent.CompareSessions(a, b, parts[0], parts[1])
				agent.PublishEvent("diff.done", result)
			}()
		}
		// === AGENT MODE ===
		agent.SetStreamOutput(os.Stdout)
		streamInterceptor := agent.NewStreamInterceptor()
		interceptor := agent.NewDiscoveryInterceptor(streamInterceptor)
		proxyEngine = proxy.NewProxyEngine(cm, interceptor)
		if *useTor {
			client, err := routing.NewTorClient("")
			if err != nil {
				log.Fatalf("Failed to configure Tor: %v", err)
			}
			proxy.CustomTransport = client.Transport
		}

		go func() {
			addr := bindAddr(*port, *bindAll)
			log.Printf("Starting proxy in agent mode on %s", addr)
			if err := proxyEngine.Start(addr); err != nil {
				log.Printf("Proxy error: %v", err)
			}
		}()

		fmt.Fprintln(os.Stderr, "GhostCLI running in agent mode. Press Ctrl+C to stop.")
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down...")
		os.Exit(0)

	} else if *mcpMode {
		// === MCP MODE ===
		discoveryInterceptor := agent.NewDiscoveryInterceptor(history)
		interceptor := discoveryInterceptor
		proxyEngine = proxy.NewProxyEngine(cm, interceptor)
		if *useTor {
			client, err := routing.NewTorClient("")
			if err != nil {
				log.Fatalf("Failed to create Tor client: %v", err)
			}
			proxy.CustomTransport = client.Transport
		}

		go func() {
			addr := bindAddr(*port, *bindAll)
			log.Printf("Starting proxy for MCP on %s", addr)
			if err := proxyEngine.Start(addr); err != nil {
				log.Printf("Proxy error: %v", err)
			}
		}()

		server := agent.NewMCPServer(history, proxyEngine, discoveryInterceptor)
		log.Println("MCP server started on stdio")
		if err := server.Run(); err != nil {
			log.Fatalf("MCP server error: %v", err)
		}
		return
	} else if *apiMode {
		// === API MODE ===
		discoveryInterceptor := agent.NewDiscoveryInterceptor(history)
		interceptor := discoveryInterceptor
		proxyEngine = proxy.NewProxyEngine(cm, interceptor)

		go func() {
			addr := bindAddr(*port, *bindAll)
			log.Printf("Starting proxy for API on %s", addr)
			if err := proxyEngine.Start(addr); err != nil {
				log.Printf("Proxy error: %v", err)
			}
		}()

		apiServer := agent.NewAPIServer(history, proxyEngine, discoveryInterceptor)
		log.Printf("API server started on port %d", *apiPort)
		if err := apiServer.ListenAndServe(fmt.Sprintf(":%d", *apiPort)); err != nil {
			log.Fatalf("API server error: %v", err)
		}
	} else {
		// === LAZY MODE (TUI) ===
		// Workspace setup compartido por todos los modos
		ws, err := workspace.NewManager()
		if err != nil {
			log.Fatalf("Workspace manager error: %v", err)
		}
		currentWS, _ := ws.Current()
		if currentWS == "" {
			currentWS = "default"
			if err := ws.Create(currentWS); err != nil {
				log.Printf("Could not create default workspace: %v", err)
			} else {
				ws.Use(currentWS)
			}
		}
		sessionDir := ws.SessionsDir(currentWS)
		sessionStore := replay.NewLimitedSessionStore(sessionDir)

		if *aiMode {
			log.Println("Checking Ollama")
			if err := agent.EnsureOllama(); err != nil {
				log.Println("Ollama error: ", err)
				fmt.Fprintf(os.Stderr, "AI Sandbox no disponible: %v\n", err)
				os.Exit(1)
			}
			aiModel := *aiModel
			if aiModel == "" {
				aiModel = "mistral"
			}
			if !agent.HasModel(aiModel) {
				log.Printf("Descargando modelo %s...", aiModel)
				exec.Command("ollama", "pull", aiModel).Run()
			}
			log.Println("Ollama set up successfuly")
			sandbox = agent.NewSandbox("http://localhost:11434/api/generate", "mistral")
		}

		tuiInterceptor := &tui.TUIInterceptor{
			History: history,
		}
		interceptor := agent.NewDiscoveryInterceptor(tuiInterceptor)
		proxyEngine = proxy.NewProxyEngine(cm, interceptor)
		if *useTor {
			client, err := routing.NewTorClient("")
			if err != nil {
				log.Fatalf("Failed to create Tor client: %v", err)
			}
			proxy.CustomTransport = client.Transport
		}

		cfg, _ := utils.LoadConfig()
		appModel := tui.NewAppModel(
			proxyEngine,
			sandbox,
			interceptor,
			history,
			sessionStore,
			*beginnerMode,
			cfg,
			ws,
			currentWS,
			sessionFactory,
			*port,
		)
		program = tea.NewProgram(appModel, tea.WithAltScreen(), tea.WithMouseCellMotion())
		tuiInterceptor.Program = program
		appModel.Program = program
		proxyEngine = proxy.NewProxyEngine(cm, interceptor)
		appModel.SetProxyEngine(proxyEngine)

		go func() {
			addr := bindAddr(*port, *bindAll)
			log.Printf("Starting proxy in lazy mode on %s", addr)
			if err := proxyEngine.Start(addr); err != nil {
				log.Printf("Proxy error: %v", err)
			}
		}()

		// Abrir navegador (Chrome con proxy)
		go func() {
			time.Sleep(1 * time.Second)
			chromePaths := []string{
				"google-chrome",
				"chromium-browser",
				"chromium",
				"google-chrome-stable",
			}
			var chrome string
			for _, p := range chromePaths {
				if _, err := exec.LookPath(p); err == nil {
					chrome = p
					break
				}
			}
			if chrome != "" {
				tmpDir := "/tmp/ghostcli-chrome"
				os.MkdirAll(tmpDir, 0700)
				exec.Command(chrome,
					fmt.Sprintf("--proxy-server=http://127.0.0.1:%d", *port),
					"--user-data-dir="+tmpDir,
					"--new-instance",
					"http://example.com",
				).Start()
			} else {
				openBrowser("http://example.com")
				log.Println("Chrome no encontrado. Abriendo navegador sin proxy.")
			}
		}()

		// Manejar Ctrl+C
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-sigChan
			log.Println("Shutting down...")
			os.Exit(0)
		}()

		// Arrancar TUI
		if _, err := program.Run(); err != nil {
			log.Fatalf("Error running TUI: %v", err)
		}
		log.Println("TUI exited normally")
	}
}
