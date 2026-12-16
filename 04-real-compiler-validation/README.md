# 04-real-compiler-validation

Real Kage compiler diagnostics via `ebiten.NewShader()` with debouncing

```bash
go mod tidy
go build -o kage-lsp .
./kage-lsp --version
```

Linux requires X11/GL headers:
```bash
sudo pacman -S base-devel libx11 libxcursor libxrandr libxinerama libxi mesa libxxf86vm
```