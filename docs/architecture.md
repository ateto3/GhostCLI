# 🏗️ Arquitectura de GhostCLI v2

## Visión General

GhostCLI v2 está diseñado como un ecosistema modular escrito en Go, con un núcleo de proxy HTTP/HTTPS + TUI interactiva, y módulos extensibles vía Lua y MCP. La arquitectura sigue el patrón de **Clean Architecture** con inyección de dependencias, facilitando el testing unitario y la extensibilidad.

## Diagrama de Componentes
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


## Componentes Principales

### 1. Proxy Engine (`internal/proxy/`)
**Responsabilidad:** Interceptar tráfico HTTP/HTTPS entre el cliente y el servidor objetivo.

- `proxy.go`: Núcleo del proxy. Maneja peticiones HTTP/1.1, HTTP/2, y CONNECT para HTTPS. Incluye túnel transparente y modo MITM con interceptación activable.
- `cert.go`: Generación dinámica de certificados CA raíz y certificados por dominio.
- `interceptor.go`: Interfaz para modificar peticiones y respuestas en tránsito. Expone hooks `OnRequest` y `OnResponse`.

**Flujo de una petición:**
1. Cliente envía petición al proxy (localhost:8080 por defecto).
2. Proxy evalúa si debe interceptar (según filtros configurados).
3. Si está en modo intercept, la petición se pausa y se muestra en la TUI.
4. El usuario (o el AI Sandbox) puede modificar la petición.
5. La petición se reenvía al servidor destino.
6. La respuesta se captura y, si está interceptada, se muestra antes de devolverla al cliente.
7. La respuesta se descomprime automáticamente (gzip, deflate) y se notifica a los interceptores.

### 2. TUI Engine (`internal/tui/`)
**Responsabilidad:** Interfaz de usuario interactiva en la terminal.

- `app.go`: Aplicación principal de Bubble Tea. Orquesta las vistas y maneja el ciclo de vida. Gestiona el onboarding, el sistema de configuración, y la integración con el AI Sandbox.
- `views/proxy_view.go`: Panel principal con tabla de tráfico en tiempo real, selección con ratón, scroll, filtro de ruido y sugerencias de seguridad.
- `views/repeater_view.go`: Panel para editar y reenviar peticiones individuales con campos para método, URL, cabeceras (añadir/eliminar) y cuerpo. Resaltado HTTP y scroll.
- `views/intruder_view.go`: Panel de configuración y ejecución de fuzzing con marcadores `§`.
- `views/discovery_view.go`: Panel de endpoints GraphQL y REST descubiertos automáticamente.
- `views/onboarding_view.go`: Tutorial interactivo de 8 pasos para nuevos usuarios.
- `views/settings_view.go`: Menú de configuración completo con navegación por teclado.
- `components/editor.go`: Editor inline con resaltado HTTP y cache para evitar parpadeo.
- `components/highlight.go`: Funciones de resaltado HTTP reutilizables.
- `keymap.go`: Mapa de atajos de teclado centralizado y personalizable.
- `interceptor.go`: Interceptor que conecta el proxy con la TUI y el historial.

**Atajos principales:**
| Tecla | Acción |
|-------|--------|
| `q` | Salir de GhostCLI |
| `r` | Enviar selección al Repeater |
| `i` | Activar/desactivar interceptación HTTPS |
| `f` | Activar/desactivar filtro de ruido |
| `d` | Abrir vista Discovery |
| `Ctrl+I` | Enviar al Intruder |
| `s` / `l` | Guardar / Cargar sesión |
| `:` | Entrar en modo comando (AI Sandbox, settings, tutorial) |
| `?` | Ayuda contextual de la vista actual |
| `w` | Explicación "WHY" del último paso del AI |

### 3. Fuzzer Engine (`internal/fuzzer/`)
**Responsabilidad:** Automatizar el envío de múltiples peticiones con payloads variables.

