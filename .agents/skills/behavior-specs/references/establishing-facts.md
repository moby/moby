# Establishing what the daemon does

Settle facts yourself, before you ask the user about what the daemon does. Read the code first,
then run a daemon wherever reading leaves the outcome open, and wherever a run is cheap. A run
settles a claim that a reading of the code makes look symmetric.

Reading:

- The code on the main branch is what counts. A maintenance branch or a release tag can differ.
  Trace a request from its router in `daemon/server/router` to the daemon and the component code,
  and back out to the response.
- The status of an error response follows from how the error is typed, with the types of
  `github.com/containerd/errdefs`, and from how `daemon/server/httpstatus` maps the type to a
  status. An error that matches no type responds with 500.
- The documented behavior is in the Engine API reference (`api/openapi.yaml`, and the versioned
  pages on docs.docker.com), the API's version history (`api/docs/CHANGELOG.md`), the release
  notes, and the guides on docs.docker.com, whose source is the docker/docs repository. The commit
  that introduced a behavior, and its pull request, often state the intent.
- A component outside the daemon, such as swarmkit, a kernel subsystem or the Windows Host
  Networking Service, is part of the behavior. Read its code in the vendored copy, or in its own
  repository at the version that the main branch uses.

Running. Use a throwaway daemon, and remove every container, network and volume that you start:

- A released version:

  ```sh
  docker run -d --privileged --name spec-probe docker:<version>-dind
  docker exec spec-probe docker <command>
  docker rm -fv spec-probe
  ```

- The code of a branch: build it in the development container (`make shell`, then
  `hack/make.sh binary`), and start `dockerd` from the bundle in that container.
- A Swarm: start several such containers on one user-defined network, run `docker swarm init` in
  one and `docker swarm join` in the others.
- An API request that the CLI does not make: install curl in the container
  (`docker exec spec-probe apk add -q curl`) and send
  `curl --unix-socket /var/run/docker.sock http://localhost/v<API version>/<path>`. A daemon
  started with `--debug` logs each request that it handles, which shows the requests that a CLI
  command makes.

A container that runs the daemon this way boots no init system and has no package of the daemon.
It shows what the daemon's code does. Where the package, its service units or the host's services
can change the outcome, check the behavior on a host that meets the subsystem's definition of a
node.

A facility that a test or a run needs can usually be built:

- Hide a program with an overlay mount or with `PATH`.
- Block a kernel facility with a Linux security module, a seccomp filter or a module blacklist.
- Bring about a condition on demand with a failpoint in the daemon, or with a new one.
- Run a service, such as firewalld, in an image that has it installed, as CI does.
