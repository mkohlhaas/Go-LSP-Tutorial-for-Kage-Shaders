# Debugging Editor ↔ LSP Communication

This guide shows how to inspect communication between your editor (Neovim/LazyVim) and `kage-lsp` in this tutorial repo.

`kage-lsp` uses stdio for LSP JSON-RPC (`server.RunStdio()`), so:
- **stdout** = protocol messages (JSON-RPC)
- **stderr/log file** = diagnostics/logging (must not pollute stdout)

## 1) Neovim LSP client log (easiest)

This shows Neovim's client-side LSP activity (requests, responses, errors).

Add this before enabling/attaching `kage_lsp`:

```lua
vim.lsp.set_log_level(vim.log.levels.DEBUG) -- use TRACE for more detail
```

Then in Neovim:

- `:LspInfo` - confirm `kage_lsp` is attached (standard Neovim)
- `:LspLog` - open the Neovim LSP log (standard Neovim)
- `:lua vim.print(vim.lsp.get_log_path())` - print the log file path
- `:lua vim.lsp.set_log_level(vim.log.levels.DEBUG)` - enable debug logging at runtime
- `:e ~/.local/state/nvim/logs/lsp.log` - open the LSP log file directly

### LazyVim equivalents

If using LazyVim, the standard `:LspInfo` and `:LspLog` don't exist. Use:

- `:checkhealth lsp` - shows attached LSP clients and their status
- `:lua print(vim.inspect(vim.lsp.get_clients({ name = "kage_lsp" })))` - check if kage_lsp is attached
- `:LspRestart` - restart LSP servers (works in LazyVim via nvim-lspconfig)
- `:e ~/.local/state/nvim/logs/lsp.log` - open the LSP log file directly
- `:lua vim.lsp.set_log_level(vim.log.levels.DEBUG)` - enable debug logging at runtime

This is usually the fastest way to confirm what Neovim is sending/receiving.

## 2) `kage-lsp` server log (`/tmp/kage-lsp.log`)

The tutorial server configures server logging to `/tmp/kage-lsp.log` (see `21-complete-project/main.go`).

Watch it while using the editor:

```bash
tail -f /tmp/kage-lsp.log
```

Notes:

- This is the server's own log, not a full JSON-RPC wire capture.
- It is useful for handler/debug errors.
- Do **not** write logs to stdout. Stdout is reserved for LSP JSON-RPC messages.
- See also `24-troubleshooting/TROUBLESHOOTING.md`.

## 3) Capture exact JSON-RPC messages (editor <-> LSP wire traffic)

To see the actual protocol messages, wrap the `kage-lsp` binary with a script that tees stdin/stdout to files.

### Wrapper script

Create a script (for example `kage-lsp-trace.sh`):

```bash
#!/usr/bin/env bash
set -eu

IN_LOG="/tmp/kage-lsp.editor-to-server.log"
OUT_LOG="/tmp/kage-lsp.server-to-editor.log"

: > "$IN_LOG"
: > "$OUT_LOG"

# stdin: editor -> server
# stdout: server -> editor
tee -a "$IN_LOG" | /absolute/path/to/kage-lsp "$@" | tee -a "$OUT_LOG"
```

Make it executable:

```bash
chmod +x /absolute/path/to/kage-lsp-trace.sh
```

### Point Neovim/LazyVim to the wrapper

Use the wrapper as the LSP command:

```lua
vim.filetype.add({ extension = { kage = "kage" } })
vim.treesitter.language.register("go", "kage")

vim.lsp.config("kage_lsp", {
  cmd = { "/absolute/path/to/kage-lsp-trace.sh" }, -- wrapper instead of binary
  filetypes = { "kage" },
  root_markers = { "go.mod", ".git" },
})

vim.lsp.enable("kage_lsp")
```

Then watch the traffic:

```bash
tail -f /tmp/kage-lsp.editor-to-server.log
tail -f /tmp/kage-lsp.server-to-editor.log
```

You will see raw LSP JSON-RPC frames (`Content-Length` headers + JSON payloads), such as:

- `initialize`
- `initialized`
- `textDocument/didOpen`
- `textDocument/didChange`
- `textDocument/hover`
- `textDocument/completion`
- `textDocument/publishDiagnostics` (server notification)

## Testing a specific tutorial step

You can point the wrapper (or Neovim config) at a binary built from any step to observe how behavior changes.

Example (step 11):

```bash
cd 11-find-references
go mod tidy
go build -o kage-lsp .
```

Then set `cmd` to that step's binary or make the wrapper call that binary path.

This is useful for comparing protocol behavior across steps (e.g., step 02 vs step 11 vs step 21).

## Tips / Troubleshooting

- If attachment fails, check both `:LspLog` and `/tmp/kage-lsp.log`.
- Keep the wrapper pass-through only (no extra `echo`/prints to stdout).
- Use absolute paths in `cmd` to avoid PATH issues.
- If you change the step binary, restart the LSP client (`:LspRestart` in Neovim, if available) or reopen Neovim.
- For more project-specific issues, see `24-troubleshooting/TROUBLESHOOTING.md`.
