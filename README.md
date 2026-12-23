# 👻 GhostCLI v2 – The AI-Native Terminal Pentesting Suite (Community Edition)

**GhostCLI v2** es el "Burp Suite" de la terminal que ahora piensa, aprende y se extiende. Es un ecosistema completo *terminal‑native* y **open-source (MIT)** que unifica un proxy interactivo ultrarrápido, un Repeater, un Fuzzer, un **AI Sandbox** para describir ataques en lenguaje natural y un sistema de plugins modular.

Diseñado tanto para humanos como para inteligencia artificial, expone un stream JSON‑RPC nativo, un servidor HTTP API y un servidor **Model Context Protocol (MCP)** para que los agentes autónomos auditen objetivos sin fricciones. Todo compilado en un único binario ultraeficiente en Go. Devuelve todos los datos de los interceptadores y todos los resultados de los fuzzeos en tiempo real en formato JSON o YAML.

**Community Edition es 100% gratis y open-source.** El AI Sandbox funciona con un LLM local mediante Ollama.

## 🚀 Instalación

```bash
git clone https://github.com/ghostcli/ghostcli.git
cd ghostcli
go build -o ghostcli ./cmd/ghostcli
./ghostcli --lazy
``` 

## **🧠 AI Sandbox (IA local con Ollama)**

GhostCLI ejecuta el AI Sandbox contra un LLM local mediante Ollama:

1. Instala Ollama:
```bash
curl -fsSL https://ollama.com/install.sh | sh
```

2. Inicia el servicio:
```bash
ollama serve
```

3. Descarga un modelo ligero (recomendamos `mistral` o `llama3.2`):
```bash
ollama pull mistral
```

4. GhostCLI se conectará automáticamente a `http://localhost:11434`.

Luego inicia GhostCLI con `./ghostcli --lazy --ai`.


## **✨ Características Principales**

- **🧩 Plugin System (Lua):** Extiende el proxy, fuzzer y TUI con scripts ligeros.
- **🤖 AI Sandbox:** Describe ataques en lenguaje natural y GhostCLI los ejecuta y explica cada paso.
- **🕵️ Auto‑Discovery:** Descubre esquemas GraphQL y endpoints REST automáticamente.
- **📼 Session Replay:** Graba y reproduce sesiones completas de pentesting.
- **🌐 Tor/VPN Routing:** Enruta el tráfico a través de la red Tor o una VPN.
- **📝 Auto‑Remediation:** Genera informes de vulnerabilidades y sugiere parches.
- **🔌 API HTTP + MCP Server:** Controla GhostCLI desde scripts o agentes de IA.
- **🎓 Onboarding interactivo:** Tutorial paso a paso en la TUI.
- **⚙️ Configuración completa:** Menú de ajustes persistente en `~/.ghostcli/config.yaml`.
- **💡 Sugerencias de seguridad:** Heurísticas + AI que proponen pruebas mientras navegas.

## **⌨️ Atajos de teclado (TUI)**

| **Atajo** | **Acción** |
| --- | --- |
| `q` | Salir de GhostCLI |
| `r` | Enviar selección al Repeater |
| `i` | Toggle interceptación HTTPS |
| `f` | Toggle filtro de ruido (Google, etc.) |
| `d` | Vista Discovery |
| `Ctrl+I` | Enviar al Intruder |
| `s` / `l` | Guardar / Cargar sesión |
| `:` | Modo comando (AI Sandbox, settings, tutorial) |
| `?` | Ayuda contextual de la vista actual |
| `w` | Explicación "WHY" del último paso del AI |
| `v` | Ver última vulnerabilidad detectada |
| `↑/↓` o `j/k` | Navegar por el historial de tráfico |
| `Tab` | Cambiar foco entre campos (Repeater/Intruder) |
| `Esc` | Volver al Proxy desde cualquier vista |
| `Ctrl+S` | Enviar petición (Repeater) / Iniciar fuzzing (Intruder) |

## **🖥️ Modos de ejecución**

