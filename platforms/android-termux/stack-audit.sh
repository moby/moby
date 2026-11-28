#!/data/data/com.termux/files/usr/bin/bash
# Read-only Umbrel + Moby + container ecosystem inventory for Termux.
# No daemon starts, image pulls/builds, containers, mounts, cgroup writes or network changes.
set +e
umask 077
ROOT="$1"
[ -n "$ROOT" ] || ROOT="$PWD"
STAMP="$(date +%Y%m%d-%H%M%S 2>/dev/null)"
OUT="${STACK_AUDIT_OUTPUT:-$HOME/umbrel-stack-audit-$STAMP.txt}"
mkdir -p "$HOME" 2>/dev/null
exec > >(tee "$OUT") 2>&1

section() { printf '\n========== %s ==========\n' "$1"; }
row() { printf '%-36s %s\n' "$1" "$2"; }
has() { command -v "$1" >/dev/null 2>&1; }
check_bin() {
  name="$1"
  p="$(command -v "$name" 2>/dev/null)"
  if [ -n "$p" ]; then
    row "$name" "FOUND: $p"
    "$p" --version 2>&1 | head -3
    "$p" --help >/dev/null 2>&1
    row "$name help" "$([ $? -eq 0 ] && echo PASS || echo UNKNOWN/FAIL)"
  else
    row "$name" "NOT FOUND"
  fi
}

section "AUDIT METADATA"
date -Iseconds 2>/dev/null || date
row "script_version" "stack-audit-v3"
row "project_root" "$ROOT"
row "report" "$OUT"
row "identity" "$(id 2>&1)"

section "ANDROID DEVICE AND KERNEL"
uname -a
for key in ro.build.version.release ro.build.version.sdk ro.product.cpu.abi ro.product.cpu.abilist; do
  printf '%s=' "$key"
  getprop "$key" 2>/dev/null
done
printf 'SELinux='
getenforce 2>/dev/null || echo unknown
grep -E '^(Uid|Gid|Cap(Inh|Prm|Eff|Bnd|Amb)|NoNewPrivs|Seccomp):' /proc/self/status 2>/dev/null
grep -E 'MemTotal|MemAvailable|SwapTotal|SwapFree' /proc/meminfo 2>/dev/null
df -h "$HOME" "$ROOT" 2>/dev/null

section "KERNEL PRIMITIVES (OBSERVE ONLY)"
for ns in user mnt pid net ipc uts cgroup; do
  if [ -e "/proc/self/ns/$ns" ]; then row "namespace $ns" "$(readlink "/proc/self/ns/$ns" 2>/dev/null)"; else row "namespace $ns" "NOT EXPOSED"; fi
done
echo "-- cgroups --"
cat /proc/self/cgroup 2>/dev/null
echo "-- filesystem drivers --"
grep -E 'cgroup|overlay|fuse|ext[234]' /proc/filesystems 2>/dev/null
echo "-- mounted cgroups/overlay/fuse --"
grep -E ' - (cgroup2?|overlay|fuse)' /proc/self/mountinfo 2>/dev/null | head -25

section "CORE CONTAINER AND UMBREL EXECUTABLES"
for x in docker dockerd docker-proxy docker-compose docker-buildx containerd containerd-shim containerd-shim-runc-v2 ctr runc crun buildkitd buildctl buildctl-daemonless.sh nerdctl podman conmon; do
  check_bin "$x"
done
section "IMAGE, SNAPSHOTTER, CNI AND ROOTLESS TOOLS"
for x in fuse-overlayfs stargz-snapshotter containerd-stargz-grpc containerd-snapshotter-nydus ctr-remote img umoci skopeo regctl crane cni-bridge cni-loopback cni-host-local cni-portmap cni-firewall slirp4netns pasta rootlesskit newuidmap newgidmap iptables ip6tables nft ip mount unshare proot; do
  if has "$x"; then row "$x" "FOUND: $(command -v "$x")"; else row "$x" "NOT FOUND"; fi
done
section "UMBREL SUPPORTING PROGRAMS"
for x in node npm pnpm yarn corepack git curl wget jq openssl python python3 go clang make cmake pkg dpkg-query systemctl dbus-daemon tini dumb-init supervisord caddy nginx avahi-daemon; do
  check_bin "$x"
done

section "TERMUX INSTALLED PACKAGES"
if has dpkg-query; then
  dpkg-query -W 2>/dev/null | sort
elif has pkg; then
  pkg list-installed 2>/dev/null
else
  echo "Package manager inventory unavailable"
fi

section "KNOWN PROJECT CHECKOUTS"
for d in "$ROOT" "$HOME/umbrel-on-android" "$HOME/umbrel" "$HOME/moby-for-umbrel-on-android" "$HOME/moby" "$HOME/umbrel-apps"; do
  if [ -d "$d" ]; then
    echo "--- $d ---"
    git -C "$d" rev-parse --show-toplevel 2>/dev/null
    git -C "$d" branch --show-current 2>/dev/null
    git -C "$d" log -1 --format='%h %cs %s' 2>/dev/null
    find "$d" -maxdepth 5 -type f \( -name 'docker-compose.yml' -o -name 'compose.yml' -o -name 'compose.yaml' -o -name 'Dockerfile' -o -name 'Containerfile' -o -name 'umbrel-app.yml' -o -name 'umbrel.yaml' -o -name 'package.json' -o -name 'go.mod' -o -name 'Cargo.toml' -o -name 'buildkitd.toml' -o -name 'containerd.toml' -o -name 'daemon.json' \) -print 2>/dev/null | head -200
  fi
