#!/bin/bash
# Instala todas las dependencias de compilación en el runner ubuntu-22.04.
set -euo pipefail

sudo apt-get update
sudo DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
  build-essential gcc-12 g++-12 cmake ninja-build meson pkg-config \
  bison gperf unifdef flex nasm patchelf perl python3 \
  libgtk-3-dev libglib2.0-dev libgdk-pixbuf-2.0-dev \
  libsoup-3.0-dev libsecret-1-dev libenchant-2-dev libhyphen-dev \
  libgcrypt20-dev libtasn1-6-dev libseccomp-dev \
  libgstreamer1.0-dev libgstreamer-plugins-base1.0-dev \
  libgstreamer-plugins-bad1.0-dev libunwind-dev \
  libepoxy-dev libgbm-dev libdrm-dev \
  libgl-dev libegl-dev libgles-dev \
  libwayland-dev wayland-protocols \
  libxkbcommon-dev libxdamage-dev libxcomposite-dev libxrandr-dev libxtst-dev \
  libatspi2.0-dev libicu-dev libbrotli-dev liblcms2-dev libwebp-dev \
  libjpeg-dev libpng-dev libsqlite3-dev libxml2-dev libxslt1-dev \
  bubblewrap shared-mime-info heif-gdk-pixbuf libheif1 \
  gstreamer1.0-plugins-base gstreamer1.0-plugins-good \
  gstreamer1.0-plugins-bad gstreamer1.0-plugins-ugly gstreamer1.0-libav \
  xvfb xauth xdotool

# libwoff2-dev no existe en jammy: se compila en 10-codecs.sh
# libmanette-1.0-dev no existe en jammy: ENABLE_GAMEPAD=OFF
gcc-12 --version | head -1
cmake --version | head -1
