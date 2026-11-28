#!/data/data/com.termux/files/usr/bin/bash
# Umbrel + Docker ecosystem audit for Android/Termux.
# Read-only except for private temporary file/socket tests. Never starts daemons,
# creates containers, mounts filesystems, edits cgroups, or changes networking.
set +e
umask 077
ROOT="${1:-$PWD}"
OUT="${STACK_AUDIT_OUTPUT:-${TMPDIR:-$HOME}/umbrel-docker-stack-audit-$(date +%Y%m%d-%H%M%S).txt}"
mkdir -p "$(dirname "$OUT")" 2>/dev/null
exec > >(tee "$OUT") 2>&1
section(){ printf '\n========== %s ==========\n' "$1"; }
row(){ printf '%-34s %s\n' "$1" "$2"; }
has(){ command -v "$1" >/dev/null 2>&1; }
check_bin(){
  name="$1"; shift
  p="$(command -v "$name" 2>/dev/null)"
  if [ -n "$p" ]; then
    row "$name" "FOUND: $p"
    "$p" --version 2>&1 | head -4
    v=$?
    "$p" --help >/dev/null 2>&1
    row "$name help" "$([ $? -eq 0 ] && echo PASS || echo UNKNOWN/FAIL)"
  else row "$name" "NOT INSTALLED"; fi
}
section "AUDIT METADATA"
date -Iseconds 2>/dev/null || date
echo "script=umbrel-docker-stack-audit-v2"
echo "cwd=$PWD"
echo "project_root=$ROOT"
echo "report=$OUT"

section "ANDROID / TERMUX HOST"
uname -a
for k in ro.build.version.release ro.build.version.sdk ro.product.cpu.abi ro.product.cpu.abilist; do printf '%s=' "$k"; getprop "$k" 2>/dev/null; done
id
printf 'SELinux='; getenforce 2>/dev/null || echo unknown
grep -E '^(Uid|Gid|Cap(Inh|Prm|Eff|Bnd|Amb)|NoNewPrivs|Seccomp):' /proc/self/status 2>/dev/null
grep -E 'MemTotal|MemAvailable|SwapTotal|SwapFree' /proc/meminfo 2>/dev/null
df -h "$HOME" "${TMPDIR:-$HOME}" 2>/dev/null

section "KERNEL PRIMITIVES (OBSERVE ONLY)"
for ns in user mnt pid net ipc uts cgroup; do
  [ -e "/proc/self/ns/$ns" ] && row "namespace $ns" "$(readlink "/proc/self/ns/$ns")" || row "namespace $ns" "NOT EXPOSED"
done
cat /proc/self/cgroup 2>/dev/null
grep -E 'cgroup|overlay|fuse' /proc/filesystems 2>/dev/null
grep -E ' - (cgroup2?|overlay|fuse)' /proc/self/mountinfo 2>/dev/null | head -20
echo "No namespace creation, mounts, cgroup writes, firewall edits or route changes are attempted."

section "CORE CONTAINER STACK BINARIES"
for x in docker dockerd docker-proxy docker-compose docker-buildx containerd containerd-shim containerd-shim-runc-v2 ctr runc crun buildkitd buildctl buildctl-daemonless.sh buildctl-daemonless nerdctl podman conmon node npm pnpm yarn corepack git curl wget jq openssl tini dumb-init supervisord systemctl dbus-daemon caddy nginx avahi-daemon; do check_bin "$x"; done

section "IMAGE, SNAPSHOTTER, NETWORK AND ROOTLESS HELPERS"
for x in fuse-overlayfs overlayfs stargz-snapshotter containerd-stargz-grpc containerd-snapshotter-nydus containerd-snapshotter-stargz ctr-remote img umoci skopeo regctl crane cni-bridge cni-loopback cni-host-local cni-portmap cni-firewall cni-tuning slirp4netns pasta rootlesskit newuidmap newgidmap iptables ip6tables nft ip mount unshare proot; do
  if has "$x"; then row "$x" "FOUND: $(command -v "$x")"; else row "$x" "NOT INSTALLED"; fi
done

