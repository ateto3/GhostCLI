-- CORS Analyzer – Checks for CORS misconfigurations.
local plugin = {
    name = "CORS Analyzer",
    version = "1.0.0",
    author = "GhostCLI Core",
    description = "Detects overly permissive CORS settings in responses"
}

function plugin.on_response(response)
    local acao = response.headers["Access-Control-Allow-Origin"] or response.headers["access-control-allow-origin"]
    if acao then
        if acao == "*" then
            ghostcli.alert("CORS: Access-Control-Allow-Origin is '*' – allows any origin")
        elseif acao == "null" then
            ghostcli.alert("CORS: Access-Control-Allow-Origin is 'null' – vulnerable to local attacks")
        end
        ghostcli.log("[CORS Analyzer] ACAO header: " .. acao)
    end

    local acac = response.headers["Access-Control-Allow-Credentials"] or response.headers["access-control-allow-credentials"]
    if acac and string.lower(acac) == "true" then
        if acao and (acao == "*" or acao == "null") then
            ghostcli.alert("CORS: Credentials allowed with wildcard origin – dangerous combination")
        end
    end
    return response
end

return plugin