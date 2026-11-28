# Moby for Umbrel on Android / Termux

Experimental fork of [Moby](https://github.com/moby/moby), the upstream project
used to build Docker Engine.

The goal is to investigate whether a useful subset of Moby's container
functionality can run on Android, especially on ARM64 devices using Termux.
This is research and development: **there is no working Android Docker Engine
in this repository yet**.

## Branches

- `master`: untouched upstream baseline.
- `android-termux`: Android/Termux adaptation work.

## Important platform reality

Docker Engine is not just a command-line program. It coordinates a daemon,
containerd, an OCI runtime, filesystem snapshots, networking, mounts,
namespaces, capabilities, seccomp, and cgroups.

A normal unrooted Termux app runs inside Android's application sandbox.
It cannot assume permission to create host network interfaces, mount filesystems,
change host cgroups, or create every Linux namespace. PRoot can provide a
userspace filesystem/process compatibility layer, but it does not grant those
kernel privileges and is not a Docker Engine replacement.

Therefore this project will:
1. Measure the actual capabilities available on the target Android device.
2. Separate portable Moby components from Linux-host integrations.
3. Build small, testable compatibility layers only where the underlying
   Android kernel and app permissions support them.
4. Return explicit unsupported errors for unavailable kernel features.
5. Preserve upstream behavior on ordinary Linux.

## Development principles

- Keep upstream `master` unchanged.
- Make Android changes only on `android-termux`.
- Do not report a feature as supported merely because it compiles.
- Distinguish compile-time support, daemon startup, container creation, and
  successful container networking/storage as separate test levels.
- Never silently weaken container isolation or security.
- Do not claim that PRoot is equivalent to namespaces/cgroups or Docker.

## First milestone

The first milestone is a capability and build audit, not a promise to run
arbitrary Docker images. It must establish:
- whether the Moby daemon can be built for Android/ARM64;
- which dependencies reject `GOOS=android`;
- which kernel operations fail under the Termux app UID;
- whether a supported rootless execution path exists on the tested device;
- which API-compatible features can be exposed to Umbrel.

See [Android compatibility notes](COMPATIBILITY.md).
