# OCI foundations

Implemented in the Android/Termux branch:

- Docker-style image reference parsing.
- OCI layout initialization and validation.
- SHA-256 verified content-addressed blob storage.
- OCI manifest/index descriptor handling and platform selection.
- HTTPS registry manifest/config/layer download with Bearer-token challenge support.
- Configurable per-blob and total download limits.
- ARM64-targeted pull CLI at `cmd/oci-pull`.

Pull an image from the repository root:

    go run ./platforms/android-termux/cmd/oci-pull -image docker.io/library/alpine:latest -platform linux/arm64 -layout "$HOME/.local/share/termux-engine/oci"

Not implemented yet:

- Unpacking downloaded layers into a root filesystem.
- Scanning ELF binaries, dynamic interpreters, scripts and package metadata inside layers.
- Connecting OCI images to the Termux Engine process supervisor.
- A rootfs execution backend for PRoot/QEMU workloads.
- OCI lifecycle, mounts, network namespaces, cgroups or a Docker-compatible container security boundary.

A successful image pull proves only that the image content was downloaded and verified. It does not prove that the image can be started.
