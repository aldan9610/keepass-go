#!/bin/bash
# Compila WebKitGTK 2.54.4 desde fuente (nativo jammy) con:
#   USE_AVIF=ON (libavif 1.3.0 de 10-codecs), USE_JPEGXL=ON (libjxl 0.11.2),
#   USE_WOFF2=ON (woff2 1.0.2), video/audio/WebRTC vía GStreamer 1.20 del sistema.
# Instala en /tmp/stage con el layout del deb webview:
#   libs:    /usr/lib/keepass-go/webview/lib
#   helpers: /usr/lib/keepass-go/webview/libexec/webkit2gtk-4.1
#   recursos:/usr/share/webkitgtk-4.1
set -euo pipefail

WK_VERSION=2.54.4
WK_SHA256=de57254e61b024d60f2a17455c7bcee50722a118f2b623afa0ad42ad1d2c0b6d
STAGE=/tmp/stage
SRC=/tmp/webkit
JOBS="$(nproc)"

export CC=gcc-12
export CXX=g++-12
export PKG_CONFIG_PATH="$STAGE/lib/keepass-go/webview/lib/pkgconfig:$STAGE/usr/lib/x86_64-linux-gnu/pkgconfig:/usr/lib/x86_64-linux-gnu/pkgconfig:/usr/share/pkgconfig:/usr/lib/pkgconfig"

mkdir -p "$SRC" "$STAGE"
cd "$SRC"

echo "=== descarga webkitgtk-$WK_VERSION ==="
if [ ! -f wk.tar.xz ]; then
  curl -sL --retry 3 -o wk.tar.xz "https://webkitgtk.org/releases/webkitgtk-$WK_VERSION.tar.xz"
fi
echo "$WK_SHA256  wk.tar.xz" | sha256sum -c -

echo "=== extracción ==="
[ -d "webkitgtk-$WK_VERSION" ] || tar xJf wk.tar.xz
cd "webkitgtk-$WK_VERSION"

echo "=== configure ==="
cmake -B build -G Ninja \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX=/usr \
  -DCMAKE_INSTALL_LIBDIR=/usr/lib/keepass-go/webview/lib \
  -DCMAKE_INSTALL_LIBEXECDIR=/usr/lib/keepass-go/webview/libexec \
  -DCMAKE_INSTALL_RPATH=/usr/lib/keepass-go/webview/lib \
  -DCMAKE_INSTALL_RPATH_USE_LINK_PATH=OFF \
  -DENABLE_GAMEPAD=OFF \
  -DENABLE_MINIBROWSER=OFF \
  -DENABLE_WEBDRIVER=OFF \
  -DENABLE_SPEECH_SYNTHESIS=OFF \
  -DENABLE_DOCUMENTATION=OFF \
  -DENABLE_INTROSPECTION=OFF \
  -DENABLE_BUBBLEWRAP_SANDBOX=ON \
  -DUSE_GTK4=OFF \
  -DUSE_AVIF=ON \
  -DUSE_JPEGXL=ON \
  -DUSE_WOFF2=ON \
  -DPORT=GTK

echo "=== resumen de opciones detectadas ==="
grep -E "USE_AVIF|USE_JPEGXL|USE_WOFF2|ENABLE_VIDEO|ENABLE_WEB_AUDIO|USE_GSTREAMER_WEBRTC" build/CMakeCache.txt | head -8

echo "=== build (-j$JOBS) — 1.5-2.5 h ==="
ninja -C build -j"$JOBS"

echo "=== install en stage ==="
DESTDIR="$STAGE" ninja -C build install

echo "=== verificación del stage ==="
test -f "$STAGE/usr/lib/keepass-go/webview/lib/libwebkit2gtk-4.1.so.0" && echo "libwebkit2gtk-4.1 ✓"
test -f "$STAGE/usr/lib/keepass-go/webview/lib/libjavascriptcoregtk-4.1.so.0" && echo "libjavascriptcoregtk-4.1 ✓"
ls "$STAGE/usr/lib/keepass-go/webview/libexec/webkit2gtk-4.1/" | head -5
test -d "$STAGE/usr/share/webkitgtk-4.1" && echo "recursos ✓"
echo WEBKIT-DONE
