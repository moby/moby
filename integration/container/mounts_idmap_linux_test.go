package container

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/api/pkg/stdcopy"
	containertypes "github.com/moby/moby/api/types/container"
	mounttypes "github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/client"
	"github.com/moby/moby/client/pkg/versions"
	"github.com/moby/moby/v2/integration/internal/container"
	"github.com/moby/moby/v2/pkg/parsers/kernel"
	"github.com/moby/sys/mount"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
	"gotest.tools/v3/poll"
	"gotest.tools/v3/skip"
)

// idmapRealImagesEnv, when set to a non-empty value, makes
// TestContainerBindMountIDMapped run the real postgres, redis and nginx
// images, pulled from their registry, in place of the images it builds from
// busybox. Those need network access to a registry that may rate limit
// anonymous pulls, which is why they are not run by default.
const idmapRealImagesEnv = "TEST_INTEGRATION_IDMAP_REAL_IMAGES"

// idmapTestImage describes an image built from busybox that stands for the
// behavior of a family of real images, without needing to pull one.
type idmapTestImage struct {
	// tag is the reference the image is committed under.
	tag string
	// setup is a shell script, run as root in a busybox container, that
	// prepares the image's filesystem.
	setup string
	// changes are Dockerfile instructions applied when committing.
	changes []string
}

var (
	// idmapServiceImage stands for the official database images (postgres,
	// redis): it starts as root, creates its data directory owned by a
	// service user, and its entrypoint switches to that user, as the
	// entrypoint of those images does, unless it already runs unprivileged.
	// The service process writes /data/ready through the mount.
	idmapServiceImage = idmapTestImage{
		tag: "idmap-test-service:latest",
		setup: `set -e
addgroup -g 999 svc
adduser -D -H -u 999 -G svc -s /bin/sh svc
mkdir /data
chown svc:svc /data
cat > /entrypoint.sh <<-'EOF'
	#!/bin/sh
if [ "$(id -u)" = 0 ]; then
	exec su -s /bin/sh svc -c 'exec /serve.sh'
fi
exec /serve.sh
EOF
cat > /serve.sh <<-'EOF'
	#!/bin/sh
echo started > /data/ready
exec sleep 3600
EOF
chmod +x /entrypoint.sh /serve.sh`,
		changes: []string{`ENTRYPOINT ["/entrypoint.sh"]`, `CMD ["sleep", "3600"]`},
	}

	// idmapWebImage stands for nginx: the content directory is owned by
	// root, and the daemon cannot tell which user the workers will switch
	// to (the "www" user would come from the web server's configuration),
	// so a user that needs to read the content has to be named.
	idmapWebImage = idmapTestImage{
		tag: "idmap-test-web:latest",
		setup: `set -e
addgroup -g 101 www
adduser -D -H -u 101 -G www -s /bin/sh www
mkdir -p /srv/www`,
		// The build container's command must not be inherited.
		changes: []string{`CMD ["sleep", "3600"]`},
	}
)

// buildIDMapTestImage commits img from a busybox container and removes it
// when the test ends.
func buildIDMapTestImage(ctx context.Context, t *testing.T, apiClient client.APIClient, img idmapTestImage) string {
	t.Helper()

	id := container.Create(ctx, t, apiClient,
		container.WithImage("busybox"),
		container.WithCmd("sh", "-c", img.setup),
	)
	defer func() {
		_, err := apiClient.ContainerRemove(ctx, id, client.ContainerRemoveOptions{Force: true})
		assert.Check(t, err)
	}()
	_, err := apiClient.ContainerStart(ctx, id, client.ContainerStartOptions{})
	assert.NilError(t, err)
	poll.WaitOn(t, container.IsSuccessful(ctx, apiClient, id), poll.WithTimeout(time.Minute))

	_, err = apiClient.ContainerCommit(ctx, id, client.ContainerCommitOptions{
		Reference: img.tag,
		Changes:   img.changes,
	})
	assert.NilError(t, err)
	t.Cleanup(func() {
		_, err := apiClient.ImageRemove(context.WithoutCancel(ctx), img.tag, client.ImageRemoveOptions{Force: true})
		assert.Check(t, err)
	})
	return img.tag
}

