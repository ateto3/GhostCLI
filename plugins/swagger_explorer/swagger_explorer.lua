-- Swagger Explorer – Detects OpenAPI/Swagger endpoints and suggests scanning them.
local plugin = {
    name = "Swagger Explorer",
    version = "1.0.0",
    author = "GhostCLI Core",
    description = "Detects Swagger/OpenAPI documentation endpoints in responses"
}

local swagger_paths = {
    "/swagger.json",
    "/swagger/v1/swagger.json",
    "/api-docs",
    "/v2/api-docs",
    "/v3/api-docs",
    "/openapi.json",
}

function plugin.on_response(response)
    local url = response.url or ""
    for _, path in ipairs(swagger_paths) do
        if string.find(url, path) or string.find(response.body or "", '"swagger"') then
            ghostcli.alert("Swagger/OpenAPI detected at " .. url)
            ghostcli.log("[Swagger Explorer] Found API documentation")
            break
        end
    end
    return response
end

return plugin