package main

import (
	"fmt"
	"os"

	"github.com/ghostcli/ghostcli/internal/agent"
	"github.com/ghostcli/ghostcli/internal/browser"
	"github.com/ghostcli/ghostcli/internal/har"
	"github.com/ghostcli/ghostcli/internal/replay"
)

func runAutoPentestCLI(target string) {
	sandbox := agent.NewSandbox("http://localhost:11434/api/generate", "mistral")
	auto := agent.NewAutoPentest(sandbox)
	progress := auto.Start(target)
	for msg := range progress {
		fmt.Println(msg)
	}
}

func runBrowserCLI(target string) {
	cfg := browser.DefaultConfig(target, "127.0.0.1:8080")
	if err := browser.Run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error de navegación: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Navegación completada.")
}

func runImportCLI(filename string) {
	history := agent.NewHistoryInterceptor(1000)
	// No usamos history, solo importamos y mostramos resumen
	reqs, resps, err := har.Import(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error importando: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Importadas %d peticiones y %d respuestas.\n", len(reqs), len(resps))
	_ = history
}

func runExportCLI(filename string) {
	history := agent.NewHistoryInterceptor(1000)
	reqs := history.ListRequests()
	resps := history.ListResponses()
	if err := har.Export(reqs, resps, filename); err != nil {
		fmt.Fprintf(os.Stderr, "Error exportando: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Exportado a %s\n", filename)
}

func runDiffCLI(fileA, fileB string) {
	a, err1 := replay.Load(fileA)
	b, err2 := replay.Load(fileB)
	if err1 != nil || err2 != nil {
		fmt.Fprintf(os.Stderr, "Error cargando sesiones: %v, %v\n", err1, err2)
		os.Exit(1)
	}
	result := agent.CompareSessions(a, b, fileA, fileB)
	fmt.Printf("Diferencias entre %s y %s:\n", fileA, fileB)
	for _, c := range result.Changes {
		fmt.Printf("  [%s] %s (índice %d)\n", c.Type, c.Field, c.Index)
		if c.Old != "" {
			fmt.Printf("    - %s\n", c.Old)
		}
		if c.New != "" {
			fmt.Printf("    + %s\n", c.New)
		}
	}
	if len(result.Changes) == 0 {
		fmt.Println("No hay diferencias.")
	}
}
