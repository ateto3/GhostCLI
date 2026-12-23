# Troubleshooting

## GhostCLI doesn't start

- Ensure you have Go 1.22+ installed.
- Run `go build ./cmd/ghostcli` to check for compilation errors.
- Check `ghostcli.log` in the same directory for errors.

## No traffic appears in the TUI

- Verify browser proxy settings: HTTP proxy `localhost:8080`.
- Try `curl -x http://localhost:8080 http://neverssl.com`.
- Ensure no other process is using port 8080.
- Check if the filter is active (press `f` to toggle).

## AI Sandbox doesn't work

- Install Ollama: `curl -fsSL https://ollama.com/install.sh | sh`
- Start the service: `ollama serve`
- Download a model: `ollama pull mistral`
- Start GhostCLI with `--ai` flag.

## Plugins not loading

- Place `.lua` files in the `plugins/` directory.
- Check `ghostcli.log` for syntax errors.
- Refer to [Plugin SDK](plugin_sdk.md) for the correct API.

## Reports are empty

- Reports are only generated after an AI‑assisted audit completes.
- You can manually save findings with `:report` command.

## Still stuck?

Open an issue on [GitHub](https://github.com/ghostcli/ghostcli/issues).