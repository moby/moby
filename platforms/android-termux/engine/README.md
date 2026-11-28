# Termux Engine (TME) — MVP

A modular runtime experiment for Umbrel on unrooted Android/Termux.

## Current milestone: process supervisor + Docker-shaped API subset

This backend persists service definitions and can create, start, stop, list,
inspect, delete and read logs for managed child processes. It exposes
/_ping, /version, /containers/json, /containers/create and per-container
start/stop/inspect/logs routes. The API only binds to loopback.

Build and test from the repository root:

    go test ./platforms/android-termux/engine
    go run ./platforms/android-termux/engine --root "$HOME/.local/share/termux-engine"

## Honest compatibility contract

This first backend runs ordinary Termux child processes. It is NOT a
kernel-isolated container runtime. It does not yet unpack OCI images, provide
container root filesystems, namespaces, cgroups, capabilities, seccomp,
container networking, bind mounts, or Docker Compose compatibility.

The API reports ExecutionBackend=process and Isolation=none. It refuses
non-loopback API binds. Do not expose this API to a LAN or the internet.

## Roadmap

1. OCI registry client and content-addressed blob store.
2. OCI layer unpacking into per-service rootfs directories.
3. Explicit rootfs execution backend selection (native/PRoot where appropriate).
4. Service networking and volumes within Android permissions.
5. Broader Docker Engine API and Compose subset for Umbrel.
6. Device-side tests on Termux; CI success alone is not Android runtime proof.

Each feature must be marked native, adapted, emulated, or unsupported and pass
a test before being advertised as available.
