# Troubleshooting Guide

## Build-Time Errors

| Issue | Solution |
|-------|----------|
| `X11/Xlib.h: No such file or directory` (Linux) | Install Linux headers: `sudo pacman -S base-devel libx11 libxcursor libxrandr libxinerama libxi mesa libxxf86vm` |
| `cannot use ... (type protocol_3_16.Handler) as protocol_3_17.Handler` | Ensure **all files** import `protocol_3_17` consistently |
| `undefined: max` or `undefined: min` | Built-in `min`/`max` require Go 1.21+. Ensure `go 1.23` in `go.mod` |

## Runtime & JSON-RPC Framing Errors

| Issue | Solution |
|-------|----------|
| `Content-Length` parse errors or immediate Neovim disconnect | LSP uses `os.Stdout` exclusively for JSON-RPC. Never call `fmt.Println` or pass `nil` to `commonlog.Configure`. Always use a file path: `logPath := "/tmp/kage-lsp.log"` |
| `ebiten.NewShader` panics in headless CI/containers | Wrap in `recover()` — see `compileKageSafe` in `analyzer.go`. Never call `ebiten.RunGame(...)`. |

## Neovim Attachment & Feature Issues

| Issue | Solution |
|-------|----------|
| Server doesn't start when opening `.kage` files | Run `:set filetype?` in Neovim. If empty, add `vim.filetype.add({ extension = { kage = "kage" } })` to `init.lua` |
| Checking logs when handler silently fails | Server logs: `tail -f /tmp/kage-lsp.log`. Neovim logs: `:LspLog` (set `vim.lsp.set_log_level("DEBUG")` for verbosity) |
| Semantic tokens or inlay hints not showing | Verify with `:lua print(vim.inspect(vim.lsp.get_clients()[1].server_capabilities))` that providers exist. For inlay hints, ensure `vim.lsp.inlay_hint.enable(true, { bufnr = 0 })` |

## Pre-Flight Verification Checklist

```bash
go mod tidy           # Sync deps
go vet ./...          # Static analysis
go test -v ./...      # Unit tests
go build -o kage-lsp . && ./kage-lsp --version
```

## Common Integration Pitfalls

- **Duplicate `kageHover` / `kageCompletion`**: Remove placeholder versions from `main.go` once moved to `builtins.go`
- **`protocol_3_17` field types**: `SemanticTokensOptions.Full` expects `any` (`true`), `InlayHint.Label` expects `any` (string)
- **Never write to `os.Stdout`**: Only the `--version` flag should print to stdout before `server.RunStdio()`
