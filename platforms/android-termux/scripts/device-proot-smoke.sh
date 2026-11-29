#!/data/data/com.termux/files/usr/bin/sh
# Termux-device smoke test for PRoot execution and writable bind mounts.
# This does NOT test a Linux OCI rootfs or container isolation.
set -eu

PREFIX="${PREFIX:-/data/data/com.termux/files/usr}"
PROOT_BIN="$(command -v proot || true)"
SHELL_BIN="$PREFIX/bin/sh"
TMP_BASE="${TMPDIR:-$PREFIX/tmp}"

if [ -z "$PROOT_BIN" ]; then
  echo "ERROR: proot not found (pkg install proot)" >&2
  exit 1
fi
if [ ! -x "$SHELL_BIN" ]; then
  echo "ERROR: Termux shell not executable: $SHELL_BIN" >&2
  exit 1
fi

BASE="$(mktemp -d "$TMP_BASE/proot-smoke.XXXXXX")"
trap 'rm -rf "$BASE"' EXIT INT TERM
HOST="$BASE/host"
GUEST="$BASE/guest"
mkdir -p "$HOST" "$GUEST"
printf 'host-ok\n' > "$HOST/host-check.txt"

echo "PRoot: $PROOT_BIN"
echo "Shell: $SHELL_BIN"
echo "Testing PRoot with PROOT_NO_SECCOMP=1 and writable bind..."

PROOT_NO_SECCOMP=1 "$PROOT_BIN" -b "$HOST:$GUEST" "$SHELL_BIN" -c \
  "printf 'proot-ok\\n' > '$GUEST/proot-check.txt'"

if [ ! -f "$HOST/proot-check.txt" ]; then
  echo "FAIL: bind did not expose the file back to Termux" >&2
  exit 1
fi
if ! grep -qx 'proot-ok' "$HOST/proot-check.txt"; then
  echo "FAIL: unexpected bind file contents" >&2
  cat "$HOST/proot-check.txt" >&2
  exit 1
fi

echo "PASS: PRoot executed the Termux shell and wrote through a bind."
echo "LIMIT: this is not an OCI image, Linux rootfs, Docker daemon, or isolation test."
