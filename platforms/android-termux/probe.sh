#!/data/data/com.termux/files/usr/bin/bash
# Read-only capability report for Moby's Android/Termux investigation.
# This script does not mount filesystems, change settings, or start containers.
set +e

section() { printf '\n===== %s =====\n' "$1"; }
check() {
  label="$1"; shift
  printf '%-34s' "$label"
  "$@" >/dev/null 2>&1
  rc=$?
  if [ "$rc" -eq 0 ]; then echo "AVAILABLE"; else echo "UNAVAILABLE (exit $rc)"; fi
}

section "DEVICE"
printf 'date: '; date -Iseconds 2>/dev/null || date
printf 'uname: '; uname -a
printf 'android release: '; getprop ro.build.version.release 2>/dev/null
printf 'sdk: '; getprop ro.build.version.sdk 2>/dev/null
printf 'abi: '; getprop ro.product.cpu.abi 2>/dev/null
printf 'uid: '; id
printf 'termux prefix: %s\n' "${PREFIX:-unknown}"
printf 'shell: %s\n' "${SHELL:-unknown}"

section "KERNEL / NAMESPACES (READ ONLY)"
printf 'kernel: '; cat /proc/version 2>/dev/null
for ns in cgroup ipc mnt net pid user uts; do
  if [ -e "/proc/self/ns/$ns" ]; then
    printf '%-10s %s\n' "$ns" "$(readlink "/proc/self/ns/$ns" 2>/dev/null)"
  else
    printf '%-10s not exposed\n' "$ns"
  fi
done
printf '\n/proc/self/status:\n'
grep -E '^(Uid|Gid|Cap(Inh|Prm|Eff|Bnd|Amb)|NoNewPrivs|Seccomp):' /proc/self/status 2>/dev/null
printf '\nSELinux: '; getenforce 2>/dev/null || echo unknown

section "CGROUPS / FILESYSTEMS"
printf '/proc/self/cgroup:\n'; cat /proc/self/cgroup 2>/dev/null
printf '\n/proc/filesystems relevant entries:\n'
grep -E 'cgroup|overlay|ext4|fuse' /proc/filesystems 2>/dev/null
printf '\nmountinfo relevant entries:\n'
grep -E ' - (cgroup2?|overlay|fuse)' /proc/self/mountinfo 2>/dev/null | head -30
printf '\n'

section "TOOLS"
for bin in dockerd containerd runc crun unshare mount ip iptables; do
  if command -v "$bin" >/dev/null 2>&1; then
    printf '%-12s %s\n' "$bin" "$(command -v "$bin")"
  else
    printf '%-12s missing\n' "$bin"
  fi
done

section "SAFE PERMISSION CHECKS"
check "read /proc/self/ns" test -r /proc/self/ns
check "write Termux private tmp" sh -c 'f="$TMPDIR/moby-probe-$$"; : > "$f" && rm -f "$f"'
check "read cgroup mount" test -r /proc/self/cgroup
check "read kernel filesystems" test -r /proc/filesystems

section "STORAGE"
df -h "$HOME" "$TMPDIR" 2>/dev/null
section "END"
echo "This report does not prove that container creation works."