section "KNOWN UMBREL AND MOBY CHECKOUTS"
for d in "$ROOT" "$HOME/umbrel-on-android" "$HOME/umbrel" "$HOME/moby-for-umbrel-on-android" "$HOME/moby" "$HOME/umbrel-apps"; do
  if [ -d "$d" ]; then
    echo "--- $d ---"
    git -C "$d" rev-parse --show-toplevel 2>/dev/null
    git -C "$d" branch --show-current 2>/dev/null
    git -C "$d" log -1 --format='%h %cs %s' 2>/dev/null
    find "$d" -maxdepth 5 -type f \( -name 'docker-compose.yml' -o -name 'compose.yml' -o -name 'compose.yaml' -o -name 'Dockerfile' -o -name 'Containerfile' -o -name 'umbrel-app.yml' -o -name 'umbrel.yaml' -o -name 'package.json' -o -name 'go.mod' -o -name 'Cargo.toml' -o -name 'buildkitd.toml' -o -name 'containerd.toml' -o -name 'daemon.json' \) -print 2>/dev/null | head -250
  fi
done

section "UMB​​REL / PROJECT FILE INVENTORY"
if [ -d "$ROOT" ]; then
  find "$ROOT" -maxdepth 4 -type f \( -name 'docker-compose.yml' -o -name 'compose.yml' -o -name 'compose.yaml' -o -name 'Dockerfile' -o -name 'Containerfile' -o -name 'umbrel-app.yml' -o -name 'umbrel.yaml' -o -name 'package.json' -o -name 'go.mod' -o -name 'Cargo.toml' -o -name 'buildkitd.toml' -o -name 'containerd.toml' -o -name 'daemon.json' \) -print 2>/dev/null | head -300
  echo "-- dependency manifests --"
  for f in "$ROOT/go.mod" "$ROOT/package.json" "$ROOT/platforms/android-termux/README.md" "$ROOT/platforms/android-termux/COMPATIBILITY.md"; do
    if [ -f "$f" ]; then echo "--- $f"; sed -n '1,180p' "$f"; fi
  done
else row "project root" "NOT A DIRECTORY"; fi

section "UMBREL APP / SERVICE DEFINITIONS"
if [ -d "$ROOT" ]; then
  find "$ROOT" -maxdepth 5 -type f \( -name 'docker-compose.yml' -o -name 'compose.yml' -o -name 'compose.yaml' -o -name 'umbrel-app.yml' \) -print 2>/dev/null | while IFS= read -r f; do
    echo "--- $f"; sed -n '1,220p' "$f"
  done
fi

section "TERMUX PACKAGE INVENTORY"
if command -v dpkg-query >/dev/null 2>&1; then
  dpkg-query -W 2>/dev/null | sort
elif command -v pkg >/dev/null 2>&1; then
  pkg list-installed 2>/dev/null
else
  echo "No package manager inventory available"
fi

section "GO TOOLCHAIN AND COMPONENT MODULES"
if command -v go >/dev/null 2>&1; then
  go version
  go env GOOS GOARCH CGO_ENABLED GOPATH GOPROXY 2>&1
  go tool dist list 2>/dev/null | grep '^android/arm64
for s in /var/run/docker.sock /run/docker.sock /data/data/com.termux/files/usr/var/run/docker.sock /run/containerd/containerd.sock; do
  [ -S "$s" ] && row "$s" "SOCKET EXISTS" || row "$s" "absent"
done
for p in dockerd containerd buildkitd; do
  if pgrep -a "$p" >/dev/null 2>&1; then pgrep -a "$p"; else row "$p process" "not running"; fi
done

section "SAFE USERSPACE CAPABILITY TESTS"
sh -c 'exit 0'; row "child process" "$([ $? -eq 0 ] && echo PASS || echo FAIL)"
T="$TMPDIR/stack-audit-$$"
if (umask 077; printf ok > "$T" && grep -q ok "$T" && rm -f "$T"); then row "private storage rw" PASS; else row "private storage rw" FAIL; rm -f "$T"; fi
if has python3 || has python; then
  PY="$(command -v python3 || command -v python)"
  "$PY" - <<'PY'
import socket
s=socket.socket()
try:
 s.bind(("127.0.0.1",0)); s.listen(1)
 c=socket.socket(); c.settimeout(2); c.connect(s.getsockname())
 a,_=s.accept(); c.sendall(b"ok")
 print("loopback TCP: PASS" if a.recv(2)==b"ok" else "loopback TCP: FAIL")
 a.close(); c.close()
except Exception as e: print("loopback TCP: FAIL",repr(e))
finally: s.close()
PY
else row "loopback TCP" "NOT TESTED (Python missing)"; fi

