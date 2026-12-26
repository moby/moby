"""Sphinx configuration for the behavior specifications.

Each spec item is a Sphinx-Needs need. The need types, their fields, the link
types between them and the schema rules that check them are declared here. The
vocabularies below also fill the tables in README.rst, the subsystem READMEs and
the authoring documents.
"""

import os
import re
import sys

from sphinx.project import Project

#: The directory of this file, src/.
_SRC = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(_SRC, "ext"))

import derived_fields
import subsystems

project = "Moby behavior specifications"
extensions = [
    "sphinx_needs",
    "spec_roles",
    "md_needs",
    "observed_from",
    "prose_style",
    "vocabulary",
    "scope",
    "labels",
    "limits",
    "mirrors",
    "hostreq_coverage",
    "needed_when",
    "retired_phrases",
    "terms",
    "section_prose",
]
exclude_patterns = ["_build"]
root_doc = "README"
html_theme = "alabaster"
html_show_sourcelink = False
# Keep the source's straight quotes in the output.
smartquotes = False

# The root of the moby repository, for the checks of the semantic roles: this
# file is docs/spec/src/conf.py.
spec_repo_root = os.path.abspath(os.path.join(_SRC, "..", "..", ".."))
# iptables chains of earlier releases, which cleanup expectations name and no
# current reference ruleset shows.
spec_legacy_chains = [
    "DOCKER-ISOLATION",
    "DOCKER-ISOLATION-STAGE-1",
    "DOCKER-ISOLATION-STAGE-2",
    "DOCKER-INGRESS",
]

# --- Vocabularies ----------------------------------------------------------

#: What an expectation's verdict depends on (field ``depends_on``).
DEPENDS_ON = {
    "none": (
        "Nothing outside the daemon build",
        "The verdict does not differ between OS releases that run the same daemon build.",
    ),
    "os-linux": (
        "What a Linux distribution supplies: the kernel and first-party userland",
        "The kernel's features, the programs and services that the distribution ships, and their defaults, such as sysctl values. Which features each release offers, and how they behave.",
    ),
    "os-windows": (
        "What Windows supplies",
        "The services and features of Windows, such as the Host Networking Service. Which features each release offers, and how they behave.",
    ),
    "cli": (
        "The ``docker`` CLI a packager ships with the daemon",
        "Its version, how it turns commands and flags into API requests, and how it prints the responses.",
    ),
}

#: The platforms of nodes (fields ``platforms`` and ``os-<platform>`` in
#: ``depends_on``).
PLATFORMS = {
    "linux": "Linux nodes",
    "windows": "Windows nodes",
}

#: The vantage points (field ``observed_from``).
OBSERVED_FROM = {
    "task": "Inside the container of a Swarm service task",
    "ctr": "Inside a standalone container. A spec can narrow which container, such as by the networks "
    "that it is attached to.",
    "node": "The host of a node running the daemon",
    "underlay": "The physical network between nodes. Its traffic can be observed at any host on it, "
    "including at a node's own network interfaces. Traffic on it can come from any host on it other "
    "than the node under test, such as another node, or a container outside the node under test that "
    "is attached to the physical network.",
    "client": "A host other than the node under test that can reach one of the node's addresses. It "
    "can be another node of the same Swarm.",
    "api:mgr": "Engine API / CLI against a Swarm manager",
    "api:wkr": "Engine API / CLI against a Swarm worker",
    "api:active": "Engine API / CLI against a Swarm node, manager or worker, whose availability is ``active``.",
    "api:solo": "Engine API / CLI against a daemon that is not in a Swarm",
    "api": "Engine API / CLI against any daemon",
    "log": "The daemon log on a node. For some failures, it is the only channel that reports them.",
}

#: The words that a narrowing of a vantage point without parentheses starts with
#: (ext/observed_from.py). Words of direction, such as "to" and "from", are left out:
#: "underlay to task" is an arrow written in words, not a narrowing.
spec_observed_from_prepositions = [
    "on",
    "in",
    "at",
    "with",
    "behind",
    "between",
    "inside",
    "outside",
]

#: The vantage points that reach only some nodes of a Swarm, each with the classes of
#: node that it reaches. A class is a role, manager or worker, with an availability,
#: ``active``, ``pause`` or ``drain``. The classes that the lists name together are
#: every node. The build warns about an expectation whose *Applies to* paragraph holds a
#: phrase of spec_every_node_phrases, whose every vantage point is one of these, and
#: whose vantage points together miss a class (ext/observed_from.py).
spec_some_nodes_vantage_points = {
    "api:mgr": ["active manager", "paused manager", "drained manager"],
    "api:wkr": ["active worker", "paused worker", "drained worker"],
    "api:active": ["active manager", "active worker"],
}
#: The phrases of an *Applies to* paragraph that name each node, whatever its
#: availability. The build matches them as words, in any case, and parses no other text.
spec_every_node_phrases = ["any node", "every node"]
#: The expectations that break the rule of spec_every_node_phrases today, each with the
#: field that would change to fix it, which the build does not warn about. Item fixes
#: empty this list: the build warns about an item of it that no longer breaks the rule,
#: and about an ID of it that no item has.
spec_every_node_allowed = []
assert set(spec_some_nodes_vantage_points) <= set(OBSERVED_FROM), (
    "spec_some_nodes_vantage_points: not a vantage point"
)

#: The kinds of host requirement (field ``kind``).
HOSTREQ_KINDS = {
    "os": "A facility of the operating system that the daemon uses: a feature of the Linux kernel, "
    "such as overlayfs or VXLAN devices, or a service of Windows, such as the Host Networking Service.",
    "program": "A command that the daemon runs, such as ``nft``, or ``ps`` for the processes of a "
    "container, and the arguments that it must accept. The kernel options that the command needs to "
    "carry out those arguments are host requirements of the kind ``os``.",
    "config": "State of the host that the daemon relies on and does not set, such as a sysctl that "
    "must have a given value, a file system that must be mounted, or traffic that the host's firewall "
    "must accept.",
}

#: The kinds of source of a requirement (field ``source_kind``).
SOURCE_KINDS = {
    "docs": "The current documentation, its release notes included",
    "api": "The Engine API reference, ``api/openapi.yaml``",
    "issue": "An issue or pull request in which the maintainers agreed that a behavior must hold: a "
    "maintainer's comment, a merged change's commit message or code comment, or a maintainer's triage "
    "of the issue as valid",
    "observable": "Behavior that users rely on without a document, because a change would break "
    "deployments that a reasonable user could build. The requirement names who relies on it and how",
}

#: The item types (README).
TYPES = {
    "expectation": "Behavior of the daemon. Its links decide its category (:ref:`readme-categories`).",
    "hostreq": "Something that a node must provide for the expectations that need it to apply.",
    "ceiling": "A bound on the time that the effects of a class of change take (:ref:`readme-convergence-ceilings`).",
    "req": "A promise that a cited source makes.",
    "principle": "A property that the maintainers hold the daemon to across the specs.",
    "rationale": "Why a change to a detector's behavior should be deliberate.",
}

#: The categories of an expectation (field ``category``): the link that gives each, and
#: what it means. The build computes an expectation's category from its own links: the
#: first category, in this order, whose link it has, else ``detector`` (README).
CATEGORIES = {
    "defect": (
        "violates",
        "It ``violates`` a requirement or principle: known to be wrong.",
    ),
    "contract": ("refines", "It ``refines`` a requirement or principle: promised."),
    "provisional": (
        "provisional_on",
        "It is ``provisional_on`` a requirement whose own source says that it may change: promised with that caveat.",
    ),
    "detector": (None, "None of those: today's behavior."),
}
#: The links that give a category, in the order of CATEGORIES (ext/spec_roles.py).
spec_category_links = [
    (link, category) for category, (link, _) in CATEGORIES.items() if link
]

# The tools read the next three lists with ast, without running this file: keep them
# literals.
#: The links by which needs_diff lists an added expectation after an added target, in
#: the order in which the links decide.
READ_AGAINST_LINKS = ["cli_for", "exact_form_of", "pins", "narrows", "concerns"]
#: The links that make two expectations a deliberate pair for the redundancy judge.
INTENDED_PAIR_LINKS = [
    "exact_form_of",
    "cli_for",
    "pins",
    "narrows",
    "concerns",
    "assumes",
]
#: The links that make one expectation a form of another for the redundancy judge.
FORM_LINKS = ["exact_form_of", "cli_for"]

