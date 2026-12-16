# 15-inlay-hints

Inline `: type` hints for `:=` variables (stubbed, needs LSP 3.17)

```bash
go mod tidy
go build -o kage-lsp .
./kage-lsp --version
```

## ⚠️ Known Limitation

**Inlay hints will NOT work with the current setup.**

| Component | Version | Supports Inlay Hints |
|-----------|---------|---------------------|
| LSP Specification | 3.16 | ❌ No |
| LSP Specification | 3.17 | ✅ Yes (added in 3.17) |
| `glsp` library | v0.2.2 | ❌ Only has `protocol_3_16` |

The code exists (`inlayhints.go` with `kageInlayHint` handler) but uses `protocol_3_16` types which don't have `InlayHint` structures. The handler registration exists but the protocol types don't exist.

### To Enable Inlay Hints

```bash
# Upgrade glsp to a version supporting 3.17
go get github.com/tliron/glsp@latest  # v0.3.0+ or similar

# Change all imports:
# protocol "github.com/tliron/glsp/protocol_3_16"
# → protocol "github.com/tliron/glsp/protocol_3_17"

# Add handler registration in main.go:
TextDocumentInlayHint: kageInlayHint,
```

### Why It's Not Enabled by Default

- Kage is strongly typed (like Go) — explicit types are common
- Hover + signature help already show types
- Upgrading `glsp` may introduce breaking changes
- Current 3.16 setup is stable and covers all core features

**Recommendation**: Keep 3.16 for now. Upgrade to 3.17 only when you specifically need inlay hints.
