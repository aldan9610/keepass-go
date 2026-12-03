#!/bin/bash
# Empaqueta los dos .deb:
#   keepass-go-webview_2.54.4-1~jammy_amd64.deb  (WebKitGTK + codecs propios)
#   keepass-go_0.7.0-2~jammy_amd64.deb           (app + loaders pixbuf)
# Los Depends del webview se calculan con dpkg -S sobre el sistema jammy del
# runner, así que son exactos. Incluye gates: GLIBC <= 2.35 en todos los ELF.
set -euo pipefail

STAGE=/tmp/stage
ART=/tmp/artifacts
WKV_LIB=/usr/lib/keepass-go/webview/lib
APP_LIB=/usr/lib/keepass-go/lib
HERE="$(cd "$(dirname "$0")" && pwd)"

mkdir -p "$ART"

# ---------- helpers ----------
max_glibc() { objdump -T "$1" 2>/dev/null | grep -oE "GLIBC_2\.[0-9]+" | sort -Vu | tail -1; }

needed_of() { readelf -d "$1" 2>/dev/null | awk '/NEEDED/{sub(/\[|\]/,"",$NF); print $NF}'; }

package_for() { # package_for <libname> <bundle_dir>
  local name="$1" bundle="$2"
  [ -e "$bundle/$name" ] && return 0    # bundled por este deb -> no es dependencia
  local p
  p=$(ldconfig -p 2>/dev/null | awk -v n="$name" '$1==n && /x86-64/ {print $NF; exit}')
  [ -z "$p" ] && p=$(ldconfig -p 2>/dev/null | awk -v n="$name" '$1==n {print $NF; exit}')
  if [ -z "$p" ]; then echo "WARN: no se pudo resolver $name" >&2; return 0; fi
  dpkg -S "$p" 2>/dev/null | sed 's/:.*//; s/,.*//' | head -1
}