#: The settings under which a host requirement applies (field ``when``). A requirement
#: applies when all of its settings hold; without ``when`` it always applies.
WHEN = {
    "iptables-backend": "The daemon option ``firewall-backend`` is ``iptables``",
    "nftables-backend": "The daemon option ``firewall-backend`` is ``nftables``",
    "iptables-legacy": "The program, ``iptables`` or ``ip6tables``, that the requirement is about and that the "
    "daemon runs is the legacy implementation",
    "iptables-nft": "The program, ``iptables`` or ``ip6tables``, that the requirement is about and that the "
    "daemon runs is the nftables-based implementation",
    "iptables": "The daemon option ``iptables`` is true",
    "swarm": "The node is in a Swarm",
    "nft-command": "The daemon runs the :program:`nft` command: its build does not "
    ":repo-path:`embed libnftables <project/PACKAGERS.md#embedded-nftables>`",
}

#: The phrase of each setting, which the build renders in the *Needed when* of a host
#: requirement (ext/needed_when.py).
spec_when = WHEN

#: The tags of host requirements: each names the feature that needs the requirement.
HOSTREQ_TAGS = {
    "macvlan": "The :driver:`macvlan` driver",
    "encrypted": "Encrypted overlay networks",
    "swarm": "A node in a Swarm",
}

#: The daemon settings that the README of a subsystem lists (README.rst), by daemon.json
#: key: what each setting changes. ``SUBSYSTEMS`` says which subsystems list each
#: setting.
DAEMON_SETTINGS = {
    "firewall-backend": "Which firewall, iptables or nftables, the daemon programs",
    "rootless": "Whether the daemon runs in rootless mode",
    "allow-direct-routing": "Whether traffic that is routed to a container's address on a bridge network from "
    "outside the node reaches the container",
    "bip": "The address and subnet of the default bridge network's gateway",
    "bip6": "The IPv6 address and subnet of the default bridge network's gateway",
    "bridge": "The Linux bridge of the default bridge network, or no default bridge network",
    "bridge-accept-fwmark": "The firewall mark of the packets that bridge networks accept",
    "default-address-pools": "The pools of the subnets of the node-local networks that a request creates without one",
    "default-gateway": "The IPv4 default gateway of the containers on the default bridge network",
    "default-gateway-v6": "The IPv6 default gateway of the containers on the default bridge network",
    "default-network-opts": "The driver options of the networks that a request creates without them",
    "default-runtime": "The runtime of the containers that name none",
    "dns": "The nameservers of the containers that name none",
    "dns-opts": "The resolver options of the containers that name none",
    "dns-search": "The search domains of the containers that name none",
    "exec-opts": "The options of the runtime, such as the default isolation of a Windows container",
    "extensions": "The extensions that the daemon starts",
    "fixed-cidr": "The IPv4 range of the containers' addresses on the default bridge network",
    "fixed-cidr-v6": "The IPv6 range of the containers' addresses on the default bridge network",
    "host-gateway-ip": "The address that ``host-gateway`` stands for in a container's extra hosts",
    "host-gateway-ips": "The addresses that ``host-gateway`` stands for in a container's extra hosts",
    "icc": "Whether the containers on the default bridge network reach each other",
    "ip": "The host address of the ports that a container publishes without one",
    "ip-forward": "Whether the daemon enables IP forwarding on the node",
    "ip-forward-no-drop": "Whether the daemon sets the policy of the filter FORWARD chain to drop",
    "ip-masq": "Whether the default bridge network masquerades its containers' egress",
    "ip6tables": "Whether the daemon programs the IPv6 firewall",
    "iptables": "Whether the daemon programs the IPv4 firewall",
    "ipv6": "Whether the default bridge network has IPv6",
    "live-restore": "Whether containers keep running while the daemon is stopped",
    "log-format": "The format of the entries of the daemon log",
    "log-level": "The lowest level of the entries of the daemon log",
    "mtu": "The MTU of the default bridge network",
    "network-diagnostic-port": "The port of the daemon's network diagnostic server",
    "raw-logs": "The form of the entries of the daemon log",
    "resolv-conf": "The host's resolver configuration that the daemon reads",
    "runtimes": "The runtimes that a container can name",
    "userland-proxy": "Whether a proxy process relays the traffic to published ports",
    "userland-proxy-path": "The program of the proxy that relays the traffic to published ports",
    "userns-remap": "Whether containers run in a user namespace",
    "network-control-plane-mtu": "The size of the packets that the nodes of a Swarm exchange the state of networks in",
    "swarm-default-advertise-addr": "The address that a node advertises when the request that inits or joins a Swarm "
    "gives none",
    "swarm-raft-election-tick": "How long a manager waits for the leader before it starts an election",
    "swarm-raft-heartbeat-tick": "How often the leader of the managers sends a heartbeat",
}

#: The cluster settings of a Swarm (README.rst) that the README of a subsystem lists, by
#: the path of the field: what each setting changes. An entry is also every field whose
#: path starts with the entry and a dot.
CLUSTER_SETTINGS = {
    "DataPathPort": "The UDP port of the VXLAN traffic between Linux nodes",
    "DefaultAddrPool": "The pools of the subnets of the Swarm-scoped networks that a request creates without one",
    "SubnetSize": "The prefix length of the subnets that the Swarm's default address pools give",
    "Raft": "The timing of the managers' consensus, such as how long a change of leader takes",
    "Dispatcher.HeartbeatPeriod": "How often a node reports to the managers",
    "AutoLockManagers": "Whether a manager whose daemon restarts waits for its unlock key",
    "CAConfig": "The certificates of the nodes, and when they expire",
    "EncryptionConfig.AutoLockManagers": "Whether a manager whose daemon restarts waits for its unlock key",
    "Orchestration.TaskHistoryRetentionLimit": "How many tasks that have ended a manager keeps",
}

# tools/settings.py reads the next four settings with ast, without running this file:
# keep them literals.
#: Where tools/settings.py finds each kind of setting in the Go sources, from the root
#: of the repository. The daemon settings are the daemon.json keys of the struct
#: ``root`` of the package. The cluster settings are the fields of each struct of
#: ``roots`` of the package, other than the fields that it lists (README.rst).
SETTINGS_SOURCES = {
    "daemon": {"package": "daemon/config", "root": "Config"},
    "cluster": {
        "package": "api/types/swarm",
        "roots": {
            "InitRequest": [
                "ListenAddr",
                "AdvertiseAddr",
                "DataPathAddr",
                "Availability",
                "ForceNewCluster",
                "Spec",
            ],
            "Spec": [],
        },
    },
}
#: The lists of an entry of SUBSYSTEMS that classify each kind of setting.
SETTINGS_LISTS = {
    "daemon": ["implementation_settings", "behavior_settings"],
    "cluster": ["cluster_settings"],
}
#: The entry of SUBSYSTEMS that holds the settings and the vantage points that
#: README.rst lists for the specs of every subsystem, and the subsystem of SUFFIXES
#: whose suffixes every subsystem uses. It names no directory. No other entry of
#: SUBSYSTEMS lists a setting or a vantage point that it lists.
SHARED = "shared"
#: The settings of each kind that no subsystem's README is to list (README.rst, Daemon
#: settings and environment; swarm/README.rst, Cluster settings). Every other setting is
#: listed by a subsystem: make validate fails for a setting that is neither.
UNRELATED_SETTINGS = {
    "daemon": [
        "apparmor-profile",
        "authorization-plugins",
        "builder",
        "cdi-spec-dirs",
        "cgroup-parent",
        "containerd",
        "containerd-namespace",
        "containerd-plugin-namespace",
        "cpu-rt-period",
        "cpu-rt-runtime",
        "cri-containerd",
        "data-root",
        "debug",
        "default-cgroupns-mode",
        "default-init",
        "default-ipc-mode",
        "default-shm-size",
        "default-stop-timeout",
        "default-ulimits",
        "exec-root",
        "experimental",
        "features",
        "group",
        "hosts",
        "init",
        "init-path",
        "insecure-registries",
        "labels",
        "log-driver",
        "log-opts",
        "max-concurrent-downloads",
        "max-concurrent-uploads",
        "max-download-attempts",
        "metrics-addr",
        "min-api-version",
        "no-new-privileges",
        "node-generic-resources",
        "nri-opts",
        "pidfile",
        "proxies",
        "registry-mirrors",
        "seccomp-profile",
        "selinux-enabled",
        "shutdown-timeout",
        "storage-driver",
        "storage-opts",
        "tls",
        "tlscacert",
        "tlscert",
        "tlskey",
        "tlsverify",
    ],
    "cluster": ["Labels", "Name", "TaskDefaults.LogDriver"],
}
#: Where ext/spec_roles.py finds the daemon.json keys, which the text of :daemon-json:
#: names.
spec_daemon_settings = SETTINGS_SOURCES["daemon"]

