#!/bin/sh
# Run inside Termux, from the unpacked ZIP:  sh platforms/android-termux/scripts/install.sh
set -e
BIN="${PREFIX:-/usr/local}/bin"
pkg install -y proot curl >/dev/null 2>&1 || echo "note: install proot manually (pkg install proot)"
D="$(dirname "$0")/../../../dist/android-arm64"
for f in termux-compose termux-engine compat-probe; do install -m 755 "$D/$f" "$BIN/$f"; done
install -m 755 "$D/oci-pull" "$BIN/tme-oci-pull"
install -m 755 "$(dirname "$0")/docker" "$BIN/docker"
echo "ok: try  termux-compose -h   and   sh platforms/android-termux/scripts/demo.sh"