fix_arc4random() { # fix_arc4random <dir-con-libs>
  local dir="$1" found=0 f
  for f in "$dir"/*.so.*.*; do
    [ -f "$f" ] && [ ! -L "$f" ] || continue
    if nm -u "$f" 2>/dev/null | grep -q " arc4random$"; then found=1; break; fi
  done
  if [ "$found" = 1 ]; then
    echo "arc4random detectado -> compilando shim"
    gcc-12 -O2 -fPIC -shared "$HERE/arc4compat.c" -o "$dir/libarc4compat.so"
    local t
    for t in libhwy.so.1 libjxl.so.0.11 libjxl_cms.so.0.11 libjxl_threads.so.0.11 \
             libwebkit2gtk-4.1.so.0 libjavascriptcoregtk-4.1.so.0; do
      [ -f "$dir/$t" ] && patchelf --add-needed libarc4compat.so "$dir/$t" || true
    done
  fi
}

glibc_gate() { # glibc_gate <dir>
  local f m bad=0
  for f in "$1"/*.so* "$1"/libexec/webkit2gtk-4.1/* "$1"/bin/*; do
    [ -f "$f" ] && [ ! -L "$f" ] && file "$f" | grep -q ELF || continue
    m=$(max_glibc "$f")
    case "$m" in
      ""|GLIBC_2.2|GLIBC_2.2[0-9]|GLIBC_2.3[0-5]) ;;
      *) echo "FALLO: $(basename "$f") requiere $m (> 2.35)"; bad=1 ;;
    esac
  done
  [ "$bad" = 0 ] || exit 1
  echo "gate GLIBC <= 2.35 ✓ ($1)"
}

# ---------- 1. deb webview ----------
W=/tmp/pkg-webview
rm -rf "$W"
mkdir -p "$W/DEBIAN" "$W/usr/share"
cp -a "$STAGE/usr/lib/keepass-go" "$W/usr/lib/" 2>/dev/null || { mkdir -p "$W/usr/lib"; cp -a "$STAGE/usr/lib/keepass-go" "$W/usr/lib/"; }
cp -a "$STAGE/usr/share/webkitgtk-4.1" "$W/usr/share/"
fix_arc4random "$W$WKV_LIB"
# rpath correcto en todos los ELF del webview (por si cmake no lo aplicó)
for f in "$W$WKV_LIB"/*.so.*.* "$W"/usr/lib/keepass-go/webview/libexec/webkit2gtk-4.1/*; do
  [ -f "$f" ] && [ ! -L "$f" ] || continue
  patchelf --set-rpath "$WKV_LIB" "$f" 2>/dev/null || true
done

# Depends: mapeo exacto con dpkg -S (sistema jammy del runner)
deps=""
for f in "$W$WKV_LIB"/*.so.*.* "$W"/usr/lib/keepass-go/webview/libexec/webkit2gtk-4.1/*; do
  [ -f "$f" ] && [ ! -L "$f" ] && file "$f" | grep -q ELF || continue
  for n in $(needed_of "$f"); do
    p=$(package_for "$n" "$W$WKV_LIB")
    [ -n "$p" ] && deps="$deps $p"
  done
done
deps=$(echo $deps | tr ' ' '\n' | sort -u | tr '\n' ' ' | sed 's/ $//; s/ /, /g')
MEDIA_DEPS="gstreamer1.0-plugins-base, gstreamer1.0-plugins-good, gstreamer1.0-plugins-bad, gstreamer1.0-plugins-ugly, gstreamer1.0-libav, bubblewrap, libenchant-2-2"
deps=$(echo "$deps" | sed 's/\blibc6\b/libc6 (>= 2.35)/')
SIZE=$(du -sk "$W" | cut -f1)
cat > "$W/DEBIAN/control" <<EOF
Package: keepass-go-webview
Version: 2.54.4-1~jammy
Section: web
Priority: optional
Architecture: amd64
Installed-Size: $SIZE
Provides: keepass-go-webview (= 2.54.4)
Depends: $deps, $MEDIA_DEPS
Maintainer: Aldan9610 <aldan9610@users.noreply.github.com>
Homepage: https://github.com/aldan9610/keepass-go
Description: WebKitGTK 2.54.4 aislado para keepass-go (Ubuntu 22.04)
 WebKitGTK compilado desde fuente contra glibc 2.35 con decodificación
 interna de AVIF (libavif+dav1d 1.5.4), JPEG XL (libjxl 0.11.2), WebP y
 WOFF2, más vídeo/audio/WebRTC vía GStreamer 1.20 del sistema.
 .
 Se instala aislado en /usr/lib/keepass-go/webview (no interfiere con el
 libwebkit2gtk-4.1-0 del sistema). La aplicación keepass-go lo usará
 automáticamente si está instalado (el binario tiene rpath a este directorio).
EOF
dpkg-deb --root-owner-group --build "$W" "$ART/keepass-go-webview_2.54.4-1~jammy_amd64.deb"
glibc_gate "$W"
echo "webview deb ✓"

# ---------- 2. deb app ----------
A=/tmp/pkg-app
rm -rf "$A"
mkdir -p "$A/DEBIAN" "$A/usr/bin" "$A/usr/lib/keepass-go/bin" "$A/usr/lib/keepass-go/lib" \
         "$A/usr/lib/x86_64-linux-gnu/gdk-pixbuf-2.0/2.10.0/loaders" \
         "$A/usr/share/applications" "$A/usr/share/icons/hicolor/512x512/apps" \
         "$A/usr/share/doc/keepass-go"
install -m 755 "$ART/keepass-go.real" "$A/usr/lib/keepass-go/bin/keepass-go.real"
cat > "$A/usr/bin/keepass-go" <<'EOF'
#!/bin/sh
exec /usr/lib/keepass-go/bin/keepass-go.real "$@"
EOF
chmod 755 "$A/usr/bin/keepass-go"
# loaders pixbuf (avif/jxl) + libs de codecs que necesitan
install -m 644 /tmp/stage-loaders/*.so "$A/usr/lib/x86_64-linux-gnu/gdk-pixbuf-2.0/2.10.0/loaders/"
for l in libavif.so.16 libdav1d.so.7 libhwy.so.1 libjxl.so.0.11 libjxl_cms.so.0.11 libjxl_threads.so.0.11; do
  src=$(ls "$STAGE$WKV_LIB/$l" 2>/dev/null || ls "$STAGE$WKV_LIB/$l"* 2>/dev/null | head -1)
  [ -n "$src" ] && cp -aL "$src" "$A$APP_LIB/"
done
# rpaths: loaders -> lib de la app
for f in "$A$APP_LIB"/*.so* "$A"/usr/lib/x86_64-linux-gnu/gdk-pixbuf-2.0/2.10.0/loaders/*.so; do
  [ -f "$f" ] && [ ! -L "$f" ] || continue
  patchelf --set-rpath "$APP_LIB" "$f" 2>/dev/null || true
done
fix_arc4random "$A$APP_LIB"
cp "$HERE/icon_512.png" "$A/usr/share/icons/hicolor/512x512/apps/keepass-go.png"
cat > "$A/usr/share/applications/keepass-go.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=keepass-go
GenericName=Password Manager
Comment=KeePassXC-style password manager (KDBX 3.1/4.0/4.1)
Exec=keepass-go %U
Icon=keepass-go
Terminal=false
Categories=Utility;Security;
Keywords=password;vault;keepass;kdbx;
EOF
cp "$ROOT/LICENSE" "$A/usr/share/doc/keepass-go/copyright"
gzip -9n -c "$ROOT/README.md" > "$A/usr/share/doc/keepass-go/README.md.gz"
SIZE=$(du -sk "$A" | cut -f1)
cat > "$A/DEBIAN/control" <<EOF
Package: keepass-go
Version: 0.7.0-2~jammy
Section: utils
Priority: optional
Architecture: amd64
Installed-Size: $SIZE
Maintainer: Aldan9610 <aldan9610@users.noreply.github.com>
Depends: libc6 (>= 2.35), libgtk-3-0, libgdk-pixbuf-2.0-0, libgdk-pixbuf-2.0-bin, libglib2.0-0, heif-gdk-pixbuf, bubblewrap, shared-mime-info, libwebkit2gtk-4.1-0 | keepass-go-webview
Recommends: keepass-go-webview
Suggests: xdotool
Homepage: https://github.com/aldan9610/keepass-go
Description: KeePassXC-style password manager for KDBX 3.1/4.0/4.1 databases
 keepass-go is a clean-room reimplementation of a KeePassXC-style password
 manager built with Go + Wails v2 (WebKitGTK 4.1) and a Svelte 5 frontend.
 .
 Features: full KDBX 3.1/4.0/4.1 compatibility, entries/groups with history,
 recycle bin, attachments, custom icons, TOTP (all KeePassXC storage formats),
 KeePassXC-style search syntax, password generator with passphrases,
 Health/HIBP/Statistics reports, CSV import/export, Auto-Type (xdotool),
 duplicate entry, drag & drop, Spanish and English UI.
 .
 Bundles gdk-pixbuf image loaders for AVIF and JPEG XL (compiled from
 dav1d 1.5.4, libavif 1.3.0 and libjxl 0.11.2 against glibc 2.35) so GTK
 applications gain those image formats system-wide.
 .
 Recommends keepass-go-webview (WebKitGTK 2.54.4 compiled from source with
 AVIF/JPEG XL/woff2 in the web content decoder). Without it the system
 libwebkit2gtk-4.1-0 is used instead.
EOF
cat > "$A/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
QL=""
for c in /usr/lib/x86_64-linux-gnu/gdk-pixbuf-2.0/gdk-pixbuf-query-loaders \
         /usr/lib/x86_64-linux-gnu/gdk-pixbuf2/gdk-pixbuf-query-loaders; do
  [ -x "$c" ] && QL="$c" && break
done
if [ -n "$QL" ]; then "$QL" --update-cache >/dev/null 2>&1 || true; fi
if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database -q || true; fi
if command -v update-icon-caches >/dev/null 2>&1; then update-icon-caches -q /usr/share/icons/hicolor || true; fi
exit 0
EOF
chmod 755 "$A/DEBIAN/postinst"
dpkg-deb --root-owner-group --build "$A" "$ART/keepass-go_0.7.0-2~jammy_amd64.deb"
glibc_gate "$A"
echo "app deb ✓"

echo "=== resumen ==="
ls -la "$ART"
dpkg-deb --info "$ART/keepass-go-webview_2.54.4-1~jammy_amd64.deb" | sed -n '1,12p'
echo PACKAGE-DONE