# tools/settings.py reads SUBSYSTEMS with ast too, without running this file: keep it a
# literal.
#: The subsystems that the specs cover, by the directory of their documents under src/,
#: such as ``network`` or ``swarm/network``. A document belongs to the subsystem of the
#: longest directory of its path that this lists (ext/subsystems.py). For each:
#:
#: - ``specs``: the code of each of its specs, and the areas of the spec's expectations,
#:   by document: each area's code, and the title of the section that it is written for.
#:   An area code is never renamed or reused (authoring.rst).
#: - ``observed_from``, ``when`` and ``hostreq_tags``: the vantage points, ``when``
#:   settings and host-requirement tags of the vocabularies above that its specs use, in
#:   the order that its README lists them. An expectation's ``observed_from``, and a
#:   host requirement's ``when`` and ``tags``, name only values of its subsystem and of
#:   the entry SHARED.
#: - ``implementation_settings`` and ``behavior_settings``: the daemon settings of
#:   DAEMON_SETTINGS that its README lists: each implementation setting that picks the
#:   implementation of behavior that its specs state, and each behavior setting at a
#:   value of which the daemon behaves otherwise than an expectation of its specs
#:   states, whether or not its specs cover the setting yet (README.rst).
#: - ``cluster_settings``: the cluster settings of CLUSTER_SETTINGS that its README
#:   lists: each cluster setting at a value of which the daemon behaves otherwise than
#:   an expectation of its specs states, whether or not its specs cover the setting yet
#:   (swarm/README.rst).
#: - ``abbreviations``: each abbreviation that a slug of its specs can use, and what it
#:   stands for (authoring.rst, Slugs). The specs of a subsystem that extends it can use
#:   it too.
#: - ``specs_phrase``: the words that name its specs in text, such as "networking
#:   specs".
#: - ``hostreqs_cover``: the documents, other than those of the spec and those that
#:   mirror them, that host requirements of its specs cover, under the name of a spec
#:   document of the subsystem for every requirement of that document, or under the ID
#:   of a requirement: documents by their path under src/, and subsystems, each of which
#:   stands for the spec documents that contributing.rst (Starting a spec for another
#:   subsystem) says. Its README renders it, and a needextend filter selects by it
#:   (ext/hostreq_coverage.py).
#: - ``extends``: the subsystems that it extends. Its ``observed_from``, ``when`` and
#:   ``hostreq_tags`` are its own and those of each subsystem that it extends, directly
#:   or through other subsystems. Its ``specs`` are its own only: the IDs of its
#:   expectations start with the codes of its own specs and areas. Its
#:   ``hostreqs_cover`` is its own only.
#: - ``carries_over``: true where its README's carry-over rule adds its README, and the
#:   README of each subsystem that extends both it and an expectation's subsystem, to
#:   the READMEs of every expectation (README.rst, Subsystems; swarm/README.rst).
#:
#: The entry SHARED is no directory: its lists are the settings and the vantage points
#: that README.rst lists for every subsystem, and every subsystem that SUBSYSTEMS lists
#: has them (ext/subsystems.py).
SUBSYSTEMS = {
    # What the specs of every subsystem share (README.rst).
    "shared": {
        "specs": {},
        "implementation_settings": ["rootless"],
        "behavior_settings": ["live-restore", "log-format", "log-level", "raw-logs"],
        "observed_from": ["ctr", "node", "api:solo", "api", "log"],
        "abbreviations": {
            "API": "Engine API",
            "CLI": "``docker`` command",
            "CTR": "container",
            "MSG": "message",
        },
    },
    "network": {
        "abbreviations": {
            "ICC": "inter-container communication",
            "IFACE": "interface",
            "IPT": "iptables",
            "NFT": "nftables",
            "NS": "namespace",
            "V4": "IPv4",
            "V6": "IPv6",
        },
        "specs": {
            "NET": {
                "network-common": {
                    "API": "Network API",
                    "IFACE": "Endpoint interfaces",
                    "MACVLAN": "The macvlan driver",
                    "GW": "Default gateway",
                    "HOSTS": "``/etc/hosts``",
                    "DRVPROP": "Driver properties",
                    "RESTART": "Daemon restart",
                },
            },
            "BR": {
                "bridge-networking": {
                    "PRIO": "Base-chain priorities",
                    "USER": "``DOCKER-USER``",
                    "CLEAN": "Cross-generation cleanup",
                    "FW": "Firewall backend and firewalld",
                    "RULES": "Rule content",
                    "OPT": "Network and endpoint options",
                    "ISO": "Isolation",
                    "PUB": "Port publishing",
                    "EGRESS": "Egress",
                    "GWMODE": "Gateway modes",
                    "GW": "Default gateway",
                    "NOV6": "Hosts without IPv6",
                },
            },
            "IPVL": {
                "ipvlan-networking": {
                    "OPT": "Endpoint options",
                    "NETIF": "Networks and interfaces",
                },
            },
            "DNS": {
                "container-dns": {
                    "RESOLV": "``resolv.conf``",
                    "NAMES": "Names and answers",
                    "FWD": "Forwarding",
                    "PORT53": "Port 53 in the container",
                },
            },
        },
        "specs_phrase": "networking specs",
        "hostreqs_cover": {
            "network-common": ["network", "swarm/network"],
            "BR-HOST-NO-FORWARD-DROP": ["network", "swarm/network"],
            "container-dns": [
                "swarm/network/swarm-networking",
                "swarm/network/swarm-traffic",
                "swarm/network/swarm-lifecycle",
            ],
        },
        "observed_from": ["underlay", "client"],
        "when": [
            "iptables-backend",
            "nftables-backend",
            "iptables-legacy",
            "iptables-nft",
            "iptables",
            "nft-command",
        ],
        "hostreq_tags": ["macvlan"],
        "implementation_settings": ["firewall-backend"],
        "behavior_settings": [
            "allow-direct-routing",
            "bip",
            "bip6",
            "bridge",
            "bridge-accept-fwmark",
            "default-address-pools",
            "default-gateway",
            "default-gateway-v6",
            "default-network-opts",
            "default-runtime",
            "dns",
            "dns-opts",
            "dns-search",
            "exec-opts",
            "extensions",
            "fixed-cidr",
            "fixed-cidr-v6",
            "host-gateway-ip",
            "host-gateway-ips",
            "icc",
            "ip",
            "ip-forward",
            "ip-forward-no-drop",
            "ip-masq",
            "ip6tables",
            "iptables",
            "ipv6",
            "mtu",
            "network-diagnostic-port",
            "resolv-conf",
            "runtimes",
            "userland-proxy",
            "userland-proxy-path",
            "userns-remap",
        ],
    },
    # A node in a Swarm: what the Swarm specs of every subsystem share
    # (swarm/README.rst).
    "swarm": {
        "carries_over": True,
        "specs": {},
        "specs_phrase": "Swarm specs",
        "observed_from": ["task", "api:mgr", "api:wkr", "api:active"],
        "when": ["swarm"],
        "hostreq_tags": ["swarm"],
        "behavior_settings": ["swarm-raft-election-tick", "swarm-raft-heartbeat-tick"],
        "cluster_settings": [
            "AutoLockManagers",
            "EncryptionConfig.AutoLockManagers",
            "Orchestration.TaskHistoryRetentionLimit",
            "Raft",
            "Dispatcher.HeartbeatPeriod",
            "CAConfig",
        ],
    },
    # The networking of a node in a Swarm.
    "swarm/network": {
        "extends": ["network", "swarm"],
        "abbreviations": {"GW": "gateway", "LB": "load balancer"},
        "specs": {
            "SWARM": {
                "swarm-networking": {
                    "CLUSTER": "Cluster & node configuration",
                    "OVLOPT": "Overlay driver options",
                    "SCOPED": "Swarm-scoped networks",
                    "OVL": "Overlay networks",
                    "INGRESS": "The ingress network",
                },
                "swarm-traffic": {
                    "CTR": "Observable state inside a container",
                    "EW": "East-west reachability",
                    "SD": "Service discovery",
                    "LB": "Load balancing (east-west VIP)",
                    "LBDIST": "Distribution",
                    "LBHEALTH": "Health and drain",
                    "PUB": "Published ports",
                    "HAIRPIN": "Hairpin",
                    "INGPUB": "``mode=ingress``",
                    "PORTALLOC": "Port allocation",
                    "HOSTPUB": "``mode=host``",
                    "EGRESS": "Egress & the gateway network",
                    "GWNET": "Gateway network",
                },
                "swarm-lifecycle": {
                    "ENC": "Encryption",
                    "WIRE": "All overlay networks",
                    "WIRECLEAR": "Cleartext overlay networks",
                    "WIREENC": "Encrypted overlay networks",
                    "RESTART": "Restart and reclamation",
                    "CONVERGE": "Convergence",
                    "CHURN": "Churn",
                    "SCALE": "Scale and exhaustion",
                    "BACKEND": "Firewall-backend transition",
                    "FAILREP": "Failure reporting",
                    "NFT": "nftables",
                    "IPT": "iptables",
                    "CLEAN": "Cross-generation cleanup",
                },
                "network-common": {
                    "NETAPI": "Network API",
                    "NETGW": "Default gateway",
                    "HOSTS": "``/etc/hosts``",
                    "DRVPROP": "Driver properties",
                },
                "bridge-networking": {
                    "BRRULES": "Rule content",
                    "BRISO": "Isolation",
                },
                "container-dns": {
                    "DNSNAMES": "Names and answers",
                    "DNSFWD": "Forwarding",
                },
            },
        },
        "specs_phrase": "Swarm networking specs",
        "hostreqs_cover": {
            "swarm-networking": ["network"],
            "SWARM-HOST-FIREWALL-MANAGER-PORTS": ["swarm"],
        },
        "hostreq_tags": ["encrypted"],
        "behavior_settings": [
            "network-control-plane-mtu",
            "swarm-default-advertise-addr",
        ],
        "cluster_settings": ["DataPathPort", "DefaultAddrPool", "SubnetSize"],
    },
    # The Engine API's behavior that is common to every operation.
    "api": {
        "specs": {"API": {"api-common": {}}},
    },
}

