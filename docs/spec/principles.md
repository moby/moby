<!-- Code generated from src/principles.rst by "make md". DO NOT EDIT. -->

# Behavior principles

This document states each principle after the principles that it refines or that its
text names. [Requirements, principles and rationales](README.md#readme-requirements-principles-and-rationales) in [Behavior specifications](README.md) says
what a principle is. [Link rules](authoring.md#authoring-link-rules) in [Authoring the specs](authoring.md) says which
expectations refine a principle.

The *daemon's interfaces* are each of these:

- each version of the Engine API that the daemon supports
- the CLI
- the daemon's configuration
- what each version of the Engine API that the daemon supports, the CLI and the daemon's
  configuration make observable in containers and in the traffic that containers send
  and receive
- the plugin protocols that the daemon defines
- what the daemon creates or does on a host that a source promises, reliance included,
  such as the anchors that a spec names ([Requirements](README.md#readme-requirements) and
  [Anchors](README.md#readme-anchors) in [Behavior specifications](README.md))

<a id="PRIN-COMPATIBLE"></a>

**Principle PRIN-COMPATIBLE**: What worked with a release keeps working with later minor releases

*Refined by:* [PRIN-STABLE](#PRIN-STABLE)

A minor release keeps working with what worked with the previous release under the
same configuration: the clients of the daemon's interfaces, the workloads that the
daemon runs, and the services outside the daemon that it uses, such as registries,
logging receivers and nameservers. Toward a service outside the daemon, only the
working is kept: the form of the daemon's requests to the service can change within
the service's protocol. A service that its provider shuts down, or an API version
that its provider withdraws, no longer works with the previous release either, so
this principle keeps nothing toward it.

A change that stops something working needs one of these:

- a major release
- an option that brings back what worked
- a deprecation: a release that still has the behavior marks it deprecated in the
  deprecation list (`docs/deprecated.md`), and a later major or minor
  release removes it

A patch release removes nothing that worked.

*End of principle PRIN-COMPATIBLE*

<a id="PRIN-STABLE"></a>

**Principle PRIN-STABLE**: What a release does, later minor releases keep doing

*Refines:* [PRIN-COMPATIBLE](#PRIN-COMPATIBLE) · *Refined by:* [PRIN-SECURITY-NOT-WEAKENED](#PRIN-SECURITY-NOT-WEAKENED), [REQ-NET-API-BACKWARD-COMPATIBLE](network/network-common.md#REQ-NET-API-BACKWARD-COMPATIBLE)

What a release does at the daemon's interfaces, later minor releases keep doing. A
change to that behavior needs what [*PRIN-COMPATIBLE*](#PRIN-COMPATIBLE) asks of a change that
stops something working. A change that only a new version of the Engine API makes
adds an interface and changes none. Removing a version of the Engine API needs a
major release. The introduction of this document lists the daemon's interfaces.

Everything else that the daemon creates on a host, such as its firewall rules,
network interfaces, namespaces and files, and their names, content and order, is how
the daemon brings the behavior of the daemon's interfaces about, and a minor release
can change any of it.

*End of principle PRIN-STABLE*

<a id="PRIN-SECURITY-NOT-WEAKENED"></a>

**Principle PRIN-SECURITY-NOT-WEAKENED**: Security that a user enables is not weakened

*Refines:* [PRIN-STABLE](#PRIN-STABLE)

When a user enables a security feature, such as encryption of a network, a later
minor release does not give weaker protection. The protection includes the
parameters that a security review of a deployment records. Examples are the
algorithms, the key lengths and the longest time that a key is used. An expectation
about such a parameter states the parameter as a bound that a stronger value also
meets. A weakening needs a major release even when an option brings back the earlier
protection. A major release that weakens the protection of a security feature that a
user enables states that weakening in its release notes.

*End of principle PRIN-SECURITY-NOT-WEAKENED*

<a id="PRIN-FAITHFUL"></a>

**Principle PRIN-FAITHFUL**: A request does what it asks, or nothing

*Refined by:* [BR-PUB-INTERNAL-ONLY-CONNECT](network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [PRIN-AMBIGUITY-NOT-DESTRUCTIVE](#PRIN-AMBIGUITY-NOT-DESTRUCTIVE), [PRIN-FAILS-CLOSED](#PRIN-FAILS-CLOSED), [PRIN-REPEATABLE](#PRIN-REPEATABLE)

The daemon does what a request asks, or nothing. The daemon does not apply something
other than what the request asks. The daemon does not act on objects that the
request did not name unambiguously.

Configuration that a request sets on an object can apply to something that the
object does not have and that a later request can give the object. Such
configuration asks for its effect only while the object has that thing. While the
object does not have that thing, the request does what it asks without that effect.
An example is a port binding of a container that has no network that gives the
container a default route. A later connect can give the container such a network.
The daemon then publishes the port.

*End of principle PRIN-FAITHFUL*

<a id="PRIN-FAILS-CLOSED"></a>

**Principle PRIN-FAILS-CLOSED**: Bad configuration fails closed

*Refines:* [PRIN-FAITHFUL](#PRIN-FAITHFUL) · *Refined by:* [NET-DRVPROP-PUBLISHED-PORT](network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT) · *Violated by:* [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-NAME-KERNEL-REWRITE](network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-WINDOWS-NAME-IGNORED](network/network-common.md#NET-IFACE-WINDOWS-NAME-IGNORED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](swarm/network/swarm-networking.md#SWARM-SCOPED-CREATE-UNALLOCATABLE)

A request whose configuration the daemon or a driver cannot apply is refused. The
daemon does not start with a daemon setting whose configuration the daemon or a
driver cannot apply. The daemon does not go on with that configuration ignored, or
with another value in its place.

*End of principle PRIN-FAILS-CLOSED*

<a id="PRIN-AMBIGUITY-NOT-DESTRUCTIVE"></a>

**Principle PRIN-AMBIGUITY-NOT-DESTRUCTIVE**: A request by an ambiguous name or ID prefix is refused

*Refines:* [PRIN-FAITHFUL](#PRIN-FAITHFUL)

A request's reference to an object ([Terms and outcomes](README.md#readme-terms-and-outcomes) in
[Behavior specifications](README.md)) matches the object by its full ID, then by its name, then by a prefix
of its ID. The first of these that matches decides. A request whose reference
matches more than one object at that rank is refused. The request changes and
deletes none of the objects that the reference matches.

*End of principle PRIN-AMBIGUITY-NOT-DESTRUCTIVE*

<a id="PRIN-REPEATABLE"></a>

**Principle PRIN-REPEATABLE**: The outcome of a request does not depend on internal ordering

*Refines:* [PRIN-FAITHFUL](#PRIN-FAITHFUL) · *Refined by:* [SWARM-NETGW-NO-BR-NETFILTER-START](swarm/network/network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START) · *Violated by:* [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](swarm/network/network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)

The outcome of a request depends only on the request, on the state that the daemon
reports, and on the state of the host outside the daemon's process. An order that
the daemon chooses internally is not such state. A value that the request leaves to
the daemon to choose, such as the name of a container that the request does not
name, is not part of that outcome.

*End of principle PRIN-REPEATABLE*

<a id="PRIN-USER-INFORMED"></a>

**Principle PRIN-USER-INFORMED**: The daemon keeps the user informed

*Refined by:* [PRIN-ERRORS-ACTIONABLE](#PRIN-ERRORS-ACTIONABLE), [PRIN-FAIL-FAST](#PRIN-FAIL-FAST), [PRIN-WARN-AHEAD](#PRIN-WARN-AHEAD) · *Violated by:* [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED)

The daemon keeps the user informed. It reports a problem with a request at the
earliest point it can, in terms the user can act on. It never leaves the user to
discover from later behavior that a request did not do what the user asked.

*End of principle PRIN-USER-INFORMED*

<a id="PRIN-FAIL-FAST"></a>

**Principle PRIN-FAIL-FAST**: A request that asks what the daemon cannot do is refused as early as it can be

*Refines:* [PRIN-USER-INFORMED](#PRIN-USER-INFORMED) · *Violated by:* [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](swarm/network/swarm-networking.md#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](swarm/network/swarm-networking.md#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED)

When the daemon cannot do what a request asks ([*PRIN-FAITHFUL*](#PRIN-FAITHFUL)) because of
what the request asks, given the properties that the objects it names keep for as
long as they exist, the daemon refuses, with an error response, the earliest request
at which the daemon can detect the problem. That request can be an earlier request
than the one that asks what the daemon cannot do.

*End of principle PRIN-FAIL-FAST*

<a id="PRIN-ERRORS-ACTIONABLE"></a>

**Principle PRIN-ERRORS-ACTIONABLE**: Errors say what to change

*Refines:* [PRIN-USER-INFORMED](#PRIN-USER-INFORMED) · *Violated by:* [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm/network/swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](swarm/network/swarm-networking.md#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm/network/swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)

An error response, a task error or a log entry tells the user what to change when it
reports a refused request, or a failure that the user's setting, option or object
causes. The report names the setting, option or object at fault, and why, in the
terms that the user used. It does not report internal state, such as a file path or
a context deadline, in place of the cause.

*End of principle PRIN-ERRORS-ACTIONABLE*

<a id="PRIN-WARN-AHEAD"></a>

**Principle PRIN-WARN-AHEAD**: Foreseeable failures are reported when the request is accepted

*Refines:* [PRIN-USER-INFORMED](#PRIN-USER-INFORMED) · *Violated by:* [NET-API-CONNECT-MISSING-START-FAILS](network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS)

When the daemon accepts a request with configuration that state the daemon holds
will make the daemon refuse a later request, or make the tasks of a service fail,
the daemon says so in the warnings of that request's response. A report when the
daemon refuses the later request, or when the tasks fail, does not replace that
warning. That state can change before the later request: whether an object exists,
what holds a resource that the configuration asks for, and the configuration of the
daemon and the host. The user can then change the configuration or the state. The
node-local networks and volumes of other nodes are examples of state that the daemon
does not hold.

*End of principle PRIN-WARN-AHEAD*

<a id="PRIN-OWNS-ONLY-ITS-OWN"></a>

**Principle PRIN-OWNS-ONLY-ITS-OWN**: The daemon manages only what it creates

*Refined by:* [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [PRIN-NO-LEAKS](#PRIN-NO-LEAKS)

The daemon manages only what it creates. It does not remove or change what it did
not create. A change in the position of the daemon's own state relative to state
that others add does not change what others created. An example of that position is
the order of rules in a chain that both the daemon and others use.
[*PRIN-STABLE*](#PRIN-STABLE) says when that position is promised.

*End of principle PRIN-OWNS-ONLY-ITS-OWN*

<a id="PRIN-NO-LEAKS"></a>

**Principle PRIN-NO-LEAKS**: The daemon leaves nothing behind

*Refines:* [PRIN-OWNS-ONLY-ITS-OWN](#PRIN-OWNS-ONLY-ITS-OWN) · *Refined by:* [BR-CLEAN-STATE-LOST](network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [SWARM-ENC-PEER-STATE-REMOVED](swarm/network/swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED) · *Violated by:* [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT)

What the daemon creates for an object that it manages does not outlive that object.
Examples of such an object are a network, an endpoint, a container, a sandbox, a
service, a volume and an image. Examples of what the daemon creates for such an
object are network namespaces, interfaces, firewall rules, kernel state for
encryption, mounts and the daemon's records of the object. After the daemon restarts
following a crash, or after an upgrade, nothing that the earlier daemon created
still exists unless the daemon still uses it for an object that exists. An operation
on the object that fails leaves nothing of what the operation created.

*End of principle PRIN-NO-LEAKS*

<a id="PRIN-NODE-LOCAL"></a>

**Principle PRIN-NODE-LOCAL**: A node-local object is a resource of its node

A node-local object ([Terms and outcomes](README.md#readme-terms-and-outcomes) in [Behavior specifications](README.md)) is a
resource of the node that has it. On that node, whether something uses a node-local
object depends only on the objects that exist on that node. A Swarm object that
names a node-local object, such as a Swarm-scoped network created with
`ConfigFrom`, uses the node-local object on a node only from when a task
or a container of the node, or the node itself, uses the Swarm object until none of
them uses the Swarm object and the node has removed what it set up for the Swarm
object. Whether a Swarm object can use a node's local resources is for the
orchestrator to decide, as it decides where tasks run.

*End of principle PRIN-NODE-LOCAL*

<a id="PRIN-LEAST-ACCESS"></a>

**Principle PRIN-LEAST-ACCESS**: The daemon grants no access the user did not ask for

*Refined by:* [REQ-DNS-FWD-INTERNAL](network/container-dns.md#REQ-DNS-FWD-INTERNAL), [REQ-SWARM-OVERLAY-EGRESS](swarm/network/swarm-traffic.md#REQ-SWARM-OVERLAY-EGRESS) · *Violated by:* [REQ-SWARM-NO-NETWORK-DEFAULT-BRIDGE](swarm/network/swarm-traffic.md#REQ-SWARM-NO-NETWORK-DEFAULT-BRIDGE)

The daemon grants no access the user did not ask for. A request asks for the access
that the options and objects it chooses exist to give. For example, a request that
chooses a network that is not internal asks for egress. A request that mounts a
volume into a container asks for access to the volume's content. A request that
publishes a port without a host address asks for the port to be published on every
address. A request does not ask for access that a default gives when the request
chooses nothing in its place, such as the attachment of a container to the default
bridge network. A request also does not ask for access that comes as a side effect
of what the request chooses, such as the access of an internal network to services
of the host.

*End of principle PRIN-LEAST-ACCESS*
