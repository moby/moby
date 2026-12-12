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
building and running the Docker daemon.

## Package Name

If possible, your package should be called "docker". If that name is already
taken, a second choice is "docker-engine". Another possible choice is "docker.io".

## Official Build vs Distro Build

The Docker project maintains its own build and release toolchain, based on
Docker. This toolchain is the canonical way to build Docker. If the
circumstances allow you to use it, we recommend that you do.

You might not be able to use the official build toolchain - usually because your
distribution has a toolchain and packaging policy of its own. The rest of this
document should give you the information you need to package Docker your way,
without denaturing it in the process.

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

You can strip the compiled binaries, for example with strip(1). The Go
toolchain bugs that once broke stripped binaries were fixed long ago; see
[Stripping Go ELF binaries is safe](https://honnef.co/articles/stripping-go-elf-binaries-is-safe/).
A stripped binary loses the debug information that debuggers use, but its
panics still print full stack traces.

## Building Docker

Please use our build script ("./hack/make.sh") for compilation.

### `DOCKER_BUILDTAGS`

There are build tags for disabling graphdrivers, if necessary. By default,
support for all graphdrivers are built in.

To disable btrfs:
```bash
export DOCKER_BUILDTAGS='exclude_graphdriver_btrfs'
```

To disable zfs:
```bash
export DOCKER_BUILDTAGS='exclude_graphdriver_zfs'
```

There are also build tags for disabling logging drivers. Some of these drivers
pull in large dependencies (such as cloud provider SDKs), so excluding them
reduces the size of the daemon binary. By default, all logging drivers that
are supported on the platform are built in. The `json-file` and `local`
logging drivers cannot be excluded.

| Build tag                    | Logging driver excluded |
|------------------------------|-------------------------|
| `exclude_logdriver_awslogs`  | `awslogs`               |
| `exclude_logdriver_etwlogs`  | `etwlogs` (Windows)     |
| `exclude_logdriver_fluentd`  | `fluentd`               |
| `exclude_logdriver_gcplogs`  | `gcplogs`               |
| `exclude_logdriver_gelf`     | `gelf`                  |
| `exclude_logdriver_journald` | `journald` (Linux)      |
| `exclude_logdriver_splunk`   | `splunk`                |
| `exclude_logdriver_syslog`   | `syslog`                |

To disable the awslogs and gcplogs logging drivers:
```bash
export DOCKER_BUILDTAGS='exclude_logdriver_awslogs exclude_logdriver_gcplogs'
```

Using an excluded logging driver fails with a "no log driver named ... is
registered" error, and the driver is not listed in the output of `docker info`.

NOTE: if you need to set more than one build tag, space separate them:
```bash
export DOCKER_BUILDTAGS='exclude_graphdriver_btrfs exclude_graphdriver_zfs'
```

## System Dependencies

### Runtime Dependencies

To function properly, the Docker daemon needs the following software to be
installed and available at runtime:

* containerd version 1.6.22 or later
  * containerd versions 1.7.0 through 1.7.2 are incompatible
* iptables version 1.4 or later
* procps (or similar provider of a "ps" executable)
* e2fsprogs version 1.4.12 or later (in use: mkfs.ext4, tune2fs)
* xfsprogs (in use: mkfs.xfs)
* XZ Utils version 4.9 or later
* pigz (optional)
* Git version 2.12 or later (optional; used when a build fetches a Git
  repository)

### Kernel Requirements

The Docker daemon has very specific kernel requirements. Most pre-packaged
kernels already include the necessary options enabled. If you are building your
own kernel, you should check out `contrib/check-config.sh`.

### Optional Dependencies

Some of Docker's features are activated by using optional command-line flags or
by having support for them in the kernel or userspace. A few examples include:

* BTRFS graph driver (requires suitable kernel headers: `linux/btrfs.h` and `linux/btrfs_tree.h`, present in 4.12+; and BTRFS support enabled in the kernel)
* ZFS graph driver (requires userspace zfs-utils and a corresponding kernel module)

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