#: The word after the spec code of an item that is not an expectation: a host
#: requirement, a ceiling, and an item of the tooling's tests, which the build refuses
#: in the specs (spec_reserved_ids).
_TYPE_WORDS = {"hostreq": "HOST", "ceiling": "CEIL", "test": "TEST"}
#: The words that start the IDs of the requirements, rationales and principles, before
#: or instead of a spec code.
_PREFIXES = ["REQ", "RAT", "PRIN"]
# A spec code is unique and none of _PREFIXES, and an area code is unique within its
# spec and none of _TYPE_WORDS: the start of an ID gives its spec and its type.
subsystems.check_codes(SUBSYSTEMS, _PREFIXES, _TYPE_WORDS.values())
assert SHARED in SUBSYSTEMS and not SUBSYSTEMS[SHARED]["specs"], (
    f"SUBSYSTEMS[{SHARED!r}] holds settings, not specs"
)

# Each setting that a subsystem lists is described above, and each described setting is
# listed.
for _values, _kind in ((DAEMON_SETTINGS, "daemon"), (CLUSTER_SETTINGS, "cluster")):
    _listed = [
        k
        for v in SUBSYSTEMS.values()
        for name in SETTINGS_LISTS[_kind]
        for k in v.get(name, ())
    ]
    assert set(_listed) == set(_values), (
        f"a {_kind} setting that is listed and not described, or described and not listed: "
        f"{set(_listed) ^ set(_values)}"
    )

#: The codes of the specs.
SPEC_CODES = [code for subsystem in SUBSYSTEMS.values() for code in subsystem["specs"]]

#: The suffixes that a twin, partner or variant of an expectation adds to that
#: expectation's ID (authoring.rst): the forms that a reader sees, the pattern of the
#: word, what the suffix means, and the subsystem whose specs use it, or SHARED for the
#: specs of every subsystem.
SUFFIXES = [
    (
        ["-CLI"],
        "CLI",
        "The ``docker`` command form of an expectation about an API request. It extends the API expectation's ID without its ``-HTTP<status>``, which the command does not show. An expectation about a ``docker`` command that no API expectation mirrors takes no suffix.",
        SHARED,
    ),
    (
        ["-HTTP<status>"],
        "HTTP[0-9]{3}",
        "An expectation that states the exact status of a refusal, where the expectation that it extends states only that the request is refused. It can also state the exact message. A success status takes no suffix.",
        SHARED,
    ),
    (
        ["-MSG"],
        "MSG",
        "An expectation that adds only the exact message to the expectation that it extends. It can restate the status that an ``-HTTP<status>`` expectation with the same base ID states.",
        SHARED,
    ),
    (
        ["-WINDOWS", "-LINUX"],
        "WINDOWS|LINUX",
        "The platform variant of an expectation",
        SHARED,
    ),
    (["-V4", "-V6"], "V4|V6", "The IP-version variant of an expectation", "network"),
    (
        ["-NFT", "-IPT"],
        "NFT|IPT",
        "The firewall-backend variant of an expectation",
        "network",
    ),
]

# --- Need types ----------------------------------------------------------

_SPECS = "|".join(SPEC_CODES)
#: The start of an expectation's ID: its spec's code and one of the spec's areas.
_EXPECTATION_START = "|".join(
    f"{code}-({'|'.join([*sorted({a for areas in docs.values() for a in areas}), _TYPE_WORDS['test']])})"
    for subsystem in SUBSYSTEMS.values()
    for code, docs in subsystem["specs"].items()
)
#: A word of a slug. An HTTP status is HTTP and its three digits.
_WORD = "-(HTTP[0-9]{3}|(?!HTTP[0-9])[A-Z0-9]+)"
_SUFFIX = "|".join(pattern for _, pattern, _, _ in SUFFIXES)
#: A spec item's ID: one to five words of slug after the part that its type gives, then
#: any suffixes, which do not count toward the five.
needs_id_regex = (
    rf"^({_EXPECTATION_START}|({_SPECS})-({_TYPE_WORDS['hostreq']}|{_TYPE_WORDS['ceiling']})|(REQ|RAT)-({_SPECS}))"
    rf"({_WORD}){{1,5}}(-({_SUFFIX}))*$|^PRIN({_WORD}){{1,5}}$"
)
#: The IDs whose word TEST is reserved for the items of the tooling's tests: directly
#: after the spec code, or directly after HOST, CEIL or PRIN. The tests' build sets it
#: empty.
spec_reserved_ids = rf"^(({_SPECS})(-{_TYPE_WORDS['hostreq']}|-{_TYPE_WORDS['ceiling']})?|(REQ|RAT)-({_SPECS})|PRIN)-TEST(-|$)"
needs_id_required = True
needs_role_need_template = "{{ id }}"

_PRINCIPLE_REFINES = {
    "description": "A requirement or principle that serves a broader principle",
    "outgoing": "refines",
    "incoming": "refined by",
    "target_types": ["principle"],
}

