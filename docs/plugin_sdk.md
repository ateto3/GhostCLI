# 🧩 GhostCLI Plugin SDK

## Introducción

El sistema de plugins de GhostCLI permite extender las capacidades del proxy, fuzzer y TUI mediante scripts Lua. Los plugins pueden modificar peticiones y respuestas en tránsito, añadir nuevos payloads de fuzzing, o integrar GhostCLI con herramientas externas.

## Arquitectura de un Plugin

Un plugin de GhostCLI es un script Lua que sigue una estructura específica:

```lua
-- plugin.lua
local plugin = {
    name = "Mi Plugin",
    version = "1.0.0",
    author = "Tu Nombre",
    description = "Descripción breve del plugin"
}

-- Hook: se ejecuta cuando el proxy intercepta una petición
function plugin.on_request(request)
    -- Modificar la petición
    return request
end

-- Hook: se ejecuta cuando el proxy recibe una respuesta
function plugin.on_response(response)
    -- Analizar o modificar la respuesta
    return response
end

-- Registrar el plugin
return plugin
```

## **Hooks Disponibles**

### **`on_request(request)`**

Se ejecuta cuando el proxy intercepta una petición HTTP.

**Parámetro `request` (tabla):**

lua

```
{
    method = "GET",
    url = "https://example.com/api/users?id=1",
    headers = {
        ["User-Agent"] = "GhostCLI/2.0",
        ["Content-Type"] = "application/json"
    },
    body = '{"key": "value"}'
}
```

**Retorno:** La tabla `request` modificada, o `nil` para dejar pasar la petición sin cambios.

### **`on_response(response)`**

Se ejecuta cuando el proxy recibe una respuesta HTTP.

**Parámetro `response` (tabla):**

lua

```
{
    status_code = 200,
    headers = {
        ["Content-Type"] = "application/json"
    },
    body = '{"result": "success"}'
}
```

**Retorno:** La tabla `response` modificada, o `nil` para dejar pasar la respuesta sin cambios.

### **`on_fuzz(payload, context)`**

Se ejecuta durante el fuzzing para generar o modificar payloads.

**Parámetros:**

- `payload` (string): El payload actual.
- `context` (tabla): Información sobre la posición de fuzzing.

**Retorno:** El payload modificado.

### **`on_startup()`**

Se ejecuta cuando GhostCLI arranca. Útil para inicializar configuraciones.

### **`on_shutdown()`**

Se ejecuta cuando GhostCLI se cierra. Útil para limpiar recursos.

## **API del Plugin**

GhostCLI expone las siguientes funciones a los plugins:

### **`ghostcli.log(mensaje)`**

Escribe un mensaje en el log de GhostCLI.

### **`ghostcli.alert(mensaje)`**

Muestra una alerta en la TUI.

### **`ghostcli.send_to_repeater(request)`**

Envía una petición al panel de Repeater.

### **`ghostcli.add_wordlist(nombre, palabras)`**

Añade una wordlist personalizada al fuzzer.

### **`ghostcli.http_request(metodo, url, headers, body)`**

Realiza una petición HTTP desde el plugin (limitada a 10 peticiones/segundo).

## **Ejemplo: Plugin de Detección de SQLi**

lua

```
local plugin = {
    name = "SQLi Detector",
    version = "1.0.0",
    author = "GhostCLI Community",
    description = "Detecta posibles inyecciones SQL en respuestas"
}

local sqli_patterns = {
    "SQL syntax",
    "mysql_fetch",
    "ORA-",
    "PostgreSQL",
    "SQLite3"
}

function plugin.on_response(response)
    for _, pattern in ipairs(sqli_patterns) do
        if string.find(response.body, pattern) then
            ghostcli.alert("Posible SQLi detectada en " .. response.url)
            ghostcli.log("SQLi pattern encontrado: " .. pattern)
        end
    end
    return response
end

return plugin
```

## **Ejemplo: Plugin de Alerta a Slack**

lua

```
local plugin = {
    name = "Slack Alerter",
    version = "1.0.0",
    author = "GhostCLI Community",
    description = "Envía alertas a Slack cuando se detectan vulnerabilidades"
}

local webhook_url = "https://hooks.slack.com/services/TU/WEBHOOK/URL"

function plugin.on_response(response)
    if response.status_code == 500 then
        local payload = {
            text = "Error 500 detectado en " .. response.url
        }
        ghostcli.http_request("POST", webhook_url, {
            ["Content-Type"] = "application/json"
        }, json.encode(payload))
    end
    return response
end

return plugin
```

## **Instalación de Plugins**

### **Desde el Marketplace**

bash

```
ghostcli plugin install <nombre-del-plugin>
```

### **Desde archivo local**

bash

```
ghostcli plugin install --local ./mi-plugin.lua
```

### **Listar plugins instalados**

bash

```
ghostcli plugin list
```

### **Desinstalar un plugin**

bash

```
ghostcli plugin remove <nombre-del-plugin>
```

## **Publicar en el Marketplace**

1. Crea una carpeta con el nombre de tu plugin.
2. Dentro, crea un archivo `plugin.json` con los metadatos y un campo `main` que apunte a tu archivo `.lua`.
3. Publica desde la CLI:

bash

```
ghostcli plugin publish ./mi_plugin
```

O sube manualmente la carpeta al repositorio [ghostcli/plugins](https://github.com/ghostcli/plugins).

## **Limitaciones del Sandbox**

- Sin acceso al sistema de archivos (excepto lectura de wordlists añadidas)
- Sin ejecución de comandos del sistema
- Límite de 10 peticiones HTTP/segundo
- Memoria máxima: 10MB por plugin
- Timeout de ejecución: 5 segundos por hook