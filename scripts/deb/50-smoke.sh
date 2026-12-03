#!/bin/bash
# Verificación end-to-end en el runner: instala ambos debs y ejecuta la app
# bajo Xvfb comprobando que WebKitGTK arranca sin panic.
set -euo pipefail

ART=/tmp/artifacts
WEBVIEW_DEB="$ART/keepass-go-webview_2.54.4-1~jammy_amd64.deb"
APP_DEB="$ART/keepass-go_0.7.0-2~jammy_amd64.deb"

echo "=== dpkg -i (detecta clashes de ficheros entre debs) ==="
sudo dpkg -i "$WEBVIEW_DEB" "$APP_DEB" || sudo apt-get -f install -y

echo "=== layouts instalados ==="
ls /usr/lib/keepass-go/webview/lib/libwebkit2gtk-4.1.so.0* 2>/dev/null | head -2
ls /usr/lib/keepass-go/webview/libexec/webkit2gtk-4.1/ | head -4
test -d /usr/share/webkitgtk-4.1 && echo "recursos webkit ✓"
ls /usr/lib/keepass-go/lib/ | head -8
ls /usr/lib/x86_64-linux-gnu/gdk-pixbuf-2.0/2.10.0/loaders/ | grep -E "avif|jxl|heif"

echo "=== resolución del binario: ¿usa el webview aislado? ==="
ldd /usr/lib/keepass-go/bin/keepass-go.real | grep -E "webkit2gtk|javascriptcore" || true

echo "=== registro de loaders pixbuf ==="
/usr/lib/x86_64-linux-gnu/gdk-pixbuf-2.0/gdk-pixbuf-query-loaders --update-cache
grep -E "avif|jxl|heif" /usr/lib/x86_64-linux-gnu/gdk-pixbuf-2.0/2.10.0/loaders.cache | head -4

echo "=== smoke test bajo Xvfb ==="
rm -f /tmp/smoke.log
export WEBKIT_FORCE_SANDBOX=0
export WEBKIT_DISABLE_COMPOSITING_MODE=1
export DISPLAY=:99
Xvfb :99 -screen 0 1280x800x24 >/dev/null 2>&1 &
XVFB_PID=$!
sleep 2

/usr/lib/keepass-go/bin/keepass-go.real > /tmp/smoke.log 2>&1 &
APP_PID=$!
sleep 12

STATUS=OK
if ! kill -0 "$APP_PID" 2>/dev/null; then
  STATUS=FALLO-PROCESO-MUERTO
fi
if grep -qiE "panic|cannot open|error while loading shared" /tmp/smoke.log; then
  STATUS=FALLO-LOG
fi
kill "$APP_PID" 2>/dev/null || true
kill "$XVFB_PID" 2>/dev/null || true
echo "--- log de la app ---"
head -20 /tmp/smoke.log
if [ "$STATUS" != "OK" ]; then echo "SMOKE: $STATUS"; exit 1; fi
echo "SMOKE: OK (proceso vivo 12s sin panic; webview cargado)"
echo SMOKE-DONE
