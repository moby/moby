# Android compatibility adapter: first implementation

Status: **prototype implemented; not yet wired into the Moby daemon**.

This package is the first safe increment of the selective-adaptation design. It
provides capability detection, optional active namespace-creation probes, and
a deterministic backend plan. It does not claim to create containers.

## Design rule

Choose the cheapest native implementation that passes a real capability test.
Use userspace compatibility only for operations it can honestly reproduce.
Fail closed for security boundaries that userspace cannot emulate.

## Backends

| Feature | Selection |
|---|---|
| Ordinary process execution | Native Android process API |
| Root filesystem path view | PRoot userspace compatibility, if installed; **not isolation** |
| Mount/PID/network namespace creation | Native only after an explicit active probe succeeds |
| Bind mounts and mount operations | Unsupported until separately tested |
| Network bridge, routes and NAT | Unsupported until separately tested |
| cgroup limits | Unsupported until delegated write access is proven |
| Container security boundary | Unsupported until the complete kernel isolation stack is proven |

PRoot is not a namespace emulator. It can translate filesystem paths and
provide a chroot-like view using userspace mechanisms. It cannot provide a
private PID namespace, mount namespace, network namespace, cgroups, or a
container-grade security boundary. The planner therefore never labels a PRoot
process as an isolated container.

## CLI

Read-only inspection:

```sh
go run ./platforms/android-termux/cmd/compat-probe
```

Opt-in namespace creation checks (each starts a short-lived child running
`true`; no mounts or network configuration are attempted):

```sh
go run ./platforms/android-termux/cmd/compat-probe -active-namespaces
```

Machine-readable output:

```sh
go run ./platforms/android-termux/cmd/compat-probe -active-namespaces -json
```

## Current device evidence

On the tested unrooted Termux app, `unshare --user --map-root-user true`
returned `Invalid argument`; mount and PID namespace attempts returned
`Operation not permitted`. The planner should therefore select no native
mount/PID namespace backend for that environment. A PRoot rootfs view is only
selected if the executable is actually discoverable in PATH.

## What this does not do yet

- It does not modify Moby's daemon/containerd/OCI runtime execution path.
- It does not create a container or emulate a kernel namespace.
- It does not silently downgrade a requested isolated container to a normal
  process.
- It does not prove mount, bridge/NAT, cgroup, storage-driver, or OCI lifecycle
  support.

## Next integration milestone

Connect this policy to a dedicated Android runtime adapter at the daemon/runtime
boundary. Every container request must declare required isolation features.
The adapter may use a userspace rootfs view only for explicitly non-isolated
workloads; otherwise it must return a clear unsupported-feature error. Keep
upstream Linux behavior unchanged.
