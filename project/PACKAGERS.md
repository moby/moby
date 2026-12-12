# For Users

The Moby Project is widely packaged by many independent software distributors,
generally under the name 'docker' or 'docker.io.'

A non-exhuastive list of known software packagers and distributions includes:

- [Docker Inc. - Docker CE](https://docs.docker.com/engine/)
- [Mirantis - Mirantis Container Runtime](https://docs.mirantis.com/mcr/)
- [Microsoft - CBL-Mariner Linux](https://microsoft.github.io/CBL-Mariner/docs/)
- [AWS - Amazon Linux](https://aws.amazon.com/linux/)

# For Packagers

If you are looking to make Docker available on your favorite software
distribution, the following is for you. It summarizes the requirements for
building and running the Docker client and the Docker daemon.

## Package Name

If possible, your package should be called "docker". If that name is already
taken, a second choice is "docker-engine". Another possible choice is "docker.io".

## Official Build vs Distro Build

The Docker project maintains its own build and release toolchain. It is pretty
neat and entirely based on Docker (surprise!). This toolchain is the canonical
way to build Docker. We encourage you to give it a try, and if the circumstances
allow you to use it, we recommend that you do.

You might not be able to use the official build toolchain - usually because your
distribution has a toolchain and packaging policy of its own. We get it! Your
house, your rules. The rest of this document should give you the information you
need to package Docker your way, without denaturing it in the process.

## Build Dependencies

The Dockerfile contains the most up-to-date list of build-time dependencies.

### Go Dependencies

All Go dependencies to build the daemon and related binaries are vendored
under "./vendor". They are used by the official build, so the source of
truth for the current version of each dependency is whatever is in "./vendor".

If you would rather (or must, due to distro policy) package these dependencies
yourself, take a look at "go.mod" for an easy-to-parse list of the
exact version for each.

## Stripping Binaries

Please, please, please do not strip any compiled binaries. This is really
important.

In our own testing, stripping the resulting binaries sometimes results in a
binary that appears to work, but more often causes random panics, segfaults, and
other issues. Even if the binary appears to work, please don't strip.

See the following quotes from Dave Cheney, which explain this position better
from the upstream Golang perspective.

### [go issue #5855, comment #3](https://code.google.com/p/go/issues/detail?id=5855#c3)

> Super super important: Do not strip go binaries or archives. It isn't tested,
> often breaks, and doesn't work.

### [launchpad golang issue #1200255, comment #8](https://bugs.launchpad.net/ubuntu/+source/golang/+bug/1200255/comments/8)

> To quote myself: "Please do not strip Go binaries, it is not supported, not
> tested, is often broken, and doesn't do what you want"
>
> To unpack that a bit
>
> * not supported, as in, we don't support it, and recommend against it when
>   asked
> * not tested, we don't test stripped binaries as part of the build CI process
> * is often broken, stripping a go binary will produce anywhere from no, to
>   subtle, to outright execution failure, see above

### [launchpad golang issue #1200255, comment #13](https://bugs.launchpad.net/ubuntu/+source/golang/+bug/1200255/comments/13)

> To clarify my previous statements.
>
> * I do not disagree with the debian policy, it is there for a good reason
> * Having said that, it stripping Go binaries doesn't work, and nobody is
>   looking at making it work, so there is that.
>
> Thanks for patching the build formula.

## Building Docker

Please use our build script ("./hack/make.sh") for compilation.

### Static and dynamic builds

The build script makes two kinds of daemon binary:

* `./hack/make.sh binary` makes a statically linked `dockerd`. The build
  script sets the build tags `netgo`, `osusergo` and `static_build`, and links
  with `-extldflags -static`.
* `./hack/make.sh dynbinary` makes a dynamically linked `dockerd`. The build
  script removes the tags `netgo`, `osusergo` and `static_build`, and builds a
  position-independent executable (`-buildmode=pie`), except on Linux mips*
  and ppc64 (big-endian) and in a build with `-race`.

With the official build toolchain, `make binary` makes the static build and
`make dynbinary` makes the dynamic build. `docker buildx bake binary` makes the
static build, or the dynamic build with `DOCKER_STATIC=0`.

In a static build, `dockerd` uses the Go implementations of the DNS resolver
(`netgo`) and of user and group lookup (`osusergo`), which do not use the
C library. In a dynamic build, the Go runtime can use the C library for these.

Some features use cgo (`CGO_ENABLED=1`), and a build without cgo does not have
them: [embedded nftables](#embedded-nftables),
[reading logs from journald](#reading-logs-from-journald), the
[btrfs graph driver](#graph-drivers) and [project quotas](#project-quotas). The
official build enables cgo for both kinds of build. Embedded nftables and
reading logs from journald also link a shared library, so they need a dynamic
build.

### `DOCKER_BUILDTAGS`

`DOCKER_BUILDTAGS` adds build tags to the tags that the build script sets. The
sections below name the tags that select optional features.

To disable btrfs:
```bash
export DOCKER_BUILDTAGS='exclude_graphdriver_btrfs'
```

To disable zfs:
```bash
export DOCKER_BUILDTAGS='exclude_graphdriver_zfs'
```

NOTE: if you need to set more than one build tag, space separate them:
```bash
export DOCKER_BUILDTAGS='exclude_graphdriver_btrfs exclude_graphdriver_zfs'
```

### Embedded nftables

The nftables firewall backend (`--firewall-backend=nftables`) sends its rules
to the kernel in one of two ways:

* A daemon whose build embeds libnftables calls the libnftables library.
* A daemon whose build does not embed libnftables runs the `nft` program. If
  `nft` is not on the daemon's `PATH`, the daemon does not start when the
  nftables firewall backend is configured.

To embed libnftables, add the build tag `libnftables` to a dynamic build. This
needs cgo, libnftables and its development files (found with `pkg-config`) at
build time, and the libnftables shared library at run time. A static build
never embeds libnftables, even with the tag. The build script does not set
the tag.

Embed libnftables 1.1.7 or newer, or an older libnftables that has the fix
[`mnl: support RLIMIT_NOFILE soft limit > FD_SETSIZE`](https://git.netfilter.org/nftables/commit/?id=8d97995b030fb48a1cd2bd5f1a7c5bd18303c76e)
backported. With any other libnftables, the daemon can abort at random: the Go
runtime raises the daemon's soft limit of open files, so libnftables can get a
file descriptor numbered `FD_SETSIZE` (1024) or higher, which it does not
support. See [moby/moby#52873](https://github.com/moby/moby/issues/52873).

### Reading logs from journald

The journald logging driver (`--log-driver=journald`) writes container logs to
the systemd journal (systemd-journald) in every Linux build without the build
tag `exclude_logdriver_journald` ([logging drivers](#logging-drivers)). Reading
the logs back from the journal (`docker logs`) is a build feature:

* A daemon whose build has the feature reads container logs from the journal.
* A daemon whose build does not have the feature handles the journald driver
  like other drivers that cannot read logs: `docker logs` reads the daemon's
  local cache of the container's logs. If the container sets the log option
  `cache-disabled=true`, `docker logs` fails with "configured logging driver
  does not support reading".

The build tag is `journald`. The build script adds it when `pkg-config` finds
libsystemd. Set `EXCLUDE_AUTO_BUILDTAG_JOURNALD=1` to stop this. The feature
needs a dynamic build with cgo, libsystemd and its development files at build
time, and the libsystemd shared library at run time. A static build never has
the feature, even with the tag.

### Graph drivers

The graph drivers store images and container layers when the daemon does not
use the containerd image store. By default, the build includes every graph
driver for the target platform. A build tag removes a graph driver:

| Build tag                           | Removes                   | Platforms      |
|-------------------------------------|---------------------------|----------------|
| `exclude_graphdriver_btrfs`         | the btrfs driver          | Linux          |
| `exclude_graphdriver_fuseoverlayfs` | the fuse-overlayfs driver | Linux          |
| `exclude_graphdriver_overlay2`      | the overlay2 driver       | Linux          |
| `exclude_graphdriver_zfs`           | the zfs driver            | Linux, FreeBSD |

The btrfs driver also needs cgo and the kernel headers that
[Optional Dependencies](#optional-dependencies) lists. These tags do not change
the snapshotters of the containerd image store.

### Logging drivers

By default, the build includes every logging driver for the target platform.
Some of these drivers pull in large dependencies (such as cloud provider SDKs),
so removing them reduces the size of the daemon binary. A build tag removes a
logging driver. The `json-file` and `local` logging drivers have no such tag.

| Build tag                    | Removes             | Platforms      |
|------------------------------|---------------------|----------------|
| `exclude_logdriver_awslogs`  | the awslogs driver  | Linux, Windows |
| `exclude_logdriver_etwlogs`  | the etwlogs driver  | Windows        |
| `exclude_logdriver_fluentd`  | the fluentd driver  | Linux, Windows |
| `exclude_logdriver_gcplogs`  | the gcplogs driver  | Linux, Windows |
| `exclude_logdriver_gelf`     | the gelf driver     | Linux, Windows |
| `exclude_logdriver_journald` | the journald driver | Linux          |
| `exclude_logdriver_splunk`   | the splunk driver   | Linux, Windows |
| `exclude_logdriver_syslog`   | the syslog driver   | Linux, Windows |

To remove the awslogs and gcplogs logging drivers:
```bash
export DOCKER_BUILDTAGS='exclude_logdriver_awslogs exclude_logdriver_gcplogs'
```

### Project quotas

Project quotas on the filesystem of the daemon's data root (`--data-root`, by
default `/var/lib/docker`) limit the disk use of a container or a volume. They
are used by:

* the `size` storage option of the overlay2 graph driver (on xfs mounted with
  `pquota`) and of the vfs graph driver, as a daemon option
  (`--storage-opt overlay2.size`, `--storage-opt vfs.size`) or per container
  (`docker run --storage-opt size=...`);
* the `size` option of the `local` volume driver (`docker volume create -o
  size=...`).

The build tag `exclude_disk_quota` removes project quota support. A build
without cgo does not have it either. Project quota support needs the Linux
kernel headers (`linux/quota.h`, `linux/dqblk_xfs.h`) at build time.

### Embedded containerd

The daemon can run containerd in its own process, an experimental mode. The
build tag `no_embedded_containerd` removes it.

### Build tags the build script always sets

`./hack/make.sh` always sets these tags, in addition to the
[static build](#static-and-dynamic-builds) tags:

* `grpcnotrace` removes gRPC's `golang.org/x/net/trace` support, to make the
  binary smaller.
* `nri_no_wasm` removes support for NRI plugins compiled to WebAssembly. The
  daemon logs a warning and does not start a pre-installed NRI plugin that is a
  WebAssembly module.

On Windows, `./hack/make.sh` does not set `netgo`, so that `dockerd` uses the
Windows resolver.

### Other build tags

Vendored modules read other build tags (for example `no_grpc` and `no_rdt`).
The build script does not set them, and this document does not cover them. The
tag `tools` (in `man/tools.go`) only pins the versions of build tools.

## System Dependencies

### Runtime Dependencies

To function properly, the Docker daemon needs the following software to be
installed and available at runtime:

* containerd version 1.6.22 or later
  * containerd versions 1.7.0 through 1.7.2 are incompatible
* iptables version 1.4 or later
* nft, for the nftables firewall backend in a build without
  [embedded nftables](#embedded-nftables)
* procps (or similar provider of a "ps" executable)
* e2fsprogs version 1.4.12 or later (in use: mkfs.ext4, tune2fs)
* xfsprogs (in use: mkfs.xfs)
* XZ Utils version 4.9 or later
* pigz (optional)

A dynamic build also needs the shared libraries of the optional features it
includes:

* libnftables, in a build with [embedded nftables](#embedded-nftables)
* libsystemd, in a build that can
  [read logs from journald](#reading-logs-from-journald)

Additionally, the Docker client needs the following software to be installed and
available at runtime:

* Git version 1.7 or later

### Kernel Requirements

The Docker daemon has very specific kernel requirements. Most pre-packaged
kernels already include the necessary options enabled. If you are building your
own kernel, you should check out `contrib/check-config.sh`.

Note that in client mode, there are no specific kernel requirements, and that
the client will even run on alternative platforms such as Mac OS X / Darwin.

### Optional Dependencies

Some of Docker's features are activated by using optional command-line flags or
by having support for them in the kernel or userspace. A few examples include:

* BTRFS graph driver (requires suitable kernel headers: `linux/btrfs.h` and `linux/btrfs_tree.h`, present in 4.12+; and BTRFS support enabled in the kernel)
* ZFS graph driver (requires userspace zfs-utils and a corresponding kernel module)
* fuse-overlayfs graph driver (requires the fuse-overlayfs program)

## Daemon Init Script

Docker expects to run as a daemon at machine startup. Your package will need to
include a script for your distro's process supervisor of choice. Be sure to
check out the "contrib/init" folder in case a suitable init script already
exists.

In general, Docker should be run as root, similar to the following:

```bash
dockerd
```

Generally, it is encouraged that additional configuration be placed in
`/etc/docker/daemon.json`.
