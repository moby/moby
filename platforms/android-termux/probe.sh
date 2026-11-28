#!/data/data/com.termux/files/usr/bin/bash
# Full, non-destructive Termux compatibility audit for Moby.
# Does not start dockerd/containerd, mount filesystems, change routes, or write cgroups.
set +e
umask 077
OUT="${TMPDIR:-/data/data/com.termux/files/usr/tmp}/moby-termux-report-$(date +%Y%m%d-%H%M%S).txt"
mkdir -p "$(dirname "$OUT")" 2>/dev/null
exec > >(tee "$OUT") 2>&1

section() { printf '\n========== %s ==========\n' "$1"; }
result() { printf '%-38s %s\n' "$1" "$2"; }
has() { command -v "$1" >/dev/null 2>&1; }
run_version() {
  label="$1"; bin="$2"
  if [ -x "$bin" ] || has "$bin"; then
    printf '\n--- %s: %s ---\n' "$label" "$bin"
    "$bin" --version 2>&1 | head -8
    printf '%s\n' "exit_version=${PIPESTATUS[0]}"
    "$bin" --help >/dev/null 2>&1
    result "$label --help" "$([ $? -eq 0 ] && echo PASS || echo FAIL)"
  else
    result "$label" "NOT FOUND"
  fi
}

section "REPORT METADATA"
date -Iseconds 2>/dev/null || date
echo "report_file=$OUT"
echo "script_version=full-audit-v1"

section "DEVICE AND ANDROID"
uname -a
printf 'android_release='; getprop ro.build.version.release 2>/dev/null
printf 'android_sdk='; getprop ro.build.version.sdk 2>/dev/null
printf 'abi='; getprop ro.product.cpu.abi 2>/dev/null
printf 'uid='; id
printf 'termux_prefix=%s\n' "${PREFIX:-unknown}"
printf 'shell=%s\n' "${SHELL:-unknown}"
printf 'selinux='; getenforce 2>/dev/null || echo unknown
printf 'memory='; grep -E 'MemTotal|MemAvailable|SwapTotal|SwapFree' /proc/meminfo 2>/dev/null

section "KERNEL SECURITY AND NAMESPACES"
grep -E '^(Uid|Gid|Cap(Inh|Prm|Eff|Bnd|Amb)|NoNewPrivs|Seccomp):' /proc/self/status 2>/dev/null
for ns in user mnt pid net ipc uts cgroup; do
  if [ -e "/proc/self/ns/$ns" ]; then
    result "namespace link $ns" "$(readlink "/proc/self/ns/$ns" 2>/dev/null)"
  else
    result "namespace link $ns" "NOT EXPOSED"
  fi
done
echo "-- active namespace-creation tests (child process only) --"
PROBE=""
for candidate in "$HOME/moby-test/probe-package/dist/android-compat-probe" "$HOME/moby-test/probe-package/android-compat-probe" "$HOME/storage/downloads/moby-android-termux-probe/dist/android-compat-probe" "$HOME/storage/downloads/moby-android-termux-probe/android-compat-probe" "$HOME/android-compat-probe"; do
  if [ -x "$candidate" ]; then PROBE="$candidate"; break; fi
done
if [ -n "$PROBE" ]; then
  echo "probe_binary=$PROBE"
  "$PROBE" -active-namespaces -json 2>&1
else
  result "android-compat-probe" "NOT FOUND; namespace creation not actively tested"
fi

section "KERNEL FILESYSTEM AND CGROUP VISIBILITY"
echo "-- /proc/self/cgroup --"; cat /proc/self/cgroup 2>/dev/null
echo "-- relevant /proc/filesystems --"; grep -E 'cgroup|overlay|fuse|ext4' /proc/filesystems 2>/dev/null
echo "-- relevant mountinfo --"; grep -E ' - (cgroup2?|overlay|fuse)' /proc/self/mountinfo 2>/dev/null | head -25
echo "NOTE: visibility is not proof of write permission; cgroups are not modified."

section "AVAILABLE RUNTIMES AND UTILITIES"
for x in dockerd containerd runc crun proot unshare mount ip iptables termux-clipboard-set python python3; do
  if has "$x"; then result "$x" "$(command -v "$x")"; else result "$x" "NOT FOUND"; fi
