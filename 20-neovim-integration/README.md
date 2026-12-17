# 20-neovim-integration

Complete **LazyVim** configuration for the Kage LSP with inlay hints, folding, document highlights, and syntax highlighting.

## Prerequisites

- Neovim ≥ 0.11 (for `vim.lsp.enable` API)
- LazyVim
- Go ≥ 1.21 (to build the LSP)
- Treesitter with Go parser (`:TSInstall go`)

## Build the LSP

```bash
cd 20-neovim-integration
go mod tidy
go build -o kage-lsp .
```

Install the binary somewhere in your `$PATH`:

```bash
cp kage-lsp ~/.local/bin/   # or /usr/local/bin, etc.
```

Verify:

```bash
kage-lsp --version
# kage-lsp 0.1.0
```

## LazyVim Setup

Create `~/.config/nvim/lua/plugins/kage-lsp.lua`:

```lua
return {
  dir = "/home/schmidh/Gitrepos/Go-LSP-Tutorial-for-Kage-Shaders/20-neovim-integration",
  ft = "kage",
  config = function()
    -- Reuse Go Treesitter grammar for Kage syntax highlighting
    vim.treesitter.language.register("go", "kage")

    -- Enable the language server (Neovim 0.11+)
    vim.lsp.enable("kage_lsp")
  end,
}
```

Restart Neovim (`:restart`) and open a `.kage` file.

## Manual Setup (without LazyVim plugin spec)

If you prefer not to use a plugin spec, add this to your `init.lua` or `lsp.lua`:

```lua
-- Filetype detection
vim.filetype.add({ extension = { kage = "kage" } })

-- Syntax highlighting via Go treesitter
vim.treesitter.language.register("go", "kage")

-- LSP configuration
vim.lsp.config("kage_lsp", {
  cmd = { "kage-lsp" },
  filetypes = { "kage" },
  root_markers = { "go.mod", ".git" },
})
vim.lsp.enable("kage_lsp")
```

## Features

| Capability | Method | Keybinding (LazyVim defaults) |
|------------|--------|-------------------------------|
| Diagnostics | `textDocument/publishDiagnostics` | Auto (sign column, virtual text) |
| Hover | `textDocument/hover` | `K` |
| Completion | `textDocument/completion` | `<C-Space>` / auto (trigger: `.`) |
| Go to Definition | `textDocument/definition` | `gd` |
| Document Symbols | `textDocument/documentSymbol` | `<leader>ss` |
| Formatting | `textDocument/formatting` | `<leader>cf` / `=` |
| Rename | `textDocument/rename` | `<leader>cr` |
| Prepare Rename | `textDocument/prepareRename` | Auto |
| Inlay Hints | `textDocument/inlayHint` | Auto-enabled on attach |
| Folding | `textDocument/foldingRange` | `zc`/`zo` (LSP-powered) |
| Document Highlight | `textDocument/documentHighlight` | Auto on `CursorHold` |

## Included Enhancements

The plugin spec automatically enables on `LspAttach`:

- **Inlay hints** — type hints, parameter names
- **LSP-powered folding** — `foldmethod=expr` with `vim.lsp.foldexpr()`
- **Document highlights** — references under cursor highlighted on `CursorHold`

## Troubleshooting

### LSP not starting
```vim
:LspInfo
```
Check that `kage_lsp` appears with `cmd = { "kage-lsp" }` and the binary is in PATH.

### No syntax highlighting
```vim
:TSInstall go
:TSEnable highlight
```
Kage reuses the Go Treesitter grammar.

### Inlay hints not showing
```vim
:lua vim.lsp.inlay_hint.enable(true)
```
Or check `:LspInfo` → capabilities → `inlayHintProvider`.

### Logs
The LSP writes to `/tmp/kage-lsp.log`:

```bash
tail -f /tmp/kage-lsp.log
```

## Project Structure

```
20-neovim-integration/
├── main.go           # LSP server entry point
├── analyzer.go       # Kage analysis & diagnostics
├── builtins.go       # Built-in types & functions
├── completion.go     # Completion provider
├── formatting.go     # Formatting handler
├── hover.go          # Hover provider
├── inference.go      # Type inference
├── rename.go         # Rename/refactor
├── symbols.go        # Document symbols
├── init.lua          # LazyVim plugin spec (this directory)
├── go.mod / go.sum   # Go dependencies
└── README.md         # This file
```

## Testing Individual Tutorial Steps (01–17)

Each tutorial step directory (01-project-setup through 17-folding-ranges) contains an `init.lua` for LazyVim, allowing you to test that specific feature increment.

### Pattern

Each step has this `init.lua`:

```lua
-- 03-doc-sync-diagnostics/init.lua
return {
  dir = "/home/schmidh/Gitrepos/Go-LSP-Tutorial-for-Kage-Shaders/03-doc-sync-diagnostics",
  ft = "kage",
  config = function()
    vim.treesitter.language.register("go", "kage")
    vim.lsp.enable("kage_lsp")
  end,
}
```

### To test a specific step:

1. **Build that step's binary:**
   ```bash
   cd 03-doc-sync-diagnostics
   go mod tidy
   go build -o kage-lsp .
   ./kage-lsp --version      # verify it builds correctly
   cp kage-lsp ~/.local/bin/ # or wherever your PATH includes
   ```

2. **Point LazyVim to that step's directory:**
   ```lua
   -- ~/.config/nvim/lua/plugins/kage-lsp.lua
   return {
     dir = "/home/schmidh/Gitrepos/Go-LSP-Tutorial-for-Kage-Shaders/03-doc-sync-diagnostics",
     ft = "kage",
     config = function()
       vim.treesitter.language.register("go", "kage")
       vim.lsp.enable("kage_lsp")
     end,
   }
   ```

3. **Restart Neovim** (`:restart`) and open a `.kage` file.

### Available steps

| Step | Directory | Feature |
|------|-----------|---------|
| 01 | `01-project-setup` | Minimal server skeleton |
| 02 | `02-minimal-server` | Basic LSP loop |
| 03 | `03-doc-sync-diagnostics` | Document sync + diagnostics |
| 04 | `04-real-compiler-validation` | Real compiler validation |
| 05 | `05-hover-completion-snippets` | Hover + completion + snippets |
| 06 | `06-goto-definition-doc-symbols` | Go to definition + document symbols |
| 07 | `07-scope-aware-resolution` | Scope-aware symbol resolution |
| 08 | `08-type-inference` | Type inference |
| 09 | `09-code-formatting` | Code formatting |
| 10 | `10-rename-symbol` | Symbol rename |
| 11 | `11-find-references` | Find references |
| 12 | `12-code-actions` | Code actions |
| 13 | `13-signature-help` | Signature help |
| 14 | `14-semantic-tokens` | Semantic tokens |
| 15 | `15-inlay-hints` | Inlay hints |
| 16 | `16-document-highlight` | Document highlight |
| 17 | `17-folding-ranges` | Folding ranges |

> **Note:** Steps 01–17 are incremental — each adds one feature but lacks later ones. For a fully-featured LSP, use **20-neovim-integration** or **21-complete-project**.

## License

Part of the Go-LSP-Tutorial-for-Kage-Shaders series.