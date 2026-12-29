"""Tests of tools/settings.py: the daemon and cluster settings that it reads from Go
sources, and that its check fails for a setting that conf.py does not classify and for a
classification of a setting that no longer exists."""

import contextlib
import io
import re
import sys
import tempfile
import textwrap
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1] / "tools"
sys.path.insert(0, str(TOOLS))
import settings

#: The Go sources of a fixture repository, by path.
SOURCES = {
    "go.mod": "module example.com/repo // the fixture\n\ngo 1.24\n",
    "daemon/config/config.go": """
        package config

        import (
            "net"

            "example.com/repo/daemon/registry"
        )

        // Common has a brace in a comment: { and a // in a string.
        type Common struct {
            Debug   bool   `json:"debug,omitempty"`
            Skipped bool   `json:"-"`
            hidden  string `json:"hidden"`
            Untagged string
            URL     string `json:"url" default:"http://x/{y}"`
            /* a block comment
               with a field: Fake bool `json:"fake"` */
            Proxies `json:"proxies"`
            Nested  struct {
                Inner bool `json:"inner"`
            } `json:"nested"`
            Braced struct {
                Inner string `default:"}"`
            } `json:"braced"`
            After bool `json:"after"`
            Bridge
            registry.ServiceOptions
            Addr net.IP `json:"addr"`
            Hook func(
                x int,
            ) error `json:"-"`
            Watcher interface {
                Watch(s string) (bool, error)
            } `json:"watcher"`
        }

        type Proxies struct {
            HTTPProxy string `json:"http-proxy"`
        }

        type bridgeCommon struct {
            Iface string `json:"bridge"`
        }
    """,
    "daemon/config/config_linux.go": """
        package config

        type Bridge struct {
            bridgeCommon
            IPTables bool `json:"iptables,omitempty"`
        }

        type Config struct {
            Common
            Rootless bool `json:"rootless"`
        }
    """,
    "daemon/config/config_windows.go": """
        package config

        import registry "example.com/repo/daemon/other"

        type Options struct {
            registry.ServiceOptions
        }

        type Bridge struct {
            bridgeCommon
            MTU int `json:"mtu"`
        }

        type Config struct {
            Common
        }
    """,
    "daemon/config/config_test.go": """
        package config

        type Config struct {
            Test bool `json:"test-only"`
        }
    """,
    "daemon/other/other.go": """
        package other

        type ServiceOptions struct {
            Other bool `json:"other"`
        }
    """,
    "daemon/registry/registry.go": """
        package registry

        type ServiceOptions struct {
            Mirrors []string `json:"registry-mirrors,omitempty"`
        }
    """,
    "api/types/swarm/swarm.go": """
        package swarm

        import "time"

        type (
            Annotations struct {
                Name string `json:",omitempty"`
            }
            Validator interface {
                Validate(
                    s string,
                ) error
            }
            CAConfig struct {
                NodeCertExpiry time.Duration
            }
        )

        type TaskDefaults struct{ LogDriver, LogOpts string }

        type Spec struct {
            Annotations

            Raft       RaftConfig `json:",omitempty"`
            Dispatcher *DispatcherConfig
            CAConfig   CAConfig
            TaskDefaults TaskDefaults
        }

        type RaftConfig struct {
            ElectionTick, HeartbeatTick int
            Interval time.Duration
        }

        type DispatcherConfig struct {
            HeartbeatPeriod time.Duration
        }

        type Addrs struct {
            ListenAddr   string
            DataPathPort uint32
        }

        type InitRequest struct {
            Addrs
            Spec  Spec
            Pools []string
        }
    """,
}

DAEMON_KEYS = {
    "debug",
    "Untagged",
    "url",
    "proxies",
    "nested",
    "braced",
    "after",
    "bridge",
    "iptables",
    "mtu",
    "registry-mirrors",
    "addr",
    "watcher",
    "rootless",
}
CLUSTER_KEYS = {
    "DataPathPort",
    "Pools",
    "Name",
    "Raft.ElectionTick",
    "Raft.HeartbeatTick",
    "Raft.Interval",
    "Dispatcher",
    "CAConfig.NodeCertExpiry",
    "TaskDefaults.LogDriver",
    "TaskDefaults.LogOpts",
}