done

section "PROJECT MANIFESTS AND UMBREL SERVICE DEFINITIONS"
if [ -d "$ROOT" ]; then
  for f in "$ROOT/go.mod" "$ROOT/package.json" "$ROOT/platforms/android-termux/README.md" "$ROOT/platforms/android-termux/COMPATIBILITY.md" "$ROOT/platforms/android-termux/TEST_MATRIX.md"; do
    if [ -f "$f" ]; then echo "--- $f"; sed -n '1,160p' "$f"; fi
  done
  find "$ROOT" -maxdepth 5 -type f \( -name 'docker-compose.yml' -o -name 'compose.yml' -o -name 'compose.yaml' -o -name 'umbrel-app.yml' -o -name 'umbrel.yaml' \) -print 2>/dev/null | while IFS= read -r file; do
    echo "--- $file"
    sed -n '1,200p' "$file"
  done
fi

section "GO TOOLCHAIN AND STACK MODULE PINS"
if has go; then
  go version
  go env GOOS GOARCH CGO_ENABLED GOPATH GOPROXY 2>&1
  go tool dist list 2>/dev/null | grep 'android/arm64' || true
  if [ -f "$ROOT/go.mod" ]; then
    grep -E 'github.com/moby/buildkit|github.com/containerd/containerd/v2|github.com/containerd/cgroups|github.com/containernetworking/plugins|github.com/rootless-containers/rootlesskit|github.com/opencontainers/runtime-spec|github.com/opencontainers/image-spec|github.com/moby/sys/mount' "$ROOT/go.mod" 2>/dev/null
  fi
else
  echo "Go toolchain not installed"
fi

section "CONFIGURATION FILES (REDACTED NOT AUTOMATIC)"
for f in "$HOME/.docker/config.json" "$PREFIX/etc/docker/daemon.json" "$PREFIX/etc/containerd/config.toml" "$PREFIX/etc/buildkit/buildkitd.toml" /etc/docker/daemon.json /etc/containerd/config.toml /etc/buildkit/buildkitd.toml; do
  if [ -r "$f" ]; then
    echo "FOUND: $f"
    echo "Contents intentionally omitted; config files may contain credentials."
  fi
done

section "SOCKETS AND RUNNING SERVICES (READ ONLY)"
for s in /var/run/docker.sock /run/docker.sock "$PREFIX/var/run/docker.sock" /run/containerd/containerd.sock; do
  [ -S "$s" ] && row "$s" "SOCKET EXISTS" || row "$s" "ABSENT"
done
for p in dockerd containerd buildkitd; do
  if has pgrep && pgrep -a "$p" >/dev/null 2>&1; then pgrep -a "$p"; else row "$p process" "NOT RUNNING / NOT VISIBLE"; fi
done

section "SAFE USERSPACE SMOKE TESTS"
sh -c 'exit 0'
row "ordinary child process" "$([ $? -eq 0 ] && echo PASS || echo FAIL)"
TMP_TEST="$HOME/stack-audit-test-$$"
if (umask 077; printf ok > "$TMP_TEST" && grep -q ok "$TMP_TEST" && rm -f "$TMP_TEST"); then
  row "private storage write/read/delete" PASS
else
  row "private storage write/read/delete" FAIL
  rm -f "$TMP_TEST" 2>/dev/null
fi
if has python3 || has python; then
  PY="$(command -v python3 || command -v python)"
  "$PY" - <<'PY'
import socket
s=socket.socket()
try:
 s.bind(("127.0.0.1",0)); s.listen(1)
 c=socket.create_connection(s.getsockname(),timeout=2)
 a,_=s.accept(); c.sendall(b"ok")
 print("loopback TCP PASS" if a.recv(2)==b"ok" else "loopback TCP FAIL")
 a.close(); c.close()
except Exception as e:
 print("loopback TCP FAIL:",repr(e))
finally:
 s.close()
PY
else
  row "loopback TCP" "NOT TESTED: Python missing"
fi

section "OPERATIONS NOT RUN BY THIS SAFE AUDIT"
cat <<'EOF'
NOT TESTED: starting dockerd/containerd/buildkitd, Docker Engine API, OCI runtime execution,
container create/start/exec/stop/remove, image pull/unpack/build, BuildKit frontend/cache,
snapshotter lifecycle, overlayfs, bind mounts, pivot_root, volumes, cgroup writes,
network namespace/bridge/veth/NAT/firewall, DNS between containers, Umbrel app deployment,
reverse proxy/TLS, restart recovery and persistent service behavior.
A binary being present or returning --version is not proof its service works.
PRoot is not a container security boundary. Never silently replace kernel isolation
with ordinary host processes.
EOF

section "FINAL"
row "report_file" "$OUT"
if has termux-clipboard-set; then
  termux-clipboard-set < "$OUT" 2>/dev/null
  row clipboard "copy attempted"
else
  row clipboard "termux-clipboard-set unavailable"
fi
echo "END OF AUDIT"
