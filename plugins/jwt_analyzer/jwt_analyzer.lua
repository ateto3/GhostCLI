-- JWT Analyzer – Decodes and analyzes JWT tokens in Authorization headers.
local plugin = {
    name = "JWT Analyzer",
    version = "1.0.0",
    author = "GhostCLI Core",
    description = "Decodes JWT tokens and checks for common misconfigurations"
}

function plugin.on_request(request)
    local auth = request.headers["Authorization"] or request.headers["authorization"]
    if auth and string.sub(auth, 1, 7) == "Bearer " then
        local token = string.sub(auth, 8)
        -- Decode payload (base64url)
        local parts = {}
        for part in string.gmatch(token, "[^.]+") do
            table.insert(parts, part)
        end
        if #parts >= 2 then
            local payload = parts[2]
            -- Add padding and decode
            payload = payload:gsub("-", "+"):gsub("_", "/")
            local padding = 4 - (#payload % 4)
            if padding ~= 4 then
                payload = payload .. string.rep("=", padding)
            end
            local decoded = ngx.decode_base64(payload)
            if decoded then
                ghostcli.log("[JWT Analyzer] Decoded JWT payload: " .. decoded)
                -- Check for common issues
                if string.find(decoded, '"alg":"none"') then
                    ghostcli.alert("JWT with alg=none detected!")
                end
                if string.find(decoded, '"HS256"') and not string.find(decoded, '"RS256"') then
                    ghostcli.log("[JWT Analyzer] Symmetric algorithm (HS256) – ensure secret is strong")
                end
            end
        end
    end
    return request
end

return plugin