#: The settings of conf.py that the tool reads, for the fixture repository.
CONF = """
SETTINGS_SOURCES = {
    "daemon": {"package": "daemon/config", "root": "Config"},
    "cluster": {"package": "api/types/swarm", "roots": {"InitRequest": ["ListenAddr", "Spec"], "Spec": []}},
}
SETTINGS_LISTS = {"daemon": ["behavior_settings"], "cluster": ["cluster_settings"]}
SHARED = "s"
SUBSYSTEMS = {
    "s": {"specs": {}},
    "a": {"specs": {}, "behavior_settings": %(listed)r, "cluster_settings": ["Raft", "DataPathPort"]},
    "b": {"specs": {}},
}
UNRELATED_SETTINGS = {"daemon": %(unrelated)r, "cluster": ["Name", "Pools", "Dispatcher", "CAConfig", "TaskDefaults"]}
spec_subsystem_vocabulary_fields = {"observed_from": "vantage", "when": "when", "hostreq_tags": "tags"}
"""


class Fixture(unittest.TestCase):
    def setUp(self):
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        self.repo = Path(d.name)
        for path, text in SOURCES.items():
            p = self.repo / path
            p.parent.mkdir(parents=True, exist_ok=True)
            p.write_text(textwrap.dedent(text), encoding="utf-8")

    def conf(self, listed, unrelated):
        path = self.repo / "conf.py"
        path.write_text(
            CONF % {"listed": listed, "unrelated": unrelated}, encoding="utf-8"
        )
        return path

    def run_check(self, conf):
        err = io.StringIO()
        with contextlib.redirect_stderr(err):
            rc = settings.main(["--repo", str(self.repo), "--conf", str(conf), "check"])
        return rc, err.getvalue()


class Read(Fixture):
    def test_daemon_keys(self):
        """The JSON names of the fields of Config and the structs that it embeds, on
        every platform, from the package that the declaring file imports: another file
        can import another package under the same name. A field tagged "-", an
        unexported field, a field of a test file and text in a comment give no key. A
        field whose type wraps over lines is one field, and a brace in a tag ends no
        struct. A comment after the module path of a go.mod is no part of the path."""
        conf = self.conf([], [])
        self.assertEqual(settings.settings("daemon", conf, self.repo), DAEMON_KEYS)

    def test_cluster_keys(self):
        """The fields of the roots, other than those left out, with the fields of a
        struct held by value after the field's name and a dot, also of a struct declared
        on one line or after an interface whose method wraps. A pointer to a struct is a
        setting of its own. A field that is left out is left out also where an embedded
        struct promotes it."""
        conf = self.conf([], [])
        self.assertEqual(settings.settings("cluster", conf, self.repo), CLUSTER_KEYS)

    def test_embedding_cycle(self):
        """Structs that embed each other give the fields of each once, without a
        loop."""
        (self.repo / "api/types/swarm/cycle.go").write_text(
            textwrap.dedent("""
            package swarm

            type Node struct {
                *Peer
                Addr string
            }

            type Peer struct {
                *Node
                Port int
            }
        """),
            encoding="utf-8",
        )
        self.assertEqual(
            settings.cluster_keys(
                self.repo, self.repo / "api/types/swarm", {"Node": []}
            ),
            {"Addr", "Port"},
        )

    def test_missing_package(self):
        conf = self.conf([], [])
        (self.repo / "daemon" / "config" / "config.go").unlink()
        rc, err = self.run_check(conf)
        self.assertEqual(rc, 2)
        self.assertIn("Config embeds Common, which is not a struct", err)
        for p in (self.repo / "daemon" / "config").iterdir():
            p.unlink()
        rc, err = self.run_check(conf)
        self.assertEqual(rc, 2)
        self.assertIn("no Go files", err)