needs_types = [
    {
        "directive": "expectation",
        "title": "Expectation",
        "prefix": "",
        "color": "#BFD8D2",
        "style": "node",
        "fields": {
            "observed_from": {"nullable": False},
            "depends_on": {"nullable": False},
            "platforms": {"nullable": False},
            "key": {"nullable": True},
        },
        "links": {
            "refines": {
                "description": "An expectation that a requirement or principle promises",
                "outgoing": "refines",
                "incoming": "refined by",
                "target_types": ["req", "principle"],
            },
            "provisional_on": {
                "description": "An expectation that a requirement promises, whose own source says it may change",
                "outgoing": "provisional on",
                "incoming": "provisional basis of",
                "target_types": ["req"],
            },
            "exact_form_of": {
                "description": "The exact form of another expectation's observable",
                "outgoing": "exact form of",
                "incoming": "exact form",
                "schema": {"maxItems": 1},
                "target_types": ["expectation"],
            },
            "cli_for": {
                "description": "An expectation about a docker command, and the one about the API request that the "
                "command makes",
                "outgoing": "CLI form of",
                "incoming": "CLI form",
                "schema": {"maxItems": 1},
                "target_types": ["expectation"],
            },
            "pins": {
                "description": "An expectation that pins what the daemon does without a host requirement, or another "
                "expectation",
                "outgoing": "pins",
                "incoming": "pinned by",
                "target_types": ["hostreq", "expectation"],
            },
            "requires": {
                "description": "An expectation whose verdict needs a host requirement, under the requirement's "
                "settings",
                "outgoing": "requires",
                "incoming": "required by",
                "target_types": ["hostreq"],
            },
            "within": {
                "description": "An expectation that holds within a convergence ceiling",
                "outgoing": "within",
                "incoming": "bounds",
                "target_types": ["ceiling"],
            },
            "assumes": {
                "description": "An expectation that relies on a property that another expectation states",
                "outgoing": "assumes",
                "incoming": "assumed by",
                "target_types": ["expectation"],
            },
            "narrows": {
                "description": "A defect that contradicts another expectation in some case",
                "outgoing": "narrows",
                "incoming": "does not cover",
                "target_types": ["expectation"],
            },
            "concerns": {
                "description": "A defect about another expectation's case that does not contradict it",
                "outgoing": "concerns",
                "incoming": "concerned by",
                "target_types": ["expectation"],
            },
            "violates": {
                "description": "An expectation that contradicts a requirement or principle",
                "outgoing": "violates",
                "incoming": "violated by",
                "target_types": ["req", "principle"],
            },
            "rationale": {
                "description": "Why a change to a detector should be deliberate",
                "outgoing": "rationale",
                "incoming": "rationale of",
                "target_types": ["rationale"],
            },
            "affects": {
                "description": "Every expectation a defect narrows or concerns",
                "outgoing": "affects",
                "incoming": "affected by",
                "derive": {"kind": "union", "fields": ["narrows", "concerns"]},
            },
            "detects": {
                "description": "What a detector is for",
                "outgoing": "detects",
                "incoming": "detected by",
                "derive": {
                    "kind": "union",
                    "fields": ["exact_form_of", "pins", "rationale"],
                },
            },
        },
    },
    {
        "directive": "hostreq",
        "title": "Host requirement",
        "prefix": "",
        "color": "#D9D2E9",
        "style": "node",
        "fields": {
            "kind": {"nullable": False},
            "platforms": {"nullable": False},
            "when": {"nullable": True},
            "kernel_options": {"nullable": True},
        },
    },
    {
        "directive": "ceiling",
        "title": "Convergence ceiling",
        "prefix": "",
        "color": "#FFF2CC",
        "style": "node",
        "fields": {"seconds": {"nullable": False}},
        "back_links": {
            "within": {
                "schema": {"minItems": 1},
                "severity": "violation",
                "description": "Every ceiling bounds an expectation",
            },
        },
    },
    {
        "directive": "req",
        "title": "Requirement",
        "prefix": "",
        "color": "#C9DAF8",
        "style": "node",
        "fields": {"source_kind": {"nullable": False}, "source": {"nullable": True}},
        "links": {
            "refines": _PRINCIPLE_REFINES,
            "violates": {
                "description": "A requirement that conflicts with a principle",
                "outgoing": "violates",
                "incoming": "violated by",
                "target_types": ["principle"],
            },
        },
    },
    {
        "directive": "principle",
        "title": "Principle",
        "prefix": "",
        "color": "#F4CCCC",
        "style": "node",
        "links": {"refines": _PRINCIPLE_REFINES},
    },
    {
        "directive": "rationale",
        "title": "Rationale",
        "prefix": "",
        "color": "#EFEFEF",
        "style": "node",
        "back_links": {
            "rationale": {
                "schema": {"minItems": 1},
                "severity": "violation",
                "description": "Every rationale explains an expectation",
            },
        },
    },
]

needs_fields = {
    # Expectations
    "category": {
        "description": "Computed from the expectation's own links, never written",
        "schema": {"type": "string", "enum": list(CATEGORIES)},
        # only an expectation has a category, which spec_roles computes; other types
        # leave it empty
        "nullable": True,
    },
    "observed_from": {
        "description": "Vantage point",
        "schema": {"type": "string", "minLength": 1},
        "nullable": True,
    },
    "vantage": {
        "description": "Computed from observed_from: every vantage point that it names, never written",
        "schema": {
            "type": "array",
            "items": {"type": "string", "enum": list(OBSERVED_FROM)},
        },
        "nullable": True,
    },
    "covered_by": {
        "description": "Computed from SUBSYSTEMS: the host requirements that cover the expectation's document, never "
        "written",
        "schema": {"type": "array", "items": {"type": "string"}},
        "nullable": True,
    },
    "depends_on": {
        "description": "What the verdict depends on",
        "schema": {
            "type": "array",
            "items": {"type": "string", "enum": list(DEPENDS_ON)},
            "minItems": 1,
        },
        "nullable": True,
    },
    "platforms": {
        "description": "The platforms where the item's case occurs",
        "schema": {
            "type": "array",
            "items": {"type": "string", "enum": list(PLATFORMS)},
            "minItems": 1,
        },
        "nullable": True,
    },
    "key": {
        "description": "The driver options that an expectation of an option list is about",
        "schema": {"type": "array", "items": {"type": "string"}},
        "nullable": True,
    },
    # Host requirements
    "when": {
        "description": "The settings under which the host requirement applies. All must hold",
        "schema": {"type": "array", "items": {"type": "string", "enum": list(WHEN)}},
        "nullable": True,
    },
    "needed_when": {
        # in needs.json, so that make diff reports a change of the phrase of a setting
        "description": "Computed from when: the settings that the build renders in *Needed when*, never written",
        "schema": {"type": "string"},
        "nullable": True,
    },
    "kind": {
        "description": "The kind of host requirement",
        "schema": {"type": "string", "enum": list(HOSTREQ_KINDS)},
        "nullable": True,
    },
    "kernel_options": {
        "description": "The mainline Linux kernel options that provide the facility, without CONFIG_",
        "schema": {
            "type": "array",
            "items": {"type": "string", "pattern": "^[A-Z0-9_]+$"},
        },
        "nullable": True,
    },
    # Ceilings
    "seconds": {
        "description": "The ceiling in seconds",
        "schema": {"type": "integer", "minimum": 1},
        "nullable": True,
    },
    # Requirements
    "source_kind": {
        "description": "Kind of source",
        "schema": {"type": "string", "enum": list(SOURCE_KINDS)},
        "nullable": True,
    },
    "source": {
        "description": "Where the promise is made, one citation per entry",
        "schema": {"type": "array", "items": {"type": "string"}},
        "nullable": True,
    },
}


def _local(props, required=()):
    return {"local": {"properties": props, "required": list(required)}}


# Rules that hold from the start are violations. Rules that the requirement
# layer satisfies are "expected" rules: they are violations for each document
# except those in LAX_DOCS, for which they are info, reported without failing
# the build. A document leaves LAX_DOCS once its items satisfy them.
LAX_DOCS = []


#: Every document of the specs, as Sphinx finds them, so that a new document is held to
#: every rule unless it is listed in LAX_DOCS.
DOCS = sorted(Project(_SRC, [".rst"]).discover(exclude_patterns))


def _expected(rule):
    rules = []
    strict = [d for d in DOCS if d not in LAX_DOCS]
    for docs, severity in ((LAX_DOCS, "info"), (strict, "violation")):
        if not docs:
            continue
        properties = {**rule["select"].get("properties", {}), "docname": {"enum": docs}}
        rules.append(
            {
                **rule,
                "id": f"{rule['id']}-{severity}",
                "severity": severity,
                "select": {**rule["select"], "properties": properties},
            }
        )
    return rules


#: The principle that a requirement violates when its own source says it may change.
STABLE = "PRIN-STABLE"
spec_stable_principle = STABLE
#: The links of a requirement that violates STABLE.
_STABLE_VIOLATION = {
    "type": "array",
    "items": {"type": "string"},
    "contains": {"type": "string", "const": STABLE},
}


def _cat(c):
    return {"type": {"const": "expectation"}, "category": {"const": c}}


#: The fields of the other types, which an item of each type does not have: the fields
#: that each type's entry in needs_types declares belong to it. The build computes the
#: other fields, and checks them itself.
_COMPUTED_FIELDS = {
    "category",
    "needed_when",
    *derived_fields.DERIVED,
    *derived_fields.COVERAGE,
}
#: The same fields, for the extensions that show the fields that an author writes
#: (ext/md_needs.py).
spec_computed_fields = sorted(_COMPUTED_FIELDS)
_FOREIGN_FIELDS = {
    t["directive"]: sorted(
        set(needs_fields) - _COMPUTED_FIELDS - set(t.get("fields", {}))
    )
    for t in needs_types
}

#: A schema that no value of a field of each schema type meets, for a field that must
#: not be set.
_UNSET = {
    "array": {"maxItems": 0},
    "string": {"maxLength": 0},
    "integer": {"minimum": 1, "maximum": 0},
}

#: The start of the ID of each type. tests/test_ext.py checks the table of ID forms in
#: authoring.rst against it.
ID_STARTS = {
    "expectation": ("<SPEC>-<AREA>-", f"^({_EXPECTATION_START})-"),
    "hostreq": ("<SPEC>-HOST-", f"^({_SPECS})-{_TYPE_WORDS['hostreq']}-"),
    "ceiling": ("<SPEC>-CEIL-", f"^({_SPECS})-{_TYPE_WORDS['ceiling']}-"),
    "req": ("REQ-<SPEC>-", f"^REQ-({_SPECS})-"),
    "rationale": ("RAT-<SPEC>-", f"^RAT-({_SPECS})-"),
    "principle": ("PRIN-", "^PRIN-"),
}
assert set(ID_STARTS) == {t["directive"] for t in needs_types}, (
    "ID_STARTS gives the ID of each type"
)

