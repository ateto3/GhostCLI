package browser

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/chromedp/chromedp"
)

// Config controla la sesión de navegación.
type Config struct {
	URL         string        // URL a visitar
	ProxyAddr   string        // dirección del proxy GhostCLI (ej. "127.0.0.1:8080")
	Headless    bool          // ejecutar sin interfaz gráfica
	Timeout     time.Duration // tiempo máximo de navegación
	ScrollSteps int           // cuántas veces hacer scroll
}

// DefaultConfig devuelve una configuración razonable.
func DefaultConfig(url string, proxyAddr string) Config {
	return Config{
		URL:         url,
		ProxyAddr:   proxyAddr,
		Headless:    true,
		Timeout:     30 * time.Second,
		ScrollSteps: 3,
	}
}

// Run lanza Chrome, navega a la URL, y se apoya en el proxy para que GhostCLI capture el tráfico.
func Run(cfg Config) error {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", cfg.Headless),
		chromedp.ProxyServer(cfg.ProxyAddr),
		chromedp.Flag("ignore-certificate-errors", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel2 := chromedp.NewContext(allocCtx)
	defer cancel2()

	ctx, cancel3 := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel3()

	var title string
	err := chromedp.Run(ctx,
		chromedp.Navigate(cfg.URL),
		chromedp.Sleep(2*time.Second),
		chromedp.Title(&title),
	)
	if err != nil {
		return fmt.Errorf("navegación fallida: %w", err)
	}

	log.Printf("[Browser] Título: %s", title)

	// Scroll para descubrir peticiones lazy-loading
	for i := 0; i < cfg.ScrollSteps; i++ {
		chromedp.Run(ctx,
			chromedp.Evaluate(`window.scrollBy(0, window.innerHeight)`, nil),
			chromedp.Sleep(1*time.Second),
		)
	}

	return nil
}
