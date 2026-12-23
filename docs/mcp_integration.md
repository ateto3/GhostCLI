# 🔌 Integración MCP con Claude Code

## ¿Qué es MCP?

Model Context Protocol (MCP) es un protocolo abierto desarrollado por Anthropic que permite a herramientas externas exponer sus capacidades a Claude de forma estandarizada. GhostCLI v2 implementa un servidor MCP que expone todas sus herramientas de pentesting para que Claude Code pueda interactuar con tráfico web en tiempo real.

## Requisitos Previos

- GhostCLI v2.0.0 o superior
- Claude Code (instalado vía npm: `npm install -g @anthropic-ai/claude-code`)

## Configuración Rápida

### 1. Iniciar GhostCLI en modo MCP

```bash
ghostcli --mcp
```

### **2. Registrar GhostCLI en Claude Code**

Edita el archivo de configuración de Claude Code (`~/.claude/config.json`):

json

```
{
    "mcp_servers": {
        "ghostcli": {
            "command": "ghostcli",
            "args": ["--mcp", "--port", "9090"],
            "env": {}
        }
    }
}
```

O regístralo desde la CLI de Claude Code:

bash

```
claude mcp add ghostcli --command "ghostcli --mcp"
```

### **3. Verificar la conexión**

bash

```
claude mcp list
```

Deberías ver `ghostcli` en la lista de servidores MCP registrados.

## **Herramientas Expuestas**

GhostCLI expone las siguientes herramientas a través de MCP:

### **`proxy.list`**

Lista todas las peticiones interceptadas.

**Parámetros:**

- `filter` (opcional): Filtro por URL, método o código de estado.
- `limit` (opcional): Número máximo de peticiones a devolver (default: 50).

**Ejemplo en Claude Code:**

text

```
> Usa el MCP de ghostcli para listar las últimas 10 peticiones interceptadas
```

### **`proxy.repeat`**

Reenvía una petición capturada al servidor.

**Parámetros:**

- `id` (requerido): ID de la petición a repetir.
- `modifications` (opcional): Modificaciones a aplicar (headers, body).

**Ejemplo en Claude Code:**

text

```
> Repite la petición #42 desde ghostcli pero cambia el header User-Agent a "Test"
```

### **`proxy.intercept`**

Activa o desactiva el modo de interceptación.

**Parámetros:**

- `enabled` (requerido): `true` para activar, `false` para desactivar.
- `filter` (opcional): Filtro para interceptar solo ciertas peticiones.

### **`fuzzer.start`**

Inicia una sesión de fuzzing.

**Parámetros:**

- `request_id` (requerido): ID de la petición base.
- `payloads` (requerido): Lista de payloads a probar.
- `positions` (requerido): Posiciones donde inyectar los payloads.

### **`fuzzer.status`**

Obtiene el estado de una sesión de fuzzing.

**Parámetros:**

- `session_id` (requerido): ID de la sesión de fuzzing.

### **`ai.sandbox`**

Ejecuta un prompt en el AI Sandbox de GhostCLI.

**Parámetros:**

- `prompt` (requerido): Instrucción en lenguaje natural.

### **`discovery.graphql` y `discovery.rest`**

Listan los esquemas GraphQL y endpoints REST descubiertos automáticamente.

### **`report.generate`**

Genera un informe de auditoría en el formato especificado.

**Parámetros:**

- `format` (requerido): `"json"`, `"markdown"` o `"pdf"`.

## **Ejemplos de Uso**

### **Ejemplo 1: Auditoría de un endpoint**

text

```
> Conecta con ghostcli y analiza el tráfico hacia https://api.ejemplo.com/login.
> Si encuentras peticiones con parámetros sospechosos, fuzzéalas con wordlists de SQLi.
```

Claude Code automatizará todo el proceso usando `proxy.list` para ver el tráfico, `proxy.repeat` para analizar peticiones, y `fuzzer.start` para ejecutar el ataque.

### **Ejemplo 2: Búsqueda de vulnerabilidades**

text

```
> Usa ghostcli para interceptar todo el tráfico hacia *.ejemplo.com.
> Para cada petición que contenga parámetros, ejecuta el AI Sandbox con: "¿Esta petición parece vulnerable a XSS?"
```

### **Ejemplo 3: Automatización completa**

text

```
> Inicia ghostcli en modo intercept para api.miapp.com.
> Para cada petición interceptada, repítela modificando los headers de seguridad (CORS, CSP).
> Si alguna respuesta no incluye headers de seguridad, regístralo como vulnerabilidad.
```

## **Arquitectura MCP**

text

```
┌─────────────────┐     MCP      ┌─────────────────┐
│   Claude Code   │◄────────────►│    GhostCLI     │
│   (Cliente MCP) │   JSON-RPC   │   (Servidor MCP) │
└─────────────────┘              └────────┬────────┘
                                          │
                                   ┌──────┴──────┐
                                   │  GhostCLI   │
                                   │  Core       │
                                   │  (Proxy,    │
                                   │   Fuzzer,   │
                                   │   AI)       │
                                   └─────────────┘
```

## **Solución de Problemas**

### **GhostCLI no aparece al ejecutar `claude mcp list`**

1. Verifica que GhostCLI esté corriendo: `ghostcli --mcp`
2. Verifica que el puerto 9090 esté libre: `lsof -i :9090`
3. Reinicia Claude Code después de registrar GhostCLI

### **Error de conexión**

1. Asegúrate de que GhostCLI y Claude Code estén en la misma máquina.
2. Si usas Docker, asegúrate de que los puertos estén expuestos.
3. Verifica que no haya un firewall bloqueando la conexión.

### **Las herramientas no responden**

1. Verifica que el proxy de GhostCLI esté capturando tráfico.
2. Asegúrate de que los IDs de petición sean correctos (usa `proxy.list` primero).
3. Revisa los logs de GhostCLI con `ghostcli --mcp --verbose`.