class Check(Fixture):
    def test_classified(self):
        listed = sorted(DAEMON_KEYS - {"debug", "url"})
        rc, err = self.run_check(self.conf(listed, ["debug", "url"]))
        self.assertEqual((rc, err), (0, ""))

    def test_unclassified(self):
        """A setting that no subsystem lists and that is not unrelated fails the
        check."""
        listed = sorted(DAEMON_KEYS - {"debug", "url"})
        rc, err = self.run_check(self.conf(listed, ["debug"]))
        self.assertEqual(rc, 1)
        self.assertIn("the daemon setting url is not classified", err)

    def test_stale(self):
        """A classified setting that the sources no longer have fails the check."""
        listed = sorted(DAEMON_KEYS - {"debug", "url"} | {"gone"})
        rc, err = self.run_check(self.conf(listed, ["debug", "url"]))
        self.assertEqual(rc, 1)
        self.assertIn(
            "gone, a classified daemon setting, is not a daemon setting of the sources",
            err,
        )

    def test_listed_and_unrelated(self):
        listed = sorted(DAEMON_KEYS - {"url"})
        rc, err = self.run_check(self.conf(listed, ["debug", "url"]))
        self.assertEqual(rc, 1)
        self.assertIn("the daemon setting debug is listed by a and also unrelated", err)

    def test_listed_and_unrelated_by_prefix(self):
        """A listed entry and an unrelated entry that classify one setting fail the
        check, whichever of the two holds the other."""
        keys = {"Raft.ElectionTick", "Raft.HeartbeatTick", "Name"}
        for listed, unrelated, want in (
            (
                {"Raft": ["swarm"]},
                ["Raft.ElectionTick", "Name"],
                "the cluster setting Raft.ElectionTick is listed by swarm as Raft and also unrelated as Raft.ElectionTick",
            ),
            (
                {"Raft.ElectionTick": ["swarm"]},
                ["Name", "Raft"],
                "the cluster setting Raft.ElectionTick is listed by swarm as Raft.ElectionTick and also unrelated as Raft",
            ),
        ):
            with self.subTest(listed=listed, unrelated=unrelated):
                self.assertEqual(
                    settings.problems("cluster", keys, listed, unrelated), [want]
                )

    def test_listed_twice(self):
        """A subsystem that lists a setting twice, in one list or in two, or by an entry
        and an entry that it holds, fails the check. Two subsystems can list one
        setting."""
        self.assertEqual(
            settings.problems("daemon", {"icc"}, {"icc": ["network", "network"]}, []),
            ["the subsystem network lists the daemon setting icc more than once"],
        )
        keys = {"Raft.ElectionTick", "Raft.HeartbeatTick"}
        self.assertEqual(
            settings.problems(
                "cluster", keys, {"Raft": ["a"], "Raft.ElectionTick": ["a", "b"]}, []
            ),
            [
                "the subsystem a lists the cluster setting Raft.ElectionTick more than once, as Raft and Raft.ElectionTick"
            ],
        )
        self.assertEqual(
            settings.problems(
                "cluster", keys, {"Raft": ["a"], "Raft.ElectionTick": ["b"]}, []
            ),
            [],
        )

    def test_listed_in_two_lists(self):
        """A setting in two lists of one subsystem fails the check."""
        conf = self.repo / "conf.py"
        text = CONF % {
            "listed": sorted(DAEMON_KEYS - {"debug", "url"}),
            "unrelated": ["debug", "url"],
        }
        text = text.replace(
            '"cluster": ["cluster_settings"]',
            '"cluster": ["cluster_settings", "second"]',
        )
        text = text.replace(
            '"b": {"specs": {}}', '"b": {"specs": {}, "second": ["Raft", "Pools"]}'
        )
        conf.write_text(
            text.replace(
                '"Raft", "DataPathPort"]', '"Raft", "DataPathPort"], "second": ["Raft"]'
            ),
            encoding="utf-8",
        )
        rc, err = self.run_check(conf)
        self.assertEqual(rc, 1)
        self.assertEqual(
            err.strip().splitlines(),
            [
                "settings.py: the cluster setting Pools is listed by b and also unrelated",
                "settings.py: the subsystem a lists the cluster setting Raft more than once",
            ],
        )

    def test_shared_listed_again(self):
        """A setting that the shared subsystem lists, and that another subsystem lists
        again by the same entry or by an entry that holds it or that it holds, fails the
        check."""
        conf = self.repo / "conf.py"
        text = CONF % {
            "listed": sorted(DAEMON_KEYS - {"debug", "url"}),
            "unrelated": ["debug", "url"],
        }
        conf.write_text(
            text.replace(
                '"s": {"specs": {}}',
                '"s": {"specs": {}, "cluster_settings": ["Pools"]}',
            ).replace('"Name", "Pools", ', '"Name", '),
            encoding="utf-8",
        )
        self.assertEqual(self.run_check(conf), (0, ""))
        conf.write_text(
            text.replace(
                '"s": {"specs": {}}',
                '"s": {"specs": {}, "behavior_settings": ["iptables"], "cluster_settings": ["Raft.ElectionTick"]}',
            ),
            encoding="utf-8",
        )
        rc, err = self.run_check(conf)
        self.assertEqual(rc, 1)
        self.assertEqual(
            err.strip().splitlines(),
            [
                "settings.py: the subsystem a lists the daemon setting iptables, which s lists for every subsystem: remove it from a",
                "settings.py: the subsystem a lists the cluster setting Raft.ElectionTick as Raft, which s lists for every subsystem: narrow Raft in a to leave Raft.ElectionTick out",
            ],
        )
        # an entry that the shared subsystem's entry holds is removed
        self.assertEqual(
            settings.problems(
                "cluster",
                {"Raft.ElectionTick", "Raft.HeartbeatTick"},
                {"Raft": ["s"], "Raft.ElectionTick": ["a"]},
                [],
                shared="s",
            ),
            [
                "the subsystem a lists the cluster setting Raft.ElectionTick, which s lists for every subsystem: remove it from a"
            ],
        )
        # without a shared subsystem, two subsystems can list one setting
        self.assertEqual(
            settings.problems("daemon", {"icc"}, {"icc": ["a", "b"]}, []), []
        )

    def test_extended_listed_again(self):
        """A setting that a subsystem lists, and that a subsystem that extends it,
        directly or not, lists again, fails the check. Two subsystems that do not extend
        one another can list one setting."""
        subsystems = {
            "n": {},
            "w": {},
            "sn": {"extends": ["n", "w"]},
            "x": {"extends": ["sn"]},
        }
        self.assertEqual(
            settings.problems(
                "daemon",
                {"mtu", "bip"},
                {"mtu": ["n", "x"], "bip": ["n", "w"]},
                [],
                subsystems=subsystems,
            ),
            [
                "the subsystem x lists the daemon setting mtu, which n, a subsystem that it extends, lists: remove it from x"
            ],
        )
        keys = {"Raft.ElectionTick", "Raft.HeartbeatTick"}
        self.assertEqual(
            settings.problems(
                "cluster",
                keys,
                {"Raft.ElectionTick": ["w"], "Raft": ["sn"]},
                [],
                subsystems=subsystems,
            ),
            [
                "the subsystem sn lists the cluster setting Raft.ElectionTick as Raft, which w, a subsystem that it extends, lists: narrow Raft in sn to leave Raft.ElectionTick out"
            ],
        )
        # the check reads SUBSYSTEMS from conf.py
        conf = self.repo / "conf.py"
        text = CONF % {
            "listed": sorted(DAEMON_KEYS - {"debug", "url"}),
            "unrelated": ["debug", "url"],
        }
        conf.write_text(
            text.replace(
                '"b": {"specs": {}}',
                '"b": {"specs": {}, "extends": ["a"], "cluster_settings": ["DataPathPort"]}',
            ),
            encoding="utf-8",
        )
        rc, err = self.run_check(conf)
        self.assertEqual(rc, 1)
        self.assertEqual(
            err.strip().splitlines(),
            [
                "settings.py: the subsystem b lists the cluster setting DataPathPort, which a, a subsystem that it extends, lists: remove it from b"
            ],
        )

    def test_values_listed_twice(self):
        """A value that a subsystem lists twice in one list of
        spec_subsystem_vocabulary_fields, or that a subsystem that it extends, directly
        or not, lists in the same list, fails the check. Two subsystems that do not
        extend one another, or two lists, can hold one value."""
        keys = ["observed_from", "when", "hostreq_tags"]
        subsystems = {
            "n": {"observed_from": ["ctr", "node"], "when": ["iptables"]},
            "w": {"observed_from": ["task", "node"], "hostreq_tags": ["swarm"]},
            "sn": {
                "extends": ["n", "w"],
                "observed_from": ["task", "underlay", "underlay"],
                "when": ["swarm"],
                "hostreq_tags": ["iptables"],
            },
            "x": {
                "extends": ["sn"],
                "when": ["iptables"],
                "hostreq_tags": ["swarm", "swarm"],
            },
        }
        self.assertEqual(
            settings.value_problems(subsystems, keys),
            [
                "the subsystem sn lists 'underlay' in observed_from more than once",
                "the subsystem sn lists 'task' in observed_from, which w, a subsystem that it extends, lists: remove it from sn",
                "the subsystem x lists 'iptables' in when, which n, a subsystem that it extends, lists: remove it from x",
                "the subsystem x lists 'swarm' in hostreq_tags more than once",
                "the subsystem x lists 'swarm' in hostreq_tags, which w, a subsystem that it extends, lists: remove it from x",
            ],
        )
        # the check reads SUBSYSTEMS and the lists from conf.py
        conf = self.repo / "conf.py"
        text = CONF % {
            "listed": sorted(DAEMON_KEYS - {"debug", "url"}),
            "unrelated": ["debug", "url"],
        }
        conf.write_text(
            text.replace(
                '"b": {"specs": {}}',
                '"b": {"specs": {}, "extends": ["a"], "when": ["x"]}',
            ).replace(
                '"cluster_settings": ["Raft", "DataPathPort"]',
                '"cluster_settings": ["Raft", "DataPathPort"], "when": ["x", "y"]',
            ),
            encoding="utf-8",
        )
        rc, err = self.run_check(conf)
        self.assertEqual(rc, 1)
        self.assertEqual(
            err.strip().splitlines(),
            [
                "settings.py: the subsystem b lists 'x' in when, which a, a subsystem that it extends, lists: remove it from b"
            ],
        )