#: Each type by its title, with its article, for the messages of the rules.
_A_TYPE = {
    t["directive"]: f"{'an' if t['title'][0] in 'AEIOU' else 'a'} {t['title'].lower()}"
    for t in needs_types
}

needs_schema_definitions = {
    "schemas": [
        *[
            {
                "id": f"{t}-id-start",
                "message": f"the ID of {_A_TYPE[t]} starts with {form}",
                "select": {"properties": {"type": {"const": t}}},
                "validate": {"local": {"properties": {"id": {"pattern": pattern}}}},
            }
            for t, (form, pattern) in ID_STARTS.items()
        ],
        *[
            {
                "id": f"{t}-has-its-own-fields",
                "message": f"{_A_TYPE[t]} has none of the fields of the other types: {', '.join(foreign)}",
                "select": {"properties": {"type": {"const": t}}},
                "validate": {
                    "local": {
                        "properties": {
                            f: _UNSET[needs_fields[f]["schema"]["type"]]
                            for f in foreign
                        }
                    }
                },
            }
            for t, foreign in _FOREIGN_FIELDS.items()
            if foreign
        ],
        {
            "id": "depends-on-none-alone",
            "message": "an item that depends on none names nothing else in depends_on",
            "select": {
                "properties": {"depends_on": {"contains": {"const": "none"}}},
                "required": ["depends_on"],
            },
            "validate": {"local": {"properties": {"depends_on": {"maxItems": 1}}}},
        },
        {
            "id": "cli-form-of-api-expectation",
            "message": "cli_for links an expectation that depends on cli to one that does not",
            "select": {
                "properties": {"cli_for": {"type": "array", "minItems": 1}},
                "required": ["cli_for"],
            },
            "validate": {
                "local": {
                    "properties": {"depends_on": {"contains": {"const": "cli"}}},
                    "required": ["depends_on"],
                },
                "network": {
                    "cli_for": {
                        "items": _local(
                            {
                                "depends_on": {
                                    "items": {
                                        "enum": [d for d in DEPENDS_ON if d != "cli"]
                                    }
                                }
                            }
                        )
                    }
                },
            },
        },
        *[
            {
                "id": f"os-{p}-on-{p}",
                "message": f"an item that depends on os-{p} lists {p} in its platforms",
                "select": {
                    "properties": {"depends_on": {"contains": {"const": f"os-{p}"}}},
                    "required": ["depends_on"],
                },
                "validate": {
                    "local": {
                        "properties": {"platforms": {"contains": {"const": p}}},
                        "required": ["platforms"],
                    }
                },
            }
            for p in PLATFORMS
        ],
        {
            "id": "requirement-cites-a-source",
            "message": "a requirement cites a source",
            "select": {"properties": {"type": {"const": "req"}}},
            "validate": {
                "local": {
                    "properties": {"source": {"type": "array", "minItems": 1}},
                    "required": ["source"],
                }
            },
        },
        {
            "id": "refines-a-stable-promise",
            "message": f"an expectation refines no requirement that violates {STABLE} (link it with provisional_on)",
            "select": {
                "properties": {
                    "type": {"const": "expectation"},
                    "refines": {"type": "array", "minItems": 1},
                },
                "required": ["refines"],
            },
            "validate": {
                "network": {
                    "refines": {
                        "items": _local(
                            {
                                "violates": {
                                    **_STABLE_VIOLATION,
                                    "minContains": 0,
                                    "maxContains": 0,
                                }
                            }
                        )
                    }
                }
            },
        },
        {
            "id": "provisional-on-an-unstable-promise",
            "message": f"provisional_on links only requirements that violate {STABLE}",
            "select": {
                "properties": {
                    "type": {"const": "expectation"},
                    "provisional_on": {"type": "array", "minItems": 1},
                },
                "required": ["provisional_on"],
            },
            "validate": {
                "network": {
                    "provisional_on": {
                        "items": _local({"violates": _STABLE_VIOLATION}, ["violates"])
                    }
                }
            },
        },
        *_expected(
            {
                "id": "host-requirement-is-needed",
                "message": "a host requirement is required by an expectation",
                "select": {"properties": {"type": {"const": "hostreq"}}},
                "validate": {
                    "network_back": {
                        "requires": {
                            "type": "array",
                            "contains": _local({"type": {"const": "expectation"}}),
                            "minContains": 1,
                        }
                    }
                },
            }
        ),
        *_expected(
            {
                "id": "detector-says-what-it-detects",
                "message": "a detector is an exact form, pins something, or links a rationale",
                "select": {"properties": _cat("detector")},
                "validate": {
                    "network": {
                        "detects": {
                            "contains": _local(
                                {
                                    "type": {
                                        "enum": ["expectation", "hostreq", "rationale"]
                                    }
                                }
                            ),
                            "minContains": 1,
                        }
                    }
                },
            }
        ),
        *[
            r
            for _l in ("narrows", "concerns")
            for r in _expected(
                {
                    "id": f"{_l}-is-a-defect-link",
                    "message": "narrows and concerns are a defect's links",
                    "select": {
                        "properties": {
                            "type": {"const": "expectation"},
                            _l: {"type": "array", "minItems": 1},
                        },
                        "required": [_l],
                    },
                    "validate": {
                        "local": {
                            "properties": {
                                "violates": {"type": "array", "minItems": 1}
                            },
                            "required": ["violates"],
                        }
                    },
                }
            )
        ],
        {
            "id": "provisional-requirement-is-used",
            "message": f"a requirement that violates {STABLE} is the provisional basis of an expectation",
            "select": {
                "properties": {"type": {"const": "req"}, "violates": _STABLE_VIOLATION},
                "required": ["violates"],
            },
            "validate": {
                "network_back": {
                    "provisional_on": {
                        "type": "array",
                        "contains": _local({"type": {"const": "expectation"}}),
                        "minContains": 1,
                    }
                }
            },
        },
    ]
}

# Findings of the expected rules at severity info are reported in
# _build/needs/schema_violations.json, and do not fail a build with -W.
suppress_warnings = ["sn_schema_info"]

# The tables of the vocabularies above, which README.rst, the subsystem READMEs and the
# authoring documents render with the vocabulary directive (ext/vocabulary.py). A
# vocabulary with "names" true holds only names, such as codes and the titles of
# sections, in which the build reads no term (ext/terms.py). A vocabulary with "group"
# true gives each row's group first, and renders a table for each group.
assert set(TYPES) == {t["directive"] for t in needs_types}, (
    "TYPES describes each type of needs_types"
)


def _code_rows(vocabulary, codes=None):
    return [
        [f"``{k}``", vocabulary[k]] for k in (vocabulary if codes is None else codes)
    ]