done

section "DOCKER DAEMON BINARY CHECK (NO DAEMON START)"
DOCKER_BIN="${DOCKER_BIN:-}"
for candidate in "$HOME/moby-test/probe-package/dist/dockerd-android-arm64" "$HOME/moby-test/probe-package/dockerd-android-arm64" "$HOME/moby-test/dockerd-android-arm64" "$HOME/storage/downloads/moby-android-termux-probe/dist/dockerd-android-arm64" "$HOME/dockerd-android-arm64" "$HOME/bin/dockerd"; do
  if [ -x "$candidate" ]; then DOCKER_BIN="$candidate"; break; fi
done
if [ -n "$DOCKER_BIN" ]; then
  file "$DOCKER_BIN" 2>&1
  run_version "dockerd candidate" "$DOCKER_BIN"
else
  result "dockerd candidate" "NOT FOUND in common locations; set DOCKER_BIN and rerun"
  if [ -n "${DOCKER_BIN:-}" ] && [ -x "$DOCKER_BIN" ]; then run_version "dockerd candidate" "$DOCKER_BIN"; fi
fi
if has containerd; then run_version "containerd" "$(command -v containerd)"; fi
if has runc; then run_version "runc" "$(command -v runc)"; fi
if has crun; then run_version "crun" "$(command -v crun)"; fi

section "SAFE PROCESS, STORAGE, AND SOCKET TESTS"
sh -c 'exit 0'
result "ordinary child process" "$([ $? -eq 0 ] && echo PASS || echo FAIL)"
TMP_TEST="${TMPDIR:-$HOME}/moby-audit-$$"
if (umask 077; printf 'moby-audit\n' > "$TMP_TEST" && grep -q moby-audit "$TMP_TEST" && rm -f "$TMP_TEST"); then
  result "private Termux storage write/read/delete" "PASS"
else
  result "private Termux storage write/read/delete" "FAIL"
  rm -f "$TMP_TEST" 2>/dev/null
fi
if has python3 || has python; then
  PY="$(command -v python3 || command -v python)"
  "$PY" - <<'PY'
import socket
s=socket.socket()
try:
    s.bind(("127.0.0.1", 0)); s.listen(1)
    c=socket.socket(); c.settimeout(2); c.connect(s.getsockname())
    a,_=s.accept(); c.sendall(b"ok")
    print("loopback TCP client/server: PASS" if a.recv(2)==b"ok" else "loopback TCP client/server: FAIL")
    a.close(); c.close()
except Exception as e:
    print("loopback TCP client/server: FAIL:", repr(e))
finally:
    s.close()
PY
else
  result "loopback TCP client/server" "NOT TESTED (Python unavailable)"
fi
echo "-- storage --"; df -h "$HOME" "${TMPDIR:-$HOME}" 2>/dev/null
echo "-- IP link read-only --"; if has ip; then ip link show 2>&1 | head -15; else echo "ip utility unavailable"; fi
echo "-- iptables read-only --"; if has iptables; then iptables -S 2>&1 | head -15; else echo "iptables unavailable"; fi

section "NOT RUN: OPERATIONS THAT NEED A SEPARATE CONTROLLED TEST"
cat <<'EOF'
- dockerd daemon startup and Engine API health: not run (could create state or bind sockets).
- container create/start/exec/stop/remove: not run.
- OCI runtime (runc/crun) execution: not run.
- mount, bind mount, overlayfs, pivot_root: not attempted.
- cgroup writes/resource limits: not attempted.
- network namespace, bridge, veth, NAT and firewall changes: not attempted.
- image pull/build and snapshotter: not run.
These are marked NOT TESTED, not PASS or FAIL.
EOF

section "FINAL STATUS"
echo "report_file=$OUT"
echo "Copy the complete report back into the ChatGPT conversation."
if has termux-clipboard-set; then
  cat "$OUT" | termux-clipboard-set 2>/dev/null
  result "clipboard copy" "attempted"
else
  result "clipboard copy" "termux-clipboard-set unavailable"
fi
echo "END OF REPORT"