section "NOT TESTED BY THIS SAFE AUDIT"
cat <<'EOF'
- Starting dockerd, containerd, BuildKit or any service.
- Docker Engine API calls or container create/start/exec/stop/remove.
- OCI runtime execution and real namespace isolation.
- Image pull, unpack, layer extraction, snapshotter and image build.
- BuildKit frontend/build execution and cache exporters.
- Bind mounts, overlayfs, pivot_root, volumes and filesystem mutation.
- cgroup writes, resource limits, bridge/veth/NAT/firewall and DNS between containers.
- Umbrel installation, app deployment, reverse proxy, TLS and persistent service recovery.
A binary being present or answering --version does NOT prove that its service works.
PRoot is not a container security boundary. Missing kernel isolation must never silently fall back to ordinary host processes.
EOF

section "FINAL"
echo "report=$OUT"
if has termux-clipboard-set; then termux-clipboard-set < "$OUT" 2>/dev/null; row clipboard "copy attempted"; else row clipboard "termux-clipboard-set unavailable"; fi
echo "END"
 || true
  if [ -f "$ROOT/go.mod" ]; then
    echo "-- relevant module pins from go.mod --"
    grep -E 'github.com/moby/buildkit|github.com/containerd/containerd/v2|github.com/containerd/cgroups|github.com/containernetworking/plugins|github.com/rootless-containers/rootlesskit|github.com/opencontainers/runtime-spec|github.com/opencontainers/image-spec|github.com/moby/sys/mount' "$ROOT/go.mod" 2>/dev/null
  fi
else
  echo "Go toolchain unavailable on this host"
fi

section "LOCAL SOCKETS AND SERVICE PRESENCE (READ ONLY)"
for s in /var/run/docker.sock /run/docker.sock /data/data/com.termux/files/usr/var/run/docker.sock /run/containerd/containerd.sock; do
  [ -S "$s" ] && row "$s" "SOCKET EXISTS" || row "$s" "absent"
done
for p in dockerd containerd buildkitd; do
  if pgrep -a "$p" >/dev/null 2>&1; then pgrep -a "$p"; else row "$p process" "not running"; fi
done

section "SAFE USERSPACE CAPABILITY TESTS"
sh -c 'exit 0'; row "child process" "$([ $? -eq 0 ] && echo PASS || echo FAIL)"
T="$TMPDIR/stack-audit-$$"
if (umask 077; printf ok > "$T" && grep -q ok "$T" && rm -f "$T"); then row "private storage rw" PASS; else row "private storage rw" FAIL; rm -f "$T"; fi
if has python3 || has python; then
  PY="$(command -v python3 || command -v python)"
  "$PY" - <<'PY'
import socket
s=socket.socket()
try:
 s.bind(("127.0.0.1",0)); s.listen(1)
 c=socket.socket(); c.settimeout(2); c.connect(s.getsockname())
 a,_=s.accept(); c.sendall(b"ok")
 print("loopback TCP: PASS" if a.recv(2)==b"ok" else "loopback TCP: FAIL")
 a.close(); c.close()
except Exception as e: print("loopback TCP: FAIL",repr(e))
finally: s.close()
PY
else row "loopback TCP" "NOT TESTED (Python missing)"; fi

section "NOT TESTED BY THIS SAFE AUDIT"
cat <<'EOF'
- Starting dockerd, containerd, BuildKit or any service.
- Docker Engine API calls or container create/start/exec/stop/remove.
- OCI runtime execution and real namespace isolation.
- Image pull, unpack, layer extraction, snapshotter and image build.
- BuildKit frontend/build execution and cache exporters.
- Bind mounts, overlayfs, pivot_root, volumes and filesystem mutation.
- cgroup writes, resource limits, bridge/veth/NAT/firewall and DNS between containers.
- Umbrel installation, app deployment, reverse proxy, TLS and persistent service recovery.
A binary being present or answering --version does NOT prove that its service works.
PRoot is not a container security boundary. Missing kernel isolation must never silently fall back to ordinary host processes.
EOF

section "FINAL"
echo "report=$OUT"
if has termux-clipboard-set; then termux-clipboard-set < "$OUT" 2>/dev/null; row clipboard "copy attempted"; else row clipboard "termux-clipboard-set unavailable"; fi
echo "END"
