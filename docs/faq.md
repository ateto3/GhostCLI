# Frequently Asked Questions

## How is GhostCLI different from Burp Suite?

GhostCLI runs entirely in the terminal, making it lightweight and scriptable. It also has native AI integration (MCP, AI Sandbox) and a Lua plugin system.

## Do I need to know coding to use GhostCLI?

No, the beginner mode and AI Sandbox make it accessible to everyone. You can describe attacks in plain English.

## Is GhostCLI free?

The Community Edition is free and open‑source (MIT).

## Can I use GhostCLI with Claude Code or other AI agents?

Yes, start GhostCLI with `--mcp` and register it in Claude Code. See [MCP Integration](mcp_integration.md).

## How do I create my own plugins?

Write Lua scripts following the [Plugin SDK](plugin_sdk.md) and place them in the `plugins/` folder or publish them with the command: 
`ghostcli plugin publish ./mi_plugin`

## My proxy doesn't intercept traffic. Help!

Check that your browser proxy settings point to `localhost:8080`. Also try an HTTP site like `http://example.com` to verify.
