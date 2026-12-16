# 01-project-setup

Initialize Go module with ebiten/v2, glsp, commonlog dependencies

```bash
go mod tidy
go get github.com/hajimehoshi/ebiten/v2
go get github.com/tliron/glsp github.com/tliron/commonlog
```

Linux users need CGo headers:
```bash
sudo pacman -S base-devel libx11 libxcursor libxrandr libxinerama libxi mesa libxxf86vm
```