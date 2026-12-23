## **2. Start GhostCLI in beginner mode**

bash

```
./ghostcli --lazy --beginner
```

The interactive tutorial will guide you through the interface.

## **3. Configure your browser**

Set your browser's proxy to `localhost` port `8080`.

**Firefox:** Preferences → Network Settings → Manual proxy configuration → HTTP Proxy: `localhost`, Port: `8080`.

**Chrome:** Start Chrome with `--proxy-server=http://localhost:8080`.

## **4. Browse any website**

All HTTP traffic will appear in the GhostCLI terminal.

## **5. Select a request and edit it**

Press `↓` to highlight a request, then `r` to open the Repeater.

## **6. Modify and resend**

Change a parameter, press `Tab` to navigate, and `Ctrl+S` to send.

## **7. Use the AI Sandbox (optional)**

Press `:` to enter command mode, then type `:ai "test for XSS"` and press Enter.

The AI will execute an attack plan and explain every step.

## **8. Generate a report**

After an AI‑assisted audit, a report is automatically saved in `~/.ghostcli/reports/`.

## **Next steps**

- Read the [Architecture Overview](architecture.md)
- Try the [First Pentest Tutorial](first-pentest.md)
- Check [FAQ](faq.md) for common questions