spec_vocabularies = {
    "categories": {
        "header": ["Category", "What it means"],
        "rows": [[f"``{k}``", v] for k, (_, v) in CATEGORIES.items()],
    },
    "depends_on": {
        "header": ["Value", "Facility", "What varies"],
        "rows": [
            [f"``{k}``", facility, varies]
            for k, (facility, varies) in DEPENDS_ON.items()
        ],
    },
    "platforms": {"header": ["Value", "Platform"], "rows": _code_rows(PLATFORMS)},
    "types": {
        "header": ["Type", "Directive", "What it is"],
        "rows": [
            [t["title"], f"``{t['directive']}``", TYPES[t["directive"]]]
            for t in needs_types
        ],
    },
    "hostreq_kinds": {"header": ["Kind", "Meaning"], "rows": _code_rows(HOSTREQ_KINDS)},
    "source_kinds": {"header": ["Kind", "Source"], "rows": _code_rows(SOURCE_KINDS)},
    "observed_from": {
        "header": ["Code", "Vantage point"],
        "rows": {
            s: _code_rows(OBSERVED_FROM, v["observed_from"])
            for s, v in SUBSYSTEMS.items()
            if "observed_from" in v
        },
    },
    "when": {
        "header": ["Setting", "Holds when"],
        "rows": {
            s: _code_rows(WHEN, v["when"]) for s, v in SUBSYSTEMS.items() if "when" in v
        },
    },
    "hostreq_tags": {
        "header": ["Tag", "Feature"],
        "rows": {
            s: _code_rows(HOSTREQ_TAGS, v["hostreq_tags"])
            for s, v in SUBSYSTEMS.items()
            if "hostreq_tags" in v
        },
    },
    **{
        name: {
            "header": ["Setting", "What it changes"],
            "rows": {
                s: [[f":{role}:`{k}`", values[k]] for k in v[name]]
                for s, v in SUBSYSTEMS.items()
                if name in v
            },
        }
        for name, role, values in (
            ("implementation_settings", "daemon-json", DAEMON_SETTINGS),
            ("behavior_settings", "daemon-json", DAEMON_SETTINGS),
            ("cluster_settings", "api-field", CLUSTER_SETTINGS),
        )
    },
    "specs": {
        "names": True,
        "header": ["Code", "Subsystem", "Documents"],
        "rows": {
            s: [
                [f"``{code}``", s, ", ".join(docs)] for code, docs in v["specs"].items()
            ]
            for s, v in SUBSYSTEMS.items()
        },
    },
    # by document: a rubric that links the document, over a table of its areas
    "areas": {
        "names": True,
        "group": True,
        "header": ["SPEC-AREA", "Section"],
        "rows": {
            s: [
                [f":doc:`{s}/{doc} </{s}/{doc}>`", f"``{code}-{area}``", title]
                for code, docs in v["specs"].items()
                for doc, areas in docs.items()
                for area, title in areas.items()
            ]
            for s, v in SUBSYSTEMS.items()
        },
    },
    # the subsystem SHARED shows as "every": its rows hold for the specs of every
    # subsystem
    "suffixes": {
        "header": ["Suffix", "Subsystem", "Meaning"],
        "rows": {
            s: [
                [
                    ", ".join(f"``{f}``" for f in forms),
                    "every" if s == SHARED else s,
                    meaning,
                ]
                for forms, _, meaning, of in SUFFIXES
                if of == s
            ]
            for s in dict.fromkeys(of for _, _, _, of in SUFFIXES)
        },
    },
    "abbreviations": {
        "header": ["Abbreviation", "Subsystem", "Meaning"],
        "rows": {
            s: [
                [f"``{a}``", "every" if s == SHARED else s, meaning]
                for a, meaning in v["abbreviations"].items()
            ]
            for s, v in SUBSYSTEMS.items()
            if "abbreviations" in v
        },
    },
}

#: The vocabularies that the README of each subsystem shows, with the ``vocabulary``
#: directive and its ``subsystem`` option: its settings and the values of its
#: vocabularies, which its expectations' verdicts depend on (contributing.rst). The
#: build warns about a README that does not show its subsystem's rows of each
#: (ext/vocabulary.py).
spec_readme_vocabularies = [
    *SETTINGS_LISTS["daemon"],
    *SETTINGS_LISTS["cluster"],
    "observed_from",
    "when",
    "hostreq_tags",
]

# An item's ID never changes once it is merged, and the ID of a removed item that was
# merged is retired: it is listed in retired-ids.txt and never used again, so that a
# test or issue that cites it cannot come to mean another item. A line holds one ID; "#"
# starts a comment. A line that holds anything else would never match an ID, and so
# would leave the ID it means usable: the build refuses it.
with open(os.path.join(_SRC, "retired-ids.txt"), encoding="utf-8") as _f:
    RETIRED_IDS = {_i for _l in _f for _i in [_l.split("#", 1)[0].strip()] if _i}
for _i in RETIRED_IDS:
    if not re.fullmatch(needs_id_regex, _i):
        raise ValueError(f"retired-ids.txt: {_i!r} is not an ID")

needs_warnings = {"retired-id": f"id in {sorted(RETIRED_IDS)!r}"}
# Name the failing item in the warning itself, which -q does not hide.
needs_warnings_always_warn = True

#: The documents for spec authors, in which a :doc: link can have text of its own, such
#: as the source file of the document. The others are for readers of the specs
#: (ext/prose_style.py). The build does not check a paragraph of a document of this list
#: for an unmarked limit (ext/limits.py), and applies to it the rules of ext/terms.py
#: for a document for authors.
spec_author_documents = ["authoring", "contributing", "network/authoring"]

#: The terms of the model of a subsystem (ext/terms.py; authoring.rst, Prose between
#: items): for each README, the terms that it defines although the items of one section,
#: or only those of a subsystem that extends it, use them, each with the reason that the
#: term is part of the model.
spec_model_terms = {
    "README": {
        "message of a response": "the error message of a response, a part of the outcome of every request that "
        "the daemon refuses, defined with the warning of a response",
        "reports a field": "a state of every response; its uses name the field, as in 'reports Driver'",
        "without a field": "a state of every request; its uses name the field, as in 'without ConfigOnly'",
        "request for an object": "a request whose reference matches one object, which every spec can involve; its "
        "uses name the request and the object, as in 'GET /networks/{id} for that network'",
    },
    "network/README": {
        "attached to a network": "the relation of a container to its networks, which every driver's spec and "
        "the Swarm specs can involve",
        "reports a container's endpoint": "a state of a container on a network, as a response reports it, which "
        "every driver's spec can involve",
        "user-defined network": "the networks that a user creates, set against the predefined networks: a kind "
        "of object that every driver's spec and the Swarm specs can involve",
        "restores": "an event of a network, an endpoint or a port binding across a restart of the daemon, which "
        "every driver's spec and the Swarm specs can involve",
    },
    "swarm/README": {
        "shuts down gracefully": "an event of a task, which every Swarm spec can involve",
    },
    "swarm/network/README": {
        "without an ingress network": "a state of a Swarm, which every Swarm networking spec can involve",
        "load-balances": "a state of a service's VIP, which every Swarm networking spec can involve",
    },
}

#: The terms that a wider place defines than the uses in this tree need, each with the
#: reason, such as the uses that the next change of the series adds (ext/terms.py). The
#: build reports an entry once the uses need the place.
spec_term_wider = {
    "upstream nameservers": "the items that the next change of the series adds to swarm-traffic.rst and "
    "swarm-networking.rst use it, so network/README.rst is the narrowest place",
    "nftables backend": "the items that the next change of the series adds to bridge-networking.rst use it, so "
    "network/README.rst is the narrowest place",
    "valid interface name": "the items that the next change of the series adds to swarm-networking.rst use it, "
    "so network/README.rst is the narrowest place",
    "requests an interface name": "the items that the next change of the series adds to the Network API section "
    "of network-common.rst use it, so the introduction of the document is the narrowest place",
    "auto-assigned": "the requirements and the Published ports items that the next change of the series adds "
    "to swarm-traffic.rst use it, so the introduction of the document is the narrowest place",
    "cleartext overlay network": "the items that the next change of the series adds to swarm-traffic.rst use "
    "it, so swarm/network/README.rst is the narrowest place",
    "data-path port": "the items that the next change of the series adds to swarm-lifecycle.rst use it, so "
    "swarm/network/README.rst is the narrowest place",
    # Terms that only the items of the next change of the series use.
    "previous release": "the items that the next change of the series adds to swarm-lifecycle.rst use it, with "
    "principles.rst, so README.rst is the narrowest place",
    "endpoint's names": "the rationales that the next change of the series adds to swarm-traffic.rst use it, with "
    "container-dns.rst, so network/README.rst is the narrowest place",
    "options in effect": "the items that the next change of the series adds to container-dns.rst and "
    "swarm-traffic.rst use it, so network/README.rst is the narrowest place",
    "built-in chains": "the Cross-generation cleanup items that the next change of the series adds use it",
    "network with ICC": "the items that the next change of the series adds to that subsection use it",
    "valid ndots": "the items that the next change of the series adds to container-dns.rst use it",
    "bridge-mode container": "the items that the next change of the series adds to container-dns.rst use it",
    "requests an endpoint option": "the next change of the series words the SWARM-SCOPED-IFNAME items of "
    "swarm-networking.rst as the term",
    "inner MTU": "the items that the next change of the series adds to swarm-networking.rst and swarm-traffic.rst "
    "use it",
    "interact": "the Wire format & interop items that the next change of the series adds use it",
    "declared the other side's nodes failed": "the items that the next change of the series adds to "
    "swarm-lifecycle.rst use it",
    "rolling backend switch": "the items that the next change of the series adds to swarm-lifecycle.rst use it",
    "being switched": "the items that the next change of the series adds to swarm-lifecycle.rst use it",
    "chosen": "the items that the next change of the series adds to swarm-traffic.rst use it",
    "auto-assignment range": "the items that the next change of the series adds to swarm-traffic.rst use it",
}