class Specs(unittest.TestCase):
    def test_readme_names_the_fields_left_out(self):
        """README.rst names the fields of a POST /swarm/init request that are not
        cluster settings: the fields that SETTINGS_SOURCES leaves out of InitRequest."""
        readme = (Path(__file__).resolve().parents[1] / "src" / "README.rst").read_text(
            encoding="utf-8"
        )
        m = re.search(
            r"The :dfn:`cluster settings` are the fields of a :api-op:`POST /swarm/init` request other than "
            r"(.*?)\.(\s|$)",
            " ".join(readme.split()),
        )
        self.assertIsNotNone(
            m,
            "README.rst no longer says which fields of POST /swarm/init it leaves out",
        )
        roots = settings.needs_json.conf_value("SETTINGS_SOURCES")["cluster"]["roots"]
        self.assertEqual(
            sorted(re.findall(r":api-field:`([^`]*)`", m[1])),
            sorted(roots["InitRequest"]),
        )

    def test_daemon_keys_of_the_repository(self):
        """The keys of the daemon's own sources include those of an embedded struct, a
        struct of another package and a platform's file."""
        keys = settings.settings("daemon")
        self.assertLessEqual(
            {"iptables", "registry-mirrors", "proxies", "log-level", "dns"}, keys
        )
        self.assertNotIn("ValuesSet", keys)


if __name__ == "__main__":
    unittest.main()
