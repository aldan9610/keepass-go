#!/bin/bash
# Compila la pila de codecs (nativo jammy, glibc 2.35) e instala en /tmp/stage
# con el layout final del paquete webview:
#   libs:      /usr/lib/keepass-go/webview/lib
# Formato: dav1d -> libavif (decodificador AV1), highway -> libjxl (JPEG XL),
# woff2 (fuentes web WOFF2, sin -dev en jammy).
set -euo pipefail

SRC=/tmp/codecs/src
STAGE=/tmp/stage
WKV=/tmp/stage/usr/lib/keepass-go/webview/lib
export CC=gcc-12
export CXX=g++-12
export CFLAGS="-O2 -fPIC"
export CXXFLAGS="-O2 -fPIC"
SYSTEM_PC=/usr/lib/x86_64-linux-gnu/pkgconfig:/usr/share/pkgconfig:/usr/lib/pkgconfig
export PKG_CONFIG_PATH="$STAGE/lib/keepass-go/webview/lib/pkgconfig:$STAGE/usr/lib/x86_64-linux-gnu/pkgconfig:$SYSTEM_PC"

mkdir -p "$SRC" "$WKV"

fetch() { # fetch <url_primaria> <url_fallback> <dest>
  local dest="$3"
  for u in "$1" "$2"; do
    [ -z "$u" ] && continue
    if [ -s "$dest" ] && file "$dest" | grep -qE "gzip|xz|Zip|POSIX tar"; then return 0; fi
    curl -sL --retry 3 -o "$dest" "$u"
  done
  file "$dest" | grep -qE "gzip|xz|Zip|POSIX tar" || { echo "FETCH-FALLO: $dest"; exit 1; }
}

echo "=== dav1d 1.5.4 ==="
fetch "https://deb.debian.org/debian/pool/main/d/dav1d/dav1d_1.5.4.orig.tar.xz" \
      "https://github.com/videolan/dav1d/archive/refs/tags/1.5.4.tar.gz" "$SRC/dav1d.tar.xz"
[ -d "$SRC/dav1d-1.5.4" ] || tar xJf "$SRC/dav1d.tar.xz" -C "$SRC"
cd "$SRC/dav1d-1.5.4"
meson setup build -Dprefix=/tmp/stage -Dlibdir=lib/keepass-go/webview/lib \
  --default-library=shared -Denable_tools=false -Denable_tests=false \
  -Denable_examples=false --buildtype=release
ninja -C build -j"$(nproc)"
ninja -C build install

echo "=== libavif 1.3.0 ==="
fetch "https://deb.debian.org/debian/pool/main/liba/libavif/libavif_1.3.0.orig.tar.gz" \
      "https://github.com/AOMediaCodec/libavif/archive/refs/tags/v1.3.0.tar.gz" "$SRC/libavif.tar.gz"
[ -d "$SRC/libavif-1.3.0" ] || tar xzf "$SRC/libavif.tar.gz" -C "$SRC"
cd "$SRC/libavif-1.3.0"
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX=/tmp/stage -DCMAKE_INSTALL_LIBDIR=lib/keepass-go/webview/lib \
  -DAVIF_CODEC_DAV1D=ON -DAVIF_LIBYUV=OFF -DAVIF_LIBSHARPYUV=OFF \
  -DAVIF_BUILD_APPS=OFF -DAVIF_BUILD_TESTS=OFF -DAVIF_BUILD_GDK_PIXBUF=ON \
  -DAVIF_BUILD_MANPAGES=OFF
ninja -C build -j"$(nproc)"
ninja -C build install

echo "=== highway 1.2.0 ==="
fetch "https://deb.debian.org/debian/pool/main/h/highway/highway_1.2.0.orig.tar.gz" \
      "https://github.com/google/highway/archive/refs/tags/1.2.0.tar.gz" "$SRC/highway.tar.gz"
