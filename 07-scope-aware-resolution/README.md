# 07-scope-aware-resolution

Function-scoped symbols (params, local := vars) shadowing top-level

```bash
go mod tidy
go build -o kage-lsp .
./kage-lsp --version
```