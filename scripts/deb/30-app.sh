#!/bin/bash
# Compila la aplicación keepass-go (binario glibc 2.35 nativo jammy).
# El frontend se reconstruye aquí (dist/ no está en git).
# pkg-config usa el WebKitGTK del stage (nuestro build) para enlazar contra
# el SONAME libwebkit2gtk-4.1.so.0; en runtime la resolverá:
#   1) /usr/lib/keepass-go/webview/lib  (deb webview, si está instalado)
#   2) /usr/lib/x86_64-linux-gnu        (webkit del sistema)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
STAGE=/tmp/stage
OUT=/tmp/artifacts
mkdir -p "$OUT"

export CC=gcc-12
export CXX=g++-12
export PATH="$PATH"

# --- frontend ---
cd "$ROOT/frontend"
npm ci --no-audit --no-fund
npm run build
test -f dist/index.html && echo "frontend dist ✓"

# --- pkg-config: apuntar las pc del webkit del stage al árbol de stage ---
WK_PC="$STAGE/usr/lib/keepass-go/webview/lib/pkgconfig"
sed -i 's|^prefix=/usr$|prefix=/tmp/stage|; s|^prefix = /usr$|prefix = /tmp/stage|; s|/usr/lib/keepass-go|/tmp/stage/usr/lib/keepass-go|g' \
  "$WK_PC"/*.pc
ls "$WK_PC"/*.pc
export PKG_CONFIG_PATH="$WK_PC:/usr/lib/x86_64-linux-gnu/pkgconfig:/usr/share/pkgconfig:/usr/lib/pkgconfig"

# --- backend ---
cd "$ROOT"
export CGO_ENABLED=1
export GOFLAGS=-mod=vendor
GOPROXY=off go build -tags "webkit2_41 production" -trimpath \
  -ldflags="-s -w -extldflags=-Wl,-rpath,/usr/lib/keepass-go/webview/lib -extldflags=-Wl,-rpath,/usr/lib/keepass-go/lib" \
  -o "$OUT/keepass-go.real" .

echo "--- verify ---"
file "$OUT/keepass-go.real"
objdump -T "$OUT/keepass-go.real" 2>/dev/null | grep -oE "GLIBC_2\.[0-9]+" | sort -Vu | tail -1
readelf -d "$OUT/keepass-go.real" | grep NEEDED | head -10
echo APP-DONE
