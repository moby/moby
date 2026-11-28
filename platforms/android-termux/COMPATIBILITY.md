# Android / Termux compatibility notes

Status: initial source-level assessment. No Android daemon build or container
launch has been proven by this document.

## Execution layers

| Layer | What it does | Android/Termux status |
|---|---|---|
| Docker-compatible CLI/API client | Sends requests to an Engine API endpoint | Potentially portable; validate build and transport |
| Moby daemon | Coordinates images, containers, networks and volumes | Not yet demonstrated on Android |
| containerd + OCI runtime | Starts and supervises containers | Requires kernel/runtime features unavailable to assume in an app sandbox |
| Snapshotter / overlay filesystem | Builds container root filesystems | Requires filesystem and mount support; device-specific |
| Linux namespaces | Process, mount, PID, IPC, UTS and network isolation | Must be probed; permissions vary and app sandbox is restrictive |
| cgroups | Resource accounting and limits | Android cgroup layout and app delegation differ; cannot assume writable controllers |
| Network bridge/NAT | Container network connectivity | Requires network administration capabilities and kernel support |
| Bind mounts / volumes | Exposes host paths inside containers | Host mount operations may be blocked; scoped storage is not a general host filesystem |
| Seccomp/capabilities | Restricts container processes | Must preserve security; cannot silently skip unavailable controls |

## Key distinction

A successful Go cross-compile is not evidence that the daemon can start.
A daemon starting is not evidence that it can create an isolated container.
A process started through PRoot is not a kernel-isolated container.

## Investigation order

1. **Build target:** inspect Moby's build constraints and dependency support for
   `GOOS=android GOARCH=arm64`.
2. **Host capabilities:** collect read-only information about kernel version,
   effective UID, namespaces, cgroups, mount permissions, and available
   runtime binaries from Termux.
3. **Runtime prerequisites:** inspect containerd and OCI runtime requirements
   independently; identify the first unavailable kernel operation.
4. **Narrow prototype:** only implement a small feature when the required
   kernel primitive is present and can be tested safely.
5. **Umbrel integration:** expose only features that pass the above tests.

## Known constraints to test, not guess

- Android app sandbox and SELinux policy.
- Whether user namespaces are enabled and usable by the Termux app UID.
- Which cgroup controllers are visible and writable.
- OverlayFS and mount syscall permissions.
- Network namespace creation and network administration permissions.
- Availability of an OCI runtime compatible with the Android environment.
- Native dependency support under Android's Bionic libc.

## Security requirements

- Never advertise an isolation boundary that is not actually enforced by the
  kernel.
- Never silently fall back from a container to an ordinary host process.
- Make unsupported operations fail clearly.
- Keep upstream Linux behavior unchanged.