// TestContainerBindMountIDMapped runs containers with an id-mapped bind mount
// whose source belongs to a host user that none of the images know. Inside the
// container, the source must appear owned by the user that needs it.
// Everything the container writes through the mount must land on the host
// owned by the source's owner.
//
// The images are built from busybox, and reproduce the behaviors of the real
// images that motivate the feature: services that start as root and switch to
// a service user owning their data directory, and web servers whose workers
// run as a user the image doesn't reveal. Set TEST_INTEGRATION_IDMAP_REAL_IMAGES
// to run the cases that have a real image (postgres, redis and nginx) on
// those instead, which requires being able to pull them.
//
// The comment on each case is the equivalent docker CLI invocation, using
// the bind-idmap mount option, with the real image.
func TestContainerBindMountIDMapped(t *testing.T) {
	skip.If(t, testEnv.IsRemoteDaemon)
	skip.If(t, testEnv.IsRootless, "id-mapped mounts require a rootful daemon")
	skip.If(t, testEnv.IsNonRootClient, "skipping test that requires root on client side")
	skip.If(t, versions.LessThan(testEnv.DaemonAPIVersion(), "1.57"), "requires API v1.57")
	skip.If(t, !kernel.CheckKernelVersion(6, 3, 0), "id-mapped tmpfs mounts require kernel 6.3")

	ctx := setupTest(t)
	apiClient := testEnv.APIClient()

	realImages := os.Getenv(idmapRealImagesEnv) != ""

	// Neither an image user nor inside the userns-remap range, so ownership
	// seen in the container can only come from the mapping.
	const hostOwner = 3000

	const (
		postgresImage          = "postgres:17-alpine@sha256:f9cf3e1f0066f0eb0c48707d864f0ac5941e9ff454a072077d97a4d278d07d73"
		redisImage             = "redis:7-alpine@sha256:7f7d30b7fdd09467bac58198a1f166dd69789d348d4fe859cccb20e0cf287fbe"
		nginxImage             = "nginx:1.30-alpine@sha256:8eb04fe3b385090e9aa02961f77398ad09b6bf33ab07f6669a5bb7acce22c0d3"
		nginxUnprivilegedImage = "nginxinc/nginx-unprivileged:1.30-alpine@sha256:f5116ed4606f3eb015dd4a8e28cb9b351476dc0ad4bc6e9f93b19cec130cdf03"
	)

	// The images built from busybox are only needed when they are used.
	var serviceImage, webImage string
	if !realImages {
		serviceImage = buildIDMapTestImage(ctx, t, apiClient, idmapServiceImage)
		webImage = buildIDMapTestImage(ctx, t, apiClient, idmapWebImage)
	}

	type execCheck struct {
		cmd    []string
		stdout string
		// fails expects the command to fail instead.
		fails bool
	}

	// variant is how a case runs: with the image built from busybox or with
	// the real image.
	type variant struct {
		config *containertypes.Config
		// ready is retried until it succeeds before running checks.
		ready  []string
		checks []execCheck
		// created lists paths, relative to the mount source, that the
		// container must have written through the mount.
		created []string
	}

	// A service writing its data directory as the user running it.
	serviceChecks := func(owner string) []execCheck {
		return []execCheck{
			{cmd: []string{"stat", "-c", "%U:%G", "/data"}, stdout: owner},
			{cmd: []string{"stat", "-c", "%U:%G", "/data/ready"}, stdout: owner},
		}
	}
	serviceReady := []string{"test", "-f", "/data/ready"}

	// The entrypoint's temporary server used during initialization only
	// listens on the unix socket.
	postgresReady := []string{"pg_isready", "-U", "postgres", "-h", "127.0.0.1"}
	postgresChecks := []execCheck{
		{cmd: []string{"stat", "-c", "%U:%G", "/var/lib/postgresql/data"}, stdout: "postgres:postgres"},
		{cmd: []string{"psql", "-U", "postgres", "-tAc", "CREATE TABLE t AS SELECT 42 AS x"}, stdout: "SELECT 1"},
		{cmd: []string{"psql", "-U", "postgres", "-tAc", "SELECT x FROM t"}, stdout: "42"},
	}
	redisReady := []string{"redis-cli", "ping"}
	redisChecks := []execCheck{
		{cmd: []string{"stat", "-c", "%U:%G", "/data"}, stdout: "redis:redis"},
		{cmd: []string{"redis-cli", "set", "greeting", "hello"}, stdout: "OK"},
		{cmd: []string{"redis-cli", "save"}, stdout: "OK"},
	}

	// A site private to its owner, as written with a umask of 077.
	privateSite := func(t *testing.T, src string) {
		assert.NilError(t, os.Chmod(src, 0o700))
		index := filepath.Join(src, "index.html")
		assert.NilError(t, os.WriteFile(index, []byte("hello from the host\n"), 0o600))
		assert.NilError(t, os.Chown(index, hostOwner, hostOwner))
	}

	matchUser := &mounttypes.BindOptions{IDMapping: &mounttypes.IDMapping{Source: mounttypes.IDMappingSourceMatchUser}}
	matchUserAs := func(user string) *mounttypes.BindOptions {
		return &mounttypes.BindOptions{IDMapping: &mounttypes.IDMapping{Source: mounttypes.IDMappingSourceMatchUser, User: user}}
	}

	// The busybox cases have no real image: they run the same way in both
	// modes.
	nonRootVariant := &variant{
		config: &containertypes.Config{Image: "busybox", User: "1000:1000", Cmd: []string{"top"}},
		checks: []execCheck{
			{cmd: []string{"stat", "-c", "%u:%g", "/app"}, stdout: "1000:1000"},
			{cmd: []string{"sh", "-c", "echo hi > /app/new.txt && stat -c %u:%g /app/new.txt"}, stdout: "1000:1000"},
		},
		created: []string{"new.txt"},
	}
	rootVariant := &variant{
		config: &containertypes.Config{Image: "busybox", Cmd: []string{"top"}},
		checks: []execCheck{
			{cmd: []string{"stat", "-c", "%u:%g", "/work"}, stdout: "0:0"},
			{cmd: []string{"sh", "-c", "mkdir /work/dist && echo bin > /work/dist/app && stat -c %u:%g /work/dist/app"}, stdout: "0:0"},
		},
		created: []string{"dist/app"},
	}

	// A case without a variant for a mode is not run in that mode.
	tests := []struct {
		name string
		// setup prepares the mount source before the container starts.
		setup func(t *testing.T, src string)
		// mount gets the per-case source directory as its Source.
		mount mounttypes.Mount
		// realTarget is the mount's Target with the real image, when it
		// differs from the one with the image built from busybox.
		realTarget string
		// busybox is the variant run with the image built from busybox, and
		// real the one run with the real image.
		busybox, real *variant
	}{
		{
			// docker run -d -u 1000:1000 --mount type=bind,src=$SRC,dst=/app,bind-idmap busybox top
			name: "non-root user",
			mount: mounttypes.Mount{
				Type:        mounttypes.TypeBind,
				Target:      "/app",
				BindOptions: matchUser,
			},
			busybox: nonRootVariant, real: nonRootVariant,
		},
		{
			// docker run -d --mount type=bind,src=$SRC,dst=/work,bind-idmap busybox top
			name: "root user",
			mount: mounttypes.Mount{
				Type:        mounttypes.TypeBind,
				Target:      "/work",
				BindOptions: matchUser,
			},
			busybox: rootVariant, real: rootVariant,
		},
		{
			// docker run -d -e POSTGRES_HOST_AUTH_METHOD=trust \
			//   --mount type=bind,src=$SRC,dst=/var/lib/postgresql/data,bind-idmap \
			//   postgres:17-alpine
			//
			// Like most official database images, postgres starts as root and
			// switches to its service user, and creates its data directory
			// owned by that user. The plain option is expected to work without
			// the user knowing that.
			name:       "service default user",
			realTarget: "/var/lib/postgresql/data",
			mount: mounttypes.Mount{
				Type:        mounttypes.TypeBind,
				Target:      "/data",
				BindOptions: matchUser,
			},
			busybox: &variant{
				config:  &containertypes.Config{Image: "service"},
				ready:   serviceReady,
				checks:  serviceChecks("svc:svc"),
				created: []string{"ready"},
			},
			real: &variant{
				config: &containertypes.Config{Image: postgresImage, Env: []string{"POSTGRES_HOST_AUTH_METHOD=trust"}},
				ready:  postgresReady,
				checks: postgresChecks,
				// The data directory is not /data for postgres.
				created: []string{"PG_VERSION"},
			},
		},
		{
			// docker run -d -e POSTGRES_HOST_AUTH_METHOD=trust \
			//   --mount type=bind,src=$SRC,dst=/var/lib/postgresql/data,bind-idmap=match-user:postgres \
			//   postgres:17-alpine
			name:       "service explicit user",
			realTarget: "/var/lib/postgresql/data",
			mount: mounttypes.Mount{
				Type:        mounttypes.TypeBind,
				Target:      "/data",
				BindOptions: matchUserAs("svc"),
			},
			busybox: &variant{
				config:  &containertypes.Config{Image: "service"},
				ready:   serviceReady,
				checks:  serviceChecks("svc:svc"),
				created: []string{"ready"},
			},
			real: &variant{
				config:  &containertypes.Config{Image: postgresImage, Env: []string{"POSTGRES_HOST_AUTH_METHOD=trust"}},
				ready:   postgresReady,
				checks:  postgresChecks,
				created: []string{"PG_VERSION"},
			},
		},
		{
			// docker run -d -u 1000:1000 -e POSTGRES_HOST_AUTH_METHOD=trust \
			//   --mount type=bind,src=$SRC,dst=/var/lib/postgresql/data,bind-idmap \
			//   postgres:17-alpine
			//
			// The image also runs as an arbitrary user, which then has to own
			// the data directory. The plain option must target the running user
			// rather than the owner of the data directory in the image.
			name:       "service arbitrary user",
			realTarget: "/var/lib/postgresql/data",
			mount: mounttypes.Mount{
				Type:        mounttypes.TypeBind,
				Target:      "/data",
				BindOptions: matchUser,
			},
			busybox: &variant{
				config: &containertypes.Config{Image: "service", User: "1000:1000"},
				ready:  serviceReady,
				checks: []execCheck{
					{cmd: []string{"stat", "-c", "%u:%g", "/data"}, stdout: "1000:1000"},
					{cmd: []string{"stat", "-c", "%u:%g", "/data/ready"}, stdout: "1000:1000"},
				},
				created: []string{"ready"},
			},
			real: &variant{
				config: &containertypes.Config{
					Image: postgresImage,
					User:  "1000:1000",
					Env:   []string{"POSTGRES_HOST_AUTH_METHOD=trust"},
				},
				ready: postgresReady,
				checks: []execCheck{
					{cmd: []string{"stat", "-c", "%u:%g", "/var/lib/postgresql/data"}, stdout: "1000:1000"},
					{cmd: []string{"psql", "-U", "postgres", "-tAc", "CREATE TABLE t AS SELECT 42 AS x"}, stdout: "SELECT 1"},
					{cmd: []string{"psql", "-U", "postgres", "-tAc", "SELECT x FROM t"}, stdout: "42"},
				},
				created: []string{"PG_VERSION"},
			},
		},
		{
			// docker run -d --mount type=bind,src=$SRC,dst=/data,bind-idmap redis:7-alpine
			//
			// Like postgres, redis starts as root and switches to its service
			// user. This is the same behavior as the "service default user"
			// case with another real image.
			name: "redis default user",
			mount: mounttypes.Mount{
				Type:        mounttypes.TypeBind,
				Target:      "/data",
				BindOptions: matchUser,
			},
			real: &variant{
				config:  &containertypes.Config{Image: redisImage},
				ready:   redisReady,
				checks:  redisChecks,
				created: []string{"dump.rdb"},
			},
		},
		{
			// docker run -d --mount type=bind,src=$SRC,dst=/data,bind-idmap=match-user:redis redis:7-alpine
			name: "redis explicit user",
			mount: mounttypes.Mount{
				Type:        mounttypes.TypeBind,
				Target:      "/data",
				BindOptions: matchUserAs("redis"),
			},
			real: &variant{
				config:  &containertypes.Config{Image: redisImage},
				ready:   redisReady,
				checks:  redisChecks,
				created: []string{"dump.rdb"},
			},
		},
		{
			// docker run -d --mount type=bind,src=$SRC,dst=/usr/share/nginx/html,readonly,bind-idmap=match-user:nginx nginx:1.30-alpine
			//
			// The plain option cannot serve this site, so the user has to be
			// named. nginx starts as root and serves files from worker
			// processes that switch to the user named in nginx.conf, which the
			// daemon cannot see. Unlike a database's data directory, the
			// content directory comes from the nginx package owned by root.
			// The plain option would therefore map the site's owner to root,
			// and the workers would get 403 Forbidden.
			name:       "web explicit user",
			realTarget: "/usr/share/nginx/html",
			setup:      privateSite,
			mount: mounttypes.Mount{
				Type:        mounttypes.TypeBind,
				Target:      "/srv/www",
				ReadOnly:    true,
				BindOptions: matchUserAs("www"),
			},
			busybox: &variant{
				config: &containertypes.Config{Image: "web", Cmd: []string{"sleep", "3600"}},
				// What a worker switching to that user does.
				checks: []execCheck{
					{cmd: []string{"su", "-s", "/bin/sh", "www", "-c", "cat /srv/www/index.html"}, stdout: "hello from the host"},
				},
			},
			real: &variant{
				config: &containertypes.Config{Image: nginxImage},
				// The master process writes its pid file after binding the listen
				// sockets.
				ready: []string{"test", "-s", "/run/nginx.pid"},
				checks: []execCheck{
					{cmd: []string{"wget", "-qO-", "http://127.0.0.1/"}, stdout: "hello from the host"},
				},
			},
		},
		{
			// docker run -d --mount type=bind,src=$SRC,dst=/srv/www,readonly,bind-idmap web sleep 3600
			//
			// The counterpart of "web explicit user": nothing in the image
			// tells the daemon about the user the content has to be readable
			// by, so the plain option presents the site's owner as root, and
			// the unprivileged user can't read what is private to that owner.
			name:  "web default user needs naming",
			setup: privateSite,
			mount: mounttypes.Mount{
				Type:        mounttypes.TypeBind,
				Target:      "/srv/www",
				ReadOnly:    true,
				BindOptions: matchUser,
			},
			busybox: &variant{
				config: &containertypes.Config{Image: "web", Cmd: []string{"sleep", "3600"}},
				checks: []execCheck{
					{cmd: []string{"stat", "-c", "%u:%g", "/srv/www/index.html"}, stdout: "0:0"},
					{cmd: []string{"su", "-s", "/bin/sh", "www", "-c", "cat /srv/www/index.html"}, fails: true},
				},
			},
		},
		{
			// docker run -d --mount type=bind,src=$SRC,dst=/usr/share/nginx/html,readonly,bind-idmap nginxinc/nginx-unprivileged:1.30-alpine
			//
			// This image runs nginx as a non-root user from the start, so the
			// plain option serves the site.
			name:       "web unprivileged default user",
			realTarget: "/usr/share/nginx/html",
			setup:      privateSite,
			mount: mounttypes.Mount{
				Type:        mounttypes.TypeBind,
				Target:      "/srv/www",
				ReadOnly:    true,
				BindOptions: matchUser,
			},
			busybox: &variant{
				config: &containertypes.Config{Image: "web", User: "www", Cmd: []string{"sleep", "3600"}},
				checks: []execCheck{
					{cmd: []string{"cat", "/srv/www/index.html"}, stdout: "hello from the host"},
				},
			},
			real: &variant{
				config: &containertypes.Config{Image: nginxUnprivilegedImage},
				ready:  []string{"test", "-s", "/tmp/nginx.pid"},
				checks: []execCheck{
					{cmd: []string{"wget", "-qO-", "http://127.0.0.1:8080/"}, stdout: "hello from the host"},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			v := tc.busybox
			if realImages {
				v = tc.real
			}
			// Cases without a variant for this mode are only meaningful for
			// the other one: they exercise the same daemon behavior as
			// another case with a different image.
			skip.If(t, v == nil, "no variant for this set of images")

			// The case's Image names an image built from busybox.
			config := *v.config
			switch config.Image {
			case "service":
				config.Image = serviceImage
			case "web":
				config.Image = webImage
			}

			if _, err := apiClient.ImageInspect(ctx, config.Image); cerrdefs.IsNotFound(err) {
				rdr, err := apiClient.ImagePull(ctx, config.Image, client.ImagePullOptions{})
				assert.NilError(t, err)
				assert.NilError(t, rdr.Wait(ctx))
			}

			// The filesystem backing the temp dir may not support id-mapped
			// mounts (overlayfs does not), so give each case its own tmpfs.
			src := t.TempDir()
			assert.NilError(t, mount.Mount("tmpfs", src, "tmpfs", fmt.Sprintf("uid=%d,gid=%d,mode=0755", hostOwner, hostOwner)))
			t.Cleanup(func() { assert.Check(t, mount.Unmount(src)) })
			if tc.setup != nil {
				tc.setup(t, src)
			}

			m := tc.mount
			m.Source = src
			if realImages && tc.realTarget != "" {
				m.Target = tc.realTarget
			}
			ctr, err := apiClient.ContainerCreate(ctx, client.ContainerCreateOptions{
				Config: &config,
				HostConfig: &containertypes.HostConfig{
					Mounts: []mounttypes.Mount{m},
					// Test directories are not labeled for SELinux.
					SecurityOpt: []string{"label=disable"},
				},
			})
			assert.NilError(t, err)

			// Runs after the logs are collected, and before the source is
			// unmounted, even if the case fails before removing it.
			t.Cleanup(func() {
				_, err := apiClient.ContainerRemove(context.WithoutCancel(ctx), ctr.ID, client.ContainerRemoveOptions{Force: true})
				if err != nil && !cerrdefs.IsNotFound(err) {
					assert.Check(t, err)
				}
			})

			// Entrypoint failures only show up in the container's output.
			t.Cleanup(func() {
				if !t.Failed() {
					return
				}
				logs, err := apiClient.ContainerLogs(ctx, ctr.ID, client.ContainerLogsOptions{ShowStdout: true, ShowStderr: true})
				if err != nil {
					t.Logf("failed to get container logs: %v", err)
					return
				}
				defer logs.Close()
				var out bytes.Buffer
				_, _ = stdcopy.StdCopy(&out, &out, logs)
				t.Logf("container logs:\n%s", out.String())
			})

			_, err = apiClient.ContainerStart(ctx, ctr.ID, client.ContainerStartOptions{})
			assert.NilError(t, err)

			if v.ready != nil {
				poll.WaitOn(t, func(poll.LogT) poll.Result {
					res, err := container.Exec(ctx, apiClient, ctr.ID, v.ready)
					if err != nil {
						return poll.Error(err)
					}
					if res.ExitCode != 0 {
						return poll.Continue("%q: %s", v.ready, res.Combined())
					}
					return poll.Success()
				}, poll.WithTimeout(time.Minute))
			}

			for _, check := range v.checks {
				res := container.ExecT(ctx, t, apiClient, ctr.ID, check.cmd)
				if check.fails {
					assert.Check(t, res.ExitCode != 0, "%q should fail: %s", check.cmd, res.Combined())
					continue
				}
				res.AssertSuccess(t)
				assert.Check(t, is.Equal(strings.TrimSpace(res.Stdout()), check.stdout), "%q", check.cmd)
			}

			// Stop all writes to the source before inspecting it.
			_, err = apiClient.ContainerRemove(ctx, ctr.ID, client.ContainerRemoveOptions{Force: true})
			assert.NilError(t, err)

			for _, p := range v.created {
				_, err := os.Stat(filepath.Join(src, p))
				assert.Check(t, err)
			}

			var notOwned []string
			err = filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				st := info.Sys().(*syscall.Stat_t)
				if st.Uid != hostOwner || st.Gid != hostOwner {
					notOwned = append(notOwned, fmt.Sprintf("%s (%d:%d)", path, st.Uid, st.Gid))
				}
				return nil
			})
			assert.NilError(t, err)
			assert.Check(t, is.Len(notOwned, 0), "not owned by %d:%d on the host", hostOwner, hostOwner)
		})
	}
}
