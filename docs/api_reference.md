# 📡 Referencia de API JSON-RPC

## Introducción

GhostCLI expone una API JSON-RPC 2.0 para automatización y agentes de IA. Esta API está disponible a través de:
- **Stream stdout:** Usando el flag `--stream` (modo tubería)
- **Servidor HTTP:** Usando el flag `--api --api-port 9090` (modo servidor)
- **MCP Server:** Usando el flag `--mcp` (modo Claude Code, por stdio)

## Formato JSON-RPC

Todas las peticiones y respuestas siguen el estándar JSON-RPC 2.0.

### Petición
```json
{
    "jsonrpc": "2.0",
    "method": "proxy.list",
    "params": {
        "filter": "api.miapp.com",
        "limit": 20
    },
    "id": 1
}
```

### **Respuesta exitosa**

json

```
{
    "jsonrpc": "2.0",
    "result": {
        "requests": [
            {
                "id": "req_abc123",
                "method": "GET",
                "url": "https://api.miapp.com/users",
                "headers": {
                    "Authorization": "Bearer xxx"
                },
                "body": "",
                "timestamp": "2026-01-15T10:30:00Z"
            }
        ],
        "total": 1
    },
    "id": 1
}
```

### **Error**

json

```
{
    "jsonrpc": "2.0",
    "error": {
        "code": -32600,
        "message": "Invalid Request",
        "data": "Filter parameter is malformed"
    },
    "id": 1
}
```

## **Métodos Disponibles**

### **`proxy.list`**

Lista las peticiones interceptadas.

**Parámetros:**

| **Nombre** | **Tipo** | **Requerido** | **Descripción** |
| --- | --- | --- | --- |
| filter | string | No | Filtro por URL, método, o código de estado |
| limit | integer | No | Número máximo de resultados (default: 50, max: 500) |
| offset | integer | No | Offset para paginación |

### **`proxy.repeat`**

Reenvía una petición capturada.

**Parámetros:**

| **Nombre** | **Tipo** | **Requerido** | **Descripción** |
| --- | --- | --- | --- |
| id | string | Sí | ID de la petición a repetir |
| modifications | object | No | Modificaciones a aplicar |

**`modifications`:**

| **Nombre** | **Tipo** | **Descripción** |
| --- | --- | --- |
| method | string | Cambiar método HTTP |
| headers | object | Añadir o modificar cabeceras |
| body | string | Reemplazar el cuerpo |

### **`proxy.intercept`**

Controla el modo de interceptación.

**Parámetros:**

| **Nombre** | **Tipo** | **Requerido** | **Descripción** |
| --- | --- | --- | --- |
| enabled | boolean | Sí | Activar/desactivar |
| filter | string | No | Filtro para interceptar solo ciertas peticiones |

### **`fuzzer.start`**

Inicia una sesión de fuzzing.

**Parámetros:**

| **Nombre** | **Tipo** | **Requerido** | **Descripción** |
| --- | --- | --- | --- |
| request_id | string | Sí | ID de la petición base |
| payloads | array | Sí | Lista de payloads |
| positions | array | Sí | Posiciones (headers, body, URL) |
| mode | string | No | Modo: sniper, battering_ram, pitchfork, cluster_bomb |

### **`fuzzer.status`**

Obtiene el estado de una sesión de fuzzing.

**Parámetros:**

| **Nombre** | **Tipo** | **Requerido** | **Descripción** |
| --- | --- | --- | --- |
| session_id | string | Sí | ID de la sesión de fuzzing |

### **`ai.sandbox`**

Ejecuta un prompt en el AI Sandbox.

**Parámetros:**

| **Nombre** | **Tipo** | **Requerido** | **Descripción** |
| --- | --- | --- | --- |
| prompt | string | Sí | Instrucción en lenguaje natural |
| model | string | No | Modelo a usar (default: ollama/mistral) |
| request_id | string | No | ID de petición para contexto |

### **`discovery.graphql` y `discovery.rest`**

Ejecutan auto-discovery de esquemas GraphQL y endpoints REST.

### **`plugin.list`, `plugin.install`, `plugin.remove`**

Gestionan los plugins Lua.

### **`replay.save`, `replay.load`**

Guardan y cargan sesiones `.ghost`.

### **`report.generate`**

Genera un informe de auditoría.

**Parámetros:**

| **Nombre** | **Tipo** | **Requerido** | **Descripción** |
| --- | --- | --- | --- |
| format | string | Sí | "json", "markdown" o "pdf" |
| filename | string | No | Nombre del archivo (sin extensión) |

## **Códigos de Error**

| **Código** | **Mensaje** | **Descripción** |
| --- | --- | --- |
| -32700 | Parse Error | JSON inválido |
| -32600 | Invalid Request | La petición no es válida JSON-RPC |
| -32601 | Method Not Found | El método no existe |
| -32602 | Invalid Params | Parámetros inválidos |
| -32603 | Internal Error | Error interno del servidor |
| -32000 | Plugin Error | Error en un plugin |
| -32001 | Fuzzing Error | Error en el motor de fuzzing |
| -32002 | Feature Error | Función no disponible en Community Edition |

## **Uso con `-stream`**

Cuando se usa el flag `--stream`, GhostCLI vuelca eventos JSON-RPC por stdout, uno por línea:

bash

```
ghostcli --stream --filter-status 200 | python ai_analyzer.py
```

**Eventos de stream:**

| Evento | Descripción |
| --- | --- |
| proxy.onRequest | Nueva petición interceptada |
| proxy.onResponse | Nueva respuesta recibida |
| discovery.graphql | Esquema GraphQL descubierto |
| discovery.rest | Endpoint REST descubierto |
| ai.sandbox.result | Resultado del AI Sandbox |
| auto.pentest.progress | Progreso del pentest autónomo |
| auto.pentest.done | Pentest autónomo finalizado |
| browser.navigation | Navegación headless completada |
| browser.error | Error de navegación |
| har.import.done | Importación HAR completada |
| har.import.error | Error de importación HAR |
| har.export.done | Exportación HAR completada |
| har.export.error | Error de exportación HAR |
| session.diff.done | Diferencias entre sesiones calculadas |
| session.diff.error | Error al comparar sesiones |
| workspace.changed | Workspace cambiado |

## **Uso con `--api`**

Cuando se usa el flag `--api`, GhostCLI expone un servidor HTTP JSON-RPC:

bash

```
ghostcli --api --api-port 9090
```

**Endpoints HTTP:**

- `POST /rpc`: Endpoint JSON-RPC principal.
- `GET /health`: Health check.
- `GET /metrics`: Métricas de Prometheus.