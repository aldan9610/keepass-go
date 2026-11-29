#!/bin/bash
# Build the keepass-go Wails app inside this sandbox.
# Requires: Go in /tmp/go-install/go, module cache in /tmp/gopath, GTK sysroot in /tmp/gtksysroot.
# Usage: bash /home/z/my-project/keepass-go/scripts/build.sh
set -e
export PATH=/tmp/go-install/go/bin:/tmp/gopath/bin:$PATH
export GOPATH=/tmp/gopath
export GOCACHE=/tmp/gocache
export GOMODCACHE=/tmp/gopath/pkg/mod
export PKG_CONFIG_LIBDIR=/tmp/gtksysroot/root/usr/lib/x86_64-linux-gnu/pkgconfig:/tmp/gtksysroot/root/usr/share/pkgconfig:/usr/lib/x86_64-linux-gnu/pkgconfig:/usr/share/pkgconfig
export CGO_ENABLED=1
cd /home/z/my-project/keepass-go
go build -o build/bin/keepass-go .
echo "Built: build/bin/keepass-go"
