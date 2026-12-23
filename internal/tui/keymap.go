package tui

// Vista actual de la aplicación
type View int

const (
	ProxyView View = iota
	RepeaterView
	IntruderView
	DiscoveryView
)

// KeyMap agrupa todos los atajos de teclado por vista.
type KeyMap struct {
	// Globales (funcionan en cualquier vista)
	Quit              []string
	ShowVulnerability []string
	Why               []string

	// Proxy
	Intercept      []string
	Filter         []string
	Repeat         []string
	SendToIntruder []string
	Discovery      []string
	SaveSession    []string
	LoadSession    []string
	CommandMode    []string

	// Repeater
	Send         []string
	AddHeader    []string
	RemoveHeader []string
	BackToProxy  []string

	// Intruder
	StartFuzz    []string
	ClearResults []string

	// Discovery
	TestInRepeater []string

	// Onboarding
	SkipOnboarding []string
	Help           []string

	// Navegación común
	Up   []string
	Down []string
	Tab  []string
}

// DefaultKeyMap contiene los atajos por defecto.
var DefaultKeyMap = KeyMap{
	// Navegación común en todas las vistas
	Quit:              []string{"q", "ctrl+c"},
	ShowVulnerability: []string{"v"},
	Why:               []string{"w"},

	// Proxy
	Intercept:      []string{"i"},
	Filter:         []string{"f"},
	Repeat:         []string{"r"},
	SendToIntruder: []string{"ctrl+i"},
	Discovery:      []string{"d"},
	SaveSession:    []string{"s"},
	LoadSession:    []string{"l"},
	CommandMode:    []string{":"},

	// Repeater
	Send:         []string{"ctrl+s"},
	AddHeader:    []string{"ctrl+a"},
	RemoveHeader: []string{"ctrl+d"},
	BackToProxy:  []string{"esc"},

	// Intruder
	StartFuzz:    []string{"ctrl+s"},
	ClearResults: []string{"ctrl+r"},

	// Discovery
	TestInRepeater: []string{"enter"},

	// Onboarding
	SkipOnboarding: []string{"q", "esc"},
	Help:           []string{"F1", "?"},

	// Navegación común
	Up:   []string{"up", "k"},
	Down: []string{"down", "j"},
	Tab:  []string{"tab"},
}

// Matches verifica si la tecla pulsada coincide con alguno de los atajos configurados.
func Matches(key string, bindings []string) bool {
	for _, b := range bindings {
		if key == b {
			return true
		}
	}
	return false
}
