-- Secret Finder – Scans responses for common API keys, tokens, and passwords.
local plugin = {
    name = "Secret Finder",
    version = "1.0.0",
    author = "GhostCLI Core",
    description = "Scans response bodies for leaked secrets (API keys, tokens, passwords)"
}

local patterns = {
    "-----BEGIN RSA PRIVATE KEY-----",
    "-----BEGIN DSA PRIVATE KEY-----",
    "-----BEGIN EC PRIVATE KEY-----",
    "-----BEGIN PGP PRIVATE KEY BLOCK-----",
    "AKIA[0-9A-Z]{16}",
    "sk-[a-zA-Z0-9]{32,}",
    "ghp_[a-zA-Z0-9]{36}",
    "xox[baprs]-[a-zA-Z0-9-]+",
    "password%22:%s*%22[^%22]+%22",
    "secret%22:%s*%22[^%22]+%22",
}

function plugin.on_response(response)
    local body = response.body or ""
    for _, pattern in ipairs(patterns) do
        if string.find(body, pattern) then
            ghostcli.alert("Possible secret found: " .. pattern)
            ghostcli.log("[Secret Finder] Pattern matched: " .. pattern)
        end
    end
    return response
end

return plugin