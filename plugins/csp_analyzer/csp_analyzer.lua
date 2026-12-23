-- CSP Analyzer – Checks for Content-Security-Policy header and reports weaknesses.
local plugin = {
    name = "CSP Analyzer",
    version = "1.0.0",
    author = "GhostCLI Core",
    description = "Analyzes Content-Security-Policy headers for weaknesses and missing directives"
}

function plugin.on_response(response)
    local csp = response.headers["Content-Security-Policy"] or response.headers["content-security-policy"]
    if not csp then
        ghostcli.log("[CSP Analyzer] No CSP header found")
        return response
    end

    -- Check for unsafe-inline / unsafe-eval
    if string.find(csp, "'unsafe-inline'") then
        ghostcli.alert("CSP contains 'unsafe-inline' – weakens XSS protection")
    end
    if string.find(csp, "'unsafe-eval'") then
        ghostcli.alert("CSP contains 'unsafe-eval' – allows dynamic code execution")
    end

    -- Check for wildcard sources
    if string.find(csp, "default-src *") or string.find(csp, "script-src *") then
        ghostcli.alert("CSP uses wildcard (*) – too permissive")
    end

    ghostcli.log("[CSP Analyzer] CSP header found: " .. csp)
    return response
end

return plugin