```bash
# Modo interactivo (TUI)
./ghostcli --lazy

# Modo agente (stream JSON‑RPC por stdout)
./ghostcli --stream | python analyzer.py

# Modo servidor API HTTP
./ghostcli --api --port 9090

# Modo MCP (para Claude Code)
./ghostcli --mcp

# Modo AI Sandbox (requiere Ollama)
./ghostcli --lazy --ai

# Modo principiante
./ghostcli --lazy --beginner

# Enrutar tráfico por Tor
./ghostcli --lazy --tor
```

## **🛠️ Comandos CLI**

```bash
ghostcli plugin search "sqli"           # Buscar plugins en el marketplace
ghostcli plugin install example_cve     # Instalar un plugin
ghostcli plugin publish ./mi_plugin     # Publicar un plugin
```

## **📡 API HTTP (`-api`)**

Cuando se inicia con `--api`, GhostCLI expone un servidor HTTP JSON‑RPC 2.0.

**Endpoints:**

| **Método** | **Ruta** | **Descripción** |
| --- | --- | --- |
| `POST` | `/rpc` | Endpoint JSON‑RPC principal |
| `GET` | `/health` | Health check (devuelve 200 OK) |
| `GET` | `/metrics` | Métricas en formato Prometheus |

**Métodos JSON‑RPC disponibles:** `proxy.list`, `proxy.repeat`, `proxy.intercept`, `fuzzer.start`, `fuzzer.status`, `ai.sandbox`, `discovery.graphql`, `discovery.rest`, `plugin.list`, `plugin.install`, `plugin.remove`, `replay.save`, `replay.load`, `report.generate`.

## **🗺️ Arquitectura del Sistema**

text

```
                         [ Tráfico Web / Aplicación Objetivo ]
                                       ▲
                                       │ (HTTP / HTTPS / WebSockets)
                                       ▼
                 ┌──────────────────────────────────────────┐
                 │          GhostCLI Core Engine            │ (Escrito en Go)
                 │   Proxy + Fuzzer + TUI (Bubble Tea)      │
                 └────┬───────────────┬────────────────┬────┘
                      │               │                │
                      ▼               ▼                ▼
         ┌──────────────────┐┌────────────────┐┌──────────────────────┐
         │  Plugin Runtime  ││   AI Sandbox   ││   Report Engine      │
         │   (Lua Sandbox)  ││ (Natural Lang) ││   (PDF / MD / JSON)  │
         └──────────────────┘└────────────────┘└──────────────────────┘
```

## **📁 Estructura de archivos**

text

```
ghostcli/
├── cmd/ghostcli/main.go
├── internal/
│   ├── proxy/       # Proxy HTTP/HTTPS + certificados
│   ├── tui/         # Interfaz de terminal (Bubble Tea)
│   │   ├── app.go
│   │   ├── views/   # proxy, repeater, intruder, discovery, onboarding, settings, help
│   │   ├── components/  # editor, highlight
│   │   ├── keymap.go
│   │   └── interceptor.go
│   ├── fuzzer/      # Motor de fuzzing local
│   ├── agent/       # Stream, MCP, API, AI Sandbox, Discovery, History
│   ├── plugin/      # Runtime Lua + marketplace
│   ├── discovery/   # GraphQL y REST
│   ├── replay/      # Session Replay
│   ├── routing/     # Tor, VPN
│   └── report/      # Generador de informes (PDF, MD, JSON)
├── plugins/         # Plugins Lua de ejemplo
├── docs/            # Documentación
├── test/            # Tests e2e y fixtures
└── ...
```

## **📚 Documentación**

- [Arquitectura](https://docs/architecture.md)
- [Plugin SDK](https://docs/plugin_sdk.md)
- [Integración MCP](https://docs/mcp_integration.md)
- [Referencia de la API](https://docs/api_reference.md)
- [Guía rápida](https://docs/quickstart.md)
- [Primer pentest](https://docs/first-pentest.md)
- [FAQ](https://docs/faq.md)
- [Solución de problemas](https://docs/troubleshooting.md)

## **🤝 Contribuir**

1. Fork el repositorio.
2. Crea una rama (`git checkout -b feature/nueva-funcionalidad`).
3. Haz commit (`git commit -am 'Añade nueva funcionalidad'`).
4. Push (`git push origin feature/nueva-funcionalidad`).
5. Abre un Pull Request.

## **📄 Licencia**

GhostCLI Community Edition es 100% gratis y open-source bajo la licencia MIT.