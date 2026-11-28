# Android / Termux full test matrix

Last reviewed: 2026-11-28
Branch: `android-termux`

This is the current evidence ledger. A compile or source-level check is never
counted as a successful runtime test. Device-specific rows must be updated
from the output of `platforms/android-termux/probe.sh` on the target phone.

## Evidence levels

- **PASS (CI):** tested by GitHub Actions on its Linux runner.
- **PASS (device):** directly executed on the target Android/Termux device.
- **FAIL (device):** attempted on the target device and failed.
- **NOT TESTED:** no direct evidence yet. Do not infer support.
- **UNSUPPORTED BY DESIGN:** deliberately not emulated because doing so would
  falsely claim a kernel/security capability.

## Current matrix

| Area | Current status | Evidence / meaning |
|---|---|---|
| Go Android/ARM64 target | PASS (CI) | Moby daemon and compatibility probe cross-compiled. |
| Compatibility policy Go tests | PASS (CI) | Planner tests cover PRoot-not-isolation and conservative fallback. |
| Probe CLI flags | PASS (CI) | `-active-namespaces` and `-json` are checked. |
| Probe JSON format | PASS (CI) | JSON output is parsed by Python's JSON tool. |
| Probe shell syntax | PENDING CI | Full audit script is checked with `bash -n` in the updated workflow. |
| ARM64 dockerd ELF | PASS (CI) | Build produced Android ARM64 candidate; this does not prove daemon startup. |
| ARM64 compatibility probe ELF | PASS (CI) | Probe executable is built for Android ARM64. |
| Probe binary --version / --help | PASS (device, earlier build) | Earlier extracted candidate ran both commands on Termux. Recheck latest artifact. |
| Ordinary Android app-owned processes | PASS (device) | Umbrel runtime started/stopped a normal child process; no container isolation. |
| PRoot availability | TO RECHECK | PRoot can provide a userspace rootfs path view only; never isolation. |
| User namespace creation | FAIL (device, earlier test) | `unshare --user --map-root-user true` returned Invalid argument. |
| Mount namespace creation | FAIL (device, earlier test) | `unshare --mount true` returned Operation not permitted. |
| PID namespace creation | FAIL (device, earlier test) | `unshare --pid --fork true` returned Operation not permitted. |
| Network / IPC / UTS namespace creation | NOT TESTED on device | New active probe records each independently. |
| Mount / bind mount / pivot_root | NOT TESTED; assume unavailable | No mount syscall test is run by the safe audit. |
| OverlayFS / snapshotter | NOT TESTED; assume unavailable | Requires dedicated controlled test and suitable mount permission. |
| cgroup visibility | PARTIAL (device) | cgroup files were readable; delegated write access has not been proven. |
| cgroup write / resource limits | NOT TESTED; do not promise | Safe audit deliberately does not write cgroups. |
| Loopback TCP | PENDING device audit | Safe audit tests a temporary localhost TCP socket. |
| Network namespace / bridge / veth / NAT | NOT TESTED; assume unavailable | No route, firewall, interface, or namespace changes are made. |
| Unix sockets | NOT TESTED | Need separate Engine API endpoint test after daemon startup is safe. |
| containerd executable/runtime | NOT TESTED | Tool presence/version is checked if installed; lifecycle is not run. |
| runc / crun | NOT TESTED | Presence/version only; no OCI container is started. |
| Docker daemon startup / API health | NOT TESTED | Do not infer from successful compilation or --version. |
| Create/start/exec/stop/remove container | NOT TESTED | No actual container lifecycle has passed. |
| Image pull / build / layer extraction | NOT TESTED | Requires working daemon, content store and snapshotter. |
| Volumes / bind mounts | NOT TESTED | Requires filesystem permission tests. |
| Container security boundary | UNSUPPORTED BY DESIGN until proven | Never replace namespace/cgroup isolation with PRoot or ordinary processes. |
| Umbrel process supervisor | PASS (device, earlier) | Basic service start/status/log/stop worked; not Docker integration. |

## Known target-device constraints

Earlier Termux diagnostics reported Android app UID 10387, SELinux app sandbox,
zero effective Linux capabilities, and seccomp mode 2. Active namespace attempts
for user, mount, and PID namespaces failed as listed above. These are device
observations, not universal claims about every Android phone or rooted setup.

## What the audit script checks

Run `bash platforms/android-termux/probe.sh` from the repository checkout, or
run the same script from the downloaded workflow artifact. It records:

- Android version, SDK, ABI, kernel, UID, SELinux and memory;
- capabilities, seccomp and visible namespace handles;
- active namespace-creation probes (when the companion probe binary is found);
- cgroup and filesystem visibility (read-only);
- runtime/tool presence;
- dockerd version and help (without starting the daemon);
- safe child-process and private-storage write/read/delete checks;
- temporary loopback TCP client/server;
- available storage and read-only IP/iptables state.

The script writes a timestamped report under Termux's private temporary
directory and attempts to copy it to the clipboard if
`termux-clipboard-set` is installed.

## What still requires a separate controlled test

The audit intentionally does not start services or mutate host kernel state.
After reviewing its output, any daemon/runtime experiment must be isolated in
a temporary private directory and must fail closed if required mount, namespace,
network, cgroup, or security features are absent.

**Current conclusion:** Moby can be cross-compiled for Android ARM64 and the
compatibility policy/diagnostic tooling can be tested in CI. An actual Docker
Engine daemon and real container lifecycle have not yet been demonstrated in
unrooted Termux. Do not describe this project as a working Docker port yet.
