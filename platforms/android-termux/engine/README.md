# Termux Engine (TME) — MVP

A modular runtime experiment for Umbrel on unrooted Android/Termux.

## Current milestone: process supervisor + Docker-shaped API subset

This backend persists service definitions and can create, start, stop, list,
inspect, delete and read logs for managed child processes. It exposes
/_ping, /version, /containers/json, /containers/create and per-container
start/stop/inspect/logs routes. The API only binds to loopback.

Build and test from the repository root:

    go test ./platforms/android-termux/engine
    go run ./platforms/android-termux/cmd/termux-engine --root "$HOME/.local/share/termux-engine"

## Honest compatibility contract

This backend runs ordinary Termux child processes. It is NOT a kernel-isolated
container runtime. It does not yet unpack OCI images, provide container root
filesystems, namespaces, cgroups, capabilities, seccomp, container networking,
bind mounts, or Docker Compose compatibility.

The API reports ExecutionBackend=process and Isolation=none. It refuses
non-loopback API binds. Do not expose this API to a LAN or the internet.

## Existing building blocks

1. OCI registry pull and verified content-addressed image storage are available
   through cmd/oci-pull. This downloads and validates image content; it does not
   unpack or execute it.
2. The appcompat package classifies declared app components as native,
   userspace-compatible, or unsupported. It is a planning tool, not yet wired
   into image inspection or process creation.
3. The process supervisor executes native app-owned child processes.

## Next milestones

1. OCI image config and layer inspection, including ELF architecture,
   interpreters/libc, script shebangs, ports, volumes and runtime metadata.
2. Per-component compatibility decision based on inspected artifacts, not only
   manually supplied metadata.
3. Safe OCI layer extraction into per-service private directories.
4. Native ARM64 execution for verified Android-compatible binaries.
5. PRoot rootfs execution for explicitly compatible Linux userspace workloads;
   optional QEMU user-mode only for CPU architecture translation.
6. Connect compatibility decisions to create/start so unsupported requirements
   fail closed and userspace mode is never called kernel isolation.
7. Service networking and volumes only within Android permissions.
8. Broader Docker Engine API and Compose subset for Umbrel.

Device-side tests on Termux are required. CI success alone is not Android runtime proof.
