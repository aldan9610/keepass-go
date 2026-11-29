# Build without the Wails CLI (sandbox without sudo/GTK-dev packages):
#
#   # Windows (pure cross-compile, no CGO):
#   CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath \
#     -ldflags="-s -w -H windowsgui" -o keepass-go-windows-amd64.exe .
#
#   # Linux (webkit2gtk-4.1 via build tag; needs GTK dev packages, or a local
#   # ~/gtkdev tree of extracted .deb files with PKG_CONFIG_PATH pointing at it):
#   PKG_CONFIG_PATH=$HOME/gtkdev/usr/lib/x86_64-linux-gnu/pkgconfig \
#   CGO_ENABLED=1 go build -tags "webkit2_41,production" -trimpath \
#     -ldflags="-extldflags=-Wl,-rpath-link,$HOME/gtkdev/usr/lib/x86_64-linux-gnu" \
#     -o keepass-go-linux-amd64 .