[ -d "$SRC/highway-1.2.0" ] || tar xzf "$SRC/highway.tar.gz" -C "$SRC"
cd "$SRC/highway-1.2.0"
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX=/tmp/stage -DCMAKE_INSTALL_LIBDIR=lib/keepass-go/webview/lib \
  -DHWY_ENABLE_TESTS=OFF -DHWY_ENABLE_EXAMPLES=OFF -DHWY_ENABLE_TOOLS=OFF \
  -DBUILD_SHARED_LIBS=ON
ninja -C build -j"$(nproc)"
ninja -C build install

echo "=== libjxl 0.11.2 ==="
fetch "https://deb.debian.org/debian/pool/main/j/jpeg-xl/jpeg-xl_0.11.2.orig.tar.gz" \
      "https://github.com/libjxl/libjxl/archive/refs/tags/v0.11.2.tar.gz" "$SRC/libjxl.tar.gz"
rm -rf "$SRC/libjxl-0.11.2"
tar xzf "$SRC/libjxl.tar.gz" -C "$SRC"
# el tarball de Debian deja third_party/ vacío: completar skcms
git clone -q --depth 1 https://skia.googlesource.com/skcms.git "$SRC/skcms" || \
  { [ -d "$SRC/skcms" ] || { echo "ERROR: no se pudo obtener skcms"; exit 1; }; }
rm -rf "$SRC/libjxl-0.11.2/third_party/skcms"
cp -a "$SRC/skcms" "$SRC/libjxl-0.11.2/third_party/skcms"
cd "$SRC/libjxl-0.11.2"
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX=/tmp/stage -DCMAKE_INSTALL_LIBDIR=lib/keepass-go/webview/lib \
  -DBUILD_TESTING=OFF -DJPEGXL_ENABLE_PLUGINS=ON -DJPEGXL_ENABLE_DEVTOOLS=OFF \
  -DJPEGXL_ENABLE_BENCHMARK=OFF -DJPEGXL_ENABLE_EXAMPLES=OFF -DJPEGXL_ENABLE_JNI=OFF \
  -DJPEGXL_ENABLE_MANPAGES=OFF -DJPEGXL_ENABLE_DOXYGEN=OFF -DJPEGXL_ENABLE_OPENEXR=OFF \
  -DJPEGXL_ENABLE_SJPEG=OFF -DJPEGXL_ENABLE_TOOLS=OFF
ninja -C build -j"$(nproc)"
ninja -C build install

echo "=== woff2 1.0.2 (brotli del sistema) ==="
fetch "https://deb.debian.org/debian/pool/main/w/woff2/woff2_1.0.2.orig.tar.gz" \
      "https://github.com/google/woff2/archive/refs/tags/v1.0.2.tar.gz" "$SRC/woff2.tar.gz"
rm -rf "$SRC/woff2-1.0.2"
tar xzf "$SRC/woff2.tar.gz" -C "$SRC"
cd "$SRC/woff2-1.0.2"
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX=/tmp/stage -DCMAKE_INSTALL_LIBDIR=lib/keepass-go/webview/lib \
  -DBUILD_SHARED_LIBS=ON
ninja -C build -j"$(nproc)"
ninja -C build install

echo "=== loaders gdk-pixbuf (nivel GTK para el deb de la app) ==="
LOADERS=/tmp/stage-loaders
mkdir -p "$LOADERS"
cp -a "$SRC/libavif-1.3.0/build/"gdk-pixbuf/*.so "$LOADERS/" 2>/dev/null || \
  find "$SRC/libavif-1.3.0/build" -path "*gdk-pixbuf*" -name "*.so" -exec cp -a {} "$LOADERS/" \;
find "$SRC/libjxl-0.11.2/build" -path "*gdk-pixbuf*" -name "*.so" -exec cp -a {} "$LOADERS/" \;
ls -la "$LOADERS"

echo "=== libs stage ==="
ls "$WKV" | head -20
echo CODECS-DONE
