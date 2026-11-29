# Per-application compatibility detector

The appcompat package classifies each declared application component separately.
A mixed app can therefore contain native components and userspace-compatible
components. The classifier is conservative and returns unsupported when it
cannot establish a viable backend.

## Current modes

- **native**: execute an Android-compatible ARM64 process inside the existing
  Termux app sandbox.
- **userspace-compat**: use a userspace root filesystem/path layer such as
  PRoot, and optionally QEMU user-mode for CPU instruction translation. This
  does not emulate Linux kernel features and is not container isolation.
- **unsupported**: required architecture, libc, Android package-manager access,
  or kernel/privilege feature is unavailable or unproven.

## Component types currently recognized

- static-web
- node
- linux-elf
- android-apk
- oci-image (metadata only; it must be inspected into its executable components)

The detector reads the manifest's declared OS, architecture, libc and kernel
requirements. It checks whether Node.js, PRoot and QEMU user-mode executables
are present. Kernel requirements such as mounts, namespaces, cgroups,
host-network administration, kernel modules, privileged mode and seccomp
profiles fail closed on the unrooted Termux target.

## Run the probe

From the repository root:

    go run ./platforms/android-termux/cmd/app-compat-probe -manifest platforms/android-termux/appcompat/example-app.json

The command prints detected host information and a per-component decision.
Exit status 3 means at least one component is unsupported.

## Important limits

This is a manifest-driven first increment, not a universal binary analyzer.
A metadata-only scan cannot reliably infer every dynamic library, syscall,
filesystem assumption, service dependency, or runtime behavior of arbitrary
software. The next detector increment must inspect OCI image indexes/manifests,
config, layers, ELF headers/interpreters, script shebangs, package metadata,
ports, health checks and declared volumes, then run a bounded smoke test.

The runtime must not silently change an unsupported app into an ordinary host
process. Native and PRoot processes have no per-app kernel isolation in this
environment. Do not install untrusted apps under this model as if they were
secure containers; only run apps the device owner trusts.