#: The uses of a defined term in an example that names a term of a subsystem, in a
#: document that the term does not reach (ext/terms.py): each entry's document, the term
#: and the reason. The build reports an entry that the document no longer needs.
spec_term_allowed = [
    {
        "doc": "README",
        "term": "reaches",
        "reason": "the share of flows that reach each task is an example from the networking specs, linked to "
        "network/README",
    },
    {
        "doc": "README",
        "term": "flow",
        "reason": "the share of flows is an example from the networking specs, linked to network/README",
    },
    {
        "doc": "README",
        "term": "node-local driver",
        "reason": "an example of a class of drivers that a README defines by naming its drivers",
    },
    {
        "doc": "README",
        "term": "external access",
        "reason": "an example that names the definition in network/README",
    },
    {
        "doc": "README",
        "term": "overlay network",
        "reason": "an example of a class of objects that a widening names",
    },
    {
        "doc": "api/api-common",
        "term": "ingress network",
        "reason": "an example of a refusal that a Swarm requirement promises status 501 for",
    },
    {
        "doc": "api/api-common",
        "term": "multi-host driver",
        "reason": "an example of a refusal that a Swarm requirement promises status 501 for",
    },
    {
        "doc": "authoring",
        "term": "Swarm-scoped network",
        "reason": "an example of a class of objects, for authors",
    },
    {
        "doc": "authoring",
        "term": "overlay network",
        "reason": "an example of a contract, for authors",
    },
    {
        "doc": "authoring",
        "term": "port",
        "reason": "examples from the networking specs, for authors",
    },
    {
        "doc": "authoring",
        "term": "does not answer",
        "reason": "an example of a later outcome, for authors",
    },
    {
        "doc": "principles",
        "term": "port",
        "reason": "examples from the networking specs: a port binding and a published port",
    },
    {
        "doc": "principles",
        "term": "egress",
        "reason": "an example from the networking specs, in the sense that network/README defines",
    },
    {
        "doc": "principles",
        "term": "Swarm-scoped network",
        "reason": "an example of a Swarm object that names a node-local object",
    },
    {
        "doc": "swarm/README",
        "term": "Swarm-scoped network",
        "reason": "an example of a Swarm object, from the Swarm networking specs",
    },
]

#: The phrases that a defined term replaced, which no document uses
#: (ext/retired_phrases.py): each entry's phrase, the term to use in its place, and
#: where the term is defined. A change that retires a phrase adds it here. ``allow``
#: lists the documents, relative to src/, that still use the phrase: the rules batch
#: that rewrites them empties each list.
spec_retired_phrases = [
    *[
        {
            "phrase": p,
            "use": "the READMEs of the expectation",
            "since": "README.rst, Subsystems",
        }
        for p in ("the subsystem's README", "its subsystem's README")
    ],
    *[
        {
            "phrase": p,
            "use": "behaves otherwise than an expectation states, where that README is one of the READMEs of the "
            "expectation",
            "since": "README.rst, Daemon settings and environment",
        }
        for p in ("change the verdicts", "changes the verdicts")
    ],
    {
        "phrase": "the options that the network has on the node",
        "use": "the network's configuration on the node",
        "since": "swarm/network/README.rst, Networks of node-local drivers",
    },
    {
        "phrase": "does not offer",
        "use": "lacks",
        "since": "README.rst, Host requirements",
    },
    *[
        {
            "phrase": p,
            "use": "restores",
            "since": "network/README.rst, Objects across a restart",
        }
        for p in ("sets up again", "set up again")
    ],
    *[
        {"phrase": p, "use": "race", "since": "README.rst, Terms and outcomes"}
        for p in (
            "concurrent requests",
            "runs concurrently with",
            "run concurrently with",
        )
    ],
    # "reject" where it means that a request is refused; the forms of "reject" stay for
    # the terms that a README reserves them for, such as a task that a node rejects
    *[
        {"phrase": p, "use": "refused", "since": "README.rst, Terms and outcomes"}
        for p in (
            "request is rejected",
            "requests are rejected",
            "is rejected with a status",
            "rejects the request with",
        )
    ],
    *[
        {
            "phrase": p,
            "use": "does not reach, or does not answer for a published port",
            "since": "network/README.rst, Traffic",
        }
        for p in ("cannot reach", "not reachable")
    ],
    *[
        {
            "phrase": p,
            "use": "reaches, or answers for a published port",
            "since": "network/README.rst, Traffic",
        }
        for p in ("is reachable", "are reachable")
    ],
    # a boolean field of a request is set or not set; "true" and "false" stay for a
    # response and for a request that gives false
    *[
        {
            "phrase": p,
            "use": "set, or not set",
            "since": "README.rst, Terms and outcomes",
        }
        for p in (
            "with configonly true",
            "sets configonly true",
            "set configonly true",
            "set configonly to true",
            "sets configonly to true",
            "configonly set to true",
            "ingress set to true",
            "with enableipv6 true",
            "enableipv6 set to true",
            "attachable set to true",
            "internal set to true",
            "internal not true",
        )
    ],
    # a request succeeds when it responds with a 2xx status; a request that asks what
    # the daemon cannot do is not one that cannot succeed
    {
        "phrase": "cannot succeed",
        "use": "is refused, or, in PRIN-FAIL-FAST, asks what the daemon cannot do",
        "since": "README.rst, Terms and outcomes",
    },
    # a request that responds with a 4xx or 5xx status is refused, never "fails"; a
    # task, a docker command, the build and a test still fail
    *[
        {"phrase": p, "use": "is refused", "since": "README.rst, Terms and outcomes"}
        for p in (
            "request fails",
            "requests fail",
            "request can fail",
            "requests can fail",
            "start fails",
            "connect fails",
            "create fails",
            "fails a connect",
            "fails a container start",
            "fails with an error response",
            "fails to start with",
        )
    ],
    # an object that a request deletes is deleted, never "removed"
    *[
        {"phrase": p, "use": "deleted", "since": "README.rst, Terms and outcomes"}
        for p in (
            "request that removes",
            "requests that remove",
            "and is removed",
            "created or removed",
            "can be removed",
            "deleted, or removed",
        )
    ],
]

#: The files and directories of the tooling, relative to docs/spec: a change to any of
#: them runs make test (contributing.rst shows the list as |tooling|). tests/test_ext.py
#: checks that every file that git tracks under docs/spec is in the list, a source of
#: the specs or generated.
spec_tooling = [
    "src/conf.py",
    "src/ext/",
    "tools/",
    "tests/",
    "Makefile",
    "Dockerfile",
    "pyproject.toml",
    "requirements.in",
    "requirements.txt",
]
#: The CI job that runs the tooling, and its workflow file relative to the repository:
#: part of the tooling, which |tooling| names after spec_tooling. tests/test_ext.py
#: checks that the file has the job.
spec_tooling_job = ("validate-specs", ".github/workflows/test.yml")

# Text that the documents name by substitution.
_prepositions = f"{', '.join(spec_observed_from_prepositions[:-1])} or {spec_observed_from_prepositions[-1]}"
_tooling = ", ".join(f"``{t}``" for t in spec_tooling)
_tooling_job = f"the job ``{spec_tooling_job[0]}`` of ``{spec_tooling_job[1]}``"
rst_epilog = f"""
.. |observed-from-prepositions| replace:: {_prepositions}
.. |tooling| replace:: {_tooling} and {_tooling_job}
"""

# The subsystems, for the checks of the extensions.
spec_subsystems = SUBSYSTEMS
#: The entry of SUBSYSTEMS whose lists the root document, README.rst, shows
#: (ext/vocabulary.py), and whose values every subsystem has (ext/subsystems.py).
spec_shared_subsystem = SHARED

#: The values of each vocabulary, by the field of an item that holds them, for the check
#: that an item uses each value (contributing.rst, ext/spec_roles.py). The vantage
#: points are checked in ``vantage``, which the build computes from ``observed_from``.
spec_vocabulary_fields = {
    "depends_on": list(DEPENDS_ON),
    "platforms": list(PLATFORMS),
    "vantage": list(OBSERVED_FROM),
    "kind": list(HOSTREQ_KINDS),
    "source_kind": list(SOURCE_KINDS),
    "when": list(WHEN),
    "tags": list(HOSTREQ_TAGS),
}
#: The item types whose values of a field count as uses of its vocabulary, for a field
#: that items of other types also have: an expectation's tags name a group of the
#: expectation's spec, not a host requirement's tag.
spec_vocabulary_item_types = {"tags": ["hostreq"]}
# tools/settings.py reads spec_subsystem_vocabulary_fields with ast too, without running
# this file: keep it a literal.
#: The field that holds the values of each per-subsystem list in SUBSYSTEMS, for the
#: same check.
spec_subsystem_vocabulary_fields = {
    "observed_from": "vantage",
    "when": "when",
    "hostreq_tags": "tags",
}