- `engine.go`: Orquestador del fuzzing. Gestiona la cola de peticiones y workers locales.
- `wordlist.go`: Carga y gestión de diccionarios.

**Modos de fuzzing:**
- **Sniper:** Prueba un payload en una sola posición.
- **Battering ram:** Prueba el mismo payload en múltiples posiciones.
- **Pitchfork:** Prueba múltiples payloads en paralelo.
- **Cluster bomb:** Prueba todas las combinaciones de payloads.

### 4. Agent Engine (`internal/agent/`)
**Responsabilidad:** Exponer GhostCLI como una API para agentes de IA.

- `stream.go`: Modo `--stream` que vuelca tráfico en JSON-RPC por stdout.
- `mcp_server.go`: Servidor MCP (Model Context Protocol) para Claude Code y otros agentes.
- `api_server.go`: Servidor HTTP JSON-RPC con endpoints `/rpc`, `/health` y `/metrics`.
- `sandbox.go`: Intérprete de lenguaje natural que traduce prompts a planes de ataque.
- `plan.go`: Estructuras de datos para los planes de ataque del AI.
- `discovery.go`: Interceptor que descubre GraphQL y REST automáticamente.
- `history.go`: Historial compartido entre TUI, MCP y API.
- `ollama.go`: Gestión de Ollama (inicio, verificación de modelos).

### 5. Plugin Runtime (`internal/plugin/`)
**Responsabilidad:** Permitir la extensión de GhostCLI mediante scripts Lua.

- `runtime.go`: Sandbox de ejecución de Lua con `gopher-lua`. Hooks: `on_request`, `on_response`, `on_fuzz`, `on_startup`, `on_shutdown`.
- `marketplace.go`: Cliente para buscar, instalar y publicar plugins en el marketplace de GitHub.

### 6. Módulos adicionales

- `internal/discovery/`: Auto-descubrimiento de esquemas GraphQL y endpoints REST.
- `internal/replay/`: Session Replay (guardar/cargar sesiones `.ghost`).
- `internal/routing/`: Enrutamiento a través de Tor y VPN.
- `internal/report/`: Generación de informes de auditoría en PDF, Markdown y JSON.
- `internal/rag/`: Recuperación de contexto desde bases de datos de CVEs.
- `internal/finetuning/`: Utilidades para fine-tuning de modelos propios.
- `internal/payloads/`: Biblioteca de payloads para fuzzing y pruebas.
- `internal/browser/`: Navegador headless para navegación automatizada en pentests.
- `internal/har/`: Importación y exportación de archivos HAR para interoperabilidad con otras herramientas.
- `internal/workspace/`: Gestión de workspaces para aislar sesiones y configuraciones.

## Decisiones de Diseño

### ¿Por qué Go?
- **Rendimiento:** Manejo eficiente de conexiones concurrentes (goroutines).
- **Binario único:** Sin dependencias externas.
- **Ecosistema:** Librerías maduras para proxy, TUI y criptografía.

### ¿Por qué Lua para plugins?
- **Ligero:** Runtime mínimo (~200KB).
- **Seguro:** Sandbox nativo con `gopher-lua`.
- **Familiar:** Sintaxis simple, curva de aprendizaje baja.

## Seguridad

- **Proxy:** Los certificados CA se generan localmente y nunca se comparten.
- **Plugins:** Sandbox estricto: sin acceso a sistema de archivos, red, ni ejecución de comandos.
- **AI Sandbox:** Los prompts se pueden procesar con LLMs locales (Ollama) para evitar enviar datos a terceros.

## Extensibilidad

GhostCLI está diseñado para ser extendido en múltiples niveles:
1. **Plugins Lua:** Para modificar comportamiento del proxy y fuzzer.
2. **AI Sandbox:** Para añadir nuevos tipos de ataques vía prompts.
3. **Marketplace:** Para distribuir extensiones a la comunidad.
4. **MCP Server:** Para integración con cualquier agente de IA compatible con MCP.