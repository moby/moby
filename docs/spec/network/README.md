<!-- Code generated from src/network/README.rst by "make md". DO NOT EDIT. -->

# Networking behavior specifications

Each document here specifies a part of Moby's networking. This document gives the
conventions of the networking specs. The rules for writing the networking specs are in
[Authoring the specs](../authoring.md) and [Writing the networking specs](authoring.md). This document covers these documents:

| Document                                               | Scope                                                                                                                                                                                                                                |
|--------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [Common networking surface area](network-common.md)    | The behavior that every network driver must have, the Engine API requests for networks and endpoints whose behavior does not depend on the network's driver, and the macvlan driver, which has no spec of its own. Not yet complete. |
| [Bridge networking surface area](bridge-networking.md) | The bridge network driver and the daemon's firewall integration. Not yet complete.                                                                                                                                                   |
| [ipvlan networking surface area](ipvlan-networking.md) | The ipvlan network driver. Not yet complete.                                                                                                                                                                                         |
| [Container DNS surface area](container-dns.md)         | Name resolution inside a container, whatever the drivers of the container's networks: the `/etc/resolv.conf` that the daemon writes for a container, and the embedded resolver. Not yet complete.                                    |

Each of these documents is a spec of its own. [Swarm networking behavior specifications](../swarm/network/README.md) gives the
Swarm networking specs.

<a id="network-readme-traffic"></a>

## Traffic

Other limits of an expectation about traffic are in [Limits](#network-readme-limits).

A *port* is a TCP, UDP or SCTP port. Its number is from 1 to 65535.

A *flow* is a TCP connection, an SCTP association or a UDP flow. A *UDP flow*
is the UDP datagrams in both directions between one address and port and another address
and port, where each datagram is sent within 5 seconds of the datagram before it,
whichever direction each of the two goes.

*Traffic from a sender to a destination* is traffic that the sender starts: a TCP
connection, an SCTP association or a UDP flow that the sender opens. A reply to traffic
that the destination started is part of the traffic from the sender to the destination
only where the expectation says so.

A TCP connection or SCTP association has a *gap in delivery* longer than 1 second
when data written to the connection or association has not arrived 1 second after the
data was written, retransmissions included. UDP traffic has such a gap when datagrams of
it sent more than 1 second apart, and every datagram of it sent between them, are all
lost.

Traffic *reaches* a destination when the destination receives the traffic within 5
seconds of the send. A response from the destination that arrives within 5 seconds of
the send shows that the traffic reached it. A TCP connection or SCTP association reaches
a destination when it is established within 5 seconds, with the protocol's own
retransmissions. UDP traffic reaches a destination when datagrams of the traffic reach
the destination and the traffic has no gap in delivery longer than 1 second. A *new
connection* is a TCP connection or an SCTP association that the sender opens, or the UDP
traffic that the sender sends to an address and port. An expectation that says that
traffic reaches a destination throughout an interval holds when every new connection
that the sender sends to the destination in that interval reaches the destination.

Traffic does not reach a destination when, and only when, the destination does not
receive the traffic within 5 seconds of the send.

A node, a firewall, or a table, chain or rule of a firewall, *drops* traffic when
it stops the traffic before the traffic reaches its destination, so that the traffic
does not reach the destination. It does not drop traffic that it passes, also where
something else then stops that traffic. What the sender gets back does not change either
verdict.

A destination other than a published port *does not answer* when, and only when,
traffic to it gets a rejection or gets no response within 5 seconds. A *rejection*
is a TCP reset or an ICMP unreachable error. The networking specs reserve the word
"rejection" for traffic.

An expectation about the ports at an address is about TCP, UDP and SCTP traffic.
Examples are an expectation that says that traffic reaches a container's published ports
and not its other ports, and one that says that traffic does not reach a container on
any port. Such an expectation states nothing about traffic without ports, such as ICMP.

<a id="network-readme-published-ports"></a>

### Published ports

A container's *published port* is a port of the container for which its
`HostConfig.PortBindings` has a binding, whatever the binding's
`HostPort`. The *target port* of a container's published port is that
port of the container. Where an expectation says that a container's
`HostConfig.PortBindings` *maps a port* of the container to a host port,
a binding of that port has that host port as its `HostPort`, written as one
port number. An empty `HostPort`, or a `HostPort` that gives a
range of ports, does not map the port to a host port in this sense.

A container *uses a host port* while the daemon publishes a port of the container
on that host port. A process of a node uses a host port while it has a socket of the
host's network stack that is bound to that host port, whatever address the socket is
bound to. A process of a container whose network mode is `host` is a process of the
node. A host port is a port, so that a container or a process that uses TCP port 8080
does not use UDP port 8080.

A *published port answers* when a connection to it reaches a container that the
port is published for. Where the userland proxy relays a connection to a published port,
the connection reaches a container only when the proxy's own connection to the container
reaches the container ([Traffic](#network-readme-traffic)). For TCP and SCTP, the proxy's
connection reaches the container only when it is established within 5 seconds of the
client's send. A published port answers throughout an interval when traffic to it
reaches, throughout that interval, a container that the port is published for
([Traffic](#network-readme-traffic)). An expectation that says that traffic to a published
port reaches a container that the port is published for says that the port answers.

A published port does not answer when, and only when, traffic to the port gets a
rejection or gets no response within 5 seconds ([Traffic](#network-readme-traffic)), and no
container receives any of that traffic. A TCP or SCTP connection that the userland proxy
accepts gets a response, also where the proxy's own connection does not reach a
container.

An expectation about a published port holds where a process in the container listens on
the port's target port, with the port's protocol, whenever the container runs. Where an
action of the expectation stops the container, the expectation also holds after the
container stops.

An expectation about a port that a container publishes without a host address holds
while no bridge network of the container has a
`com.docker.network.bridge.host_binding_ipv4` other than `0.0.0.0` in the
`Options` that `GET /networks/{id}` reports for the network.

[Limits](#network-readme-limits) gives the other limits of an expectation about a published
port.

<a id="network-readme-networks"></a>

## Networks

<a id="network-readme-networks-and-interfaces"></a>

### Networks and interfaces

A *user-defined network* is a network that `GET /networks` with the filter
`type=custom` lists. A *predefined network* is a network that
`GET /networks` with the filter `type=builtin` lists.

A *container's networks* are the networks that `GET /containers/{id}/json`
reports for the container in `NetworkSettings.Networks`. A container is
*attached to a network*, or on the network, while the network is one of the
container's networks.

A container's *egress* is the traffic that the container sends by its default route
for the traffic's IP version.

A container's *gateway endpoint* for an IP version is its endpoint that gives it
its default route for that IP version, if it has such a route.

A bridge network's *gateway mode* for IPv4 is the value of
`com.docker.network.bridge.gateway_mode_ipv4` that `GET /networks/{id}`
reports in the network's `Options`. Its gateway mode for IPv6 is the value of
`com.docker.network.bridge.gateway_mode_ipv6` there.

A container has *external access* when its default route is on a network that is
not `internal` and replies to its egress traffic reach the container.

A *container's addresses* on a network are the addresses that `GET /containers/{id}/json` reports for that network in `NetworkSettings.Networks`
as `IPAddress` and as `GlobalIPv6Address`. A container's addresses
are its addresses on each of its networks.

A response *reports a container's endpoint* on a network when the response's entry
for that network in the container's `NetworkSettings.Networks` has a
non-empty `EndpointID`.

A *container's interface* on a network is the interface that the daemon adds to the
container's network namespace when the daemon attaches the container to that network.

A *valid interface name* is a name of 1 to 15 bytes, other than `.` and `..`,
that contains none of these bytes: 0x00, `/`, `:`, 0x09 to 0x0D, 0x20 and 0xA0.

<a id="network-readme-drivers-and-scopes"></a>

### Drivers and scopes

A *node-local driver* is `bridge`, `host`, `ipvlan`,
`macvlan`, or a driver of a managed plugin that reports the scope `local`.

A *Swarm-scoped network* is a network that the Swarm managers keep, and so a Swarm
object ([Terms and outcomes](../README.md#readme-terms-and-outcomes) in [Behavior specifications](../README.md)). A Swarm-scoped network of
a node-local driver is one that is created with `Scope` set to `swarm`
(`--scope swarm`). A network created with `ConfigOnly` set is not a
Swarm-scoped network and not a Swarm object, also where its create request sets
`Scope` to `swarm`. No network is Swarm-scoped on a daemon that is not in a
Swarm. [Attachments](../swarm/network/README.md#swarm-network-readme-attachments) in [Swarm networking behavior specifications](../swarm/network/README.md) defines
"a node's local attachment" to a Swarm-scoped network.

The `host` driver has the predefined network `host` on each node.

A requirement or an expectation about the networks of a driver, or about a request to
create one, covers neither of these:

- a network created with `ConfigOnly` set
- a request for another network of the host driver

<a id="network-readme-objects-across-a-restart"></a>

### Objects across a restart

Across a restart of the daemon ([Daemon restarts](../README.md#readme-daemon-restarts) in [Behavior specifications](../README.md)), the
inode of a network namespace's namespace file tells that namespace apart from every
other namespace. The ID of an HNS network tells that HNS network apart from every other
HNS network. A network namespace that the daemon created *remains* while, and only
while, a mount of it remains in the mount namespace that the daemon runs in.

The daemon *restores* a network, an endpoint or a port binding when the daemon sets
up that object again during its start, before its API responds. That includes an object
that the daemon removes later in the same start, such as an endpoint and the port
bindings of a container that the daemon stops at its start.

<a id="network-readme-names"></a>

## Names

Other limits of an expectation about a name are in [Limits](#network-readme-limits).

<a id="network-readme-names-and-records"></a>

### Names and records

The *embedded resolver* is the DNS server that the daemon runs for a container. The
*querying container* is the container that sends a DNS query to the embedded
resolver.

On a Windows node, a container sends a query to the embedded resolver when it sends the
query to the gateway address of a subnet of one of its `nat` networks that was
created without `com.docker.network.windowsshim.disable_gatewaydns` set to true.

A name *resolves* to an address when the embedded resolver answers a DNS query for
the name with that address.

In `<name>.<network>`, `<name>` stands for a name and `<network>` for the
name of a network. Both are placeholders, not literal text.

The embedded resolver *has records* for a name on a network when an endpoint on
that network has that name. An *endpoint's names* are its container's name, short
ID and hostname, and its network aliases. On a Linux node, the names of an endpoint on
the default bridge are instead the names, if any, that
`NetworkSettings.Networks.bridge.DNSNames` lists for its container. An
endpoint also has every name that differs from one of the endpoint's other names only in
the case of its letters.

An expectation about a reverse lookup holds for an address that, on the querying
container's networks, only one endpoint has.

An expectation about a name holds for a name that is not a `Links` alias of
the querying container. For a `<name>.<network>` query, such an expectation
holds where `<name>` is not a `Links` alias of the querying container.

An expectation about a name holds where the endpoints on the querying container's
networks that have that name, if any, are all on one network. Where the expectation
names endpoints that have the name, it holds where no other endpoint on the querying
container's networks has that name.

<a id="network-readme-nameservers-and-dns-options"></a>

### Nameservers and DNS options

A container's *upstream nameservers* are the nameservers, other than the embedded
resolver itself, that the embedded resolver forwards the container's queries to.

The *host's* `resolv.conf` is `/etc/resolv.conf`, also on a host that
runs systemd-resolved. An expectation that takes nameservers, search domains or options
from the host's `resolv.conf` takes them from that file as the file is when the
daemon last wrote the container's `/etc/resolv.conf`.

A container's *DNS options* are the options that the container was created with. If
the container was created without DNS options, its DNS options are the daemon's
`dns-opts`. The *options in effect* are the container's DNS options
when the container has any. Otherwise, they are the options in the host's
`resolv.conf`.

<a id="network-readme-settings-and-scope"></a>

## Settings and scope

<a id="network-readme-settings"></a>

### Settings

The implementation settings of the networking specs, besides those of
[Daemon settings and environment](../README.md#readme-daemon-settings) in [Behavior specifications](../README.md), are these:

| Setting            | What it changes                                           |
|--------------------|-----------------------------------------------------------|
| `firewall-backend` | Which firewall, iptables or nftables, the daemon programs |

The behavior settings of the networking specs, besides those of
[Daemon settings and environment](../README.md#readme-daemon-settings) in [Behavior specifications](../README.md), are these:

| Setting                   | What it changes                                                                                                         |
|---------------------------|-------------------------------------------------------------------------------------------------------------------------|
| `allow-direct-routing`    | Whether traffic that is routed to a container's address on a bridge network from outside the node reaches the container |
| `bip`                     | The address and subnet of the default bridge network's gateway                                                          |
| `bip6`                    | The IPv6 address and subnet of the default bridge network's gateway                                                     |
| `bridge`                  | The Linux bridge of the default bridge network, or no default bridge network                                            |
| `bridge-accept-fwmark`    | The firewall mark of the packets that bridge networks accept                                                            |
| `default-address-pools`   | The pools of the subnets of the node-local networks that a request creates without one                                  |
| `default-gateway`         | The IPv4 default gateway of the containers on the default bridge network                                                |
| `default-gateway-v6`      | The IPv6 default gateway of the containers on the default bridge network                                                |
| `default-network-opts`    | The driver options of the networks that a request creates without them                                                  |
| `default-runtime`         | The runtime of the containers that name none                                                                            |
| `dns`                     | The nameservers of the containers that name none                                                                        |
| `dns-opts`                | The resolver options of the containers that name none                                                                   |
| `dns-search`              | The search domains of the containers that name none                                                                     |
| `exec-opts`               | The options of the runtime, such as the default isolation of a Windows container                                        |
| `extensions`              | The extensions that the daemon starts                                                                                   |
| `fixed-cidr`              | The IPv4 range of the containers' addresses on the default bridge network                                               |
| `fixed-cidr-v6`           | The IPv6 range of the containers' addresses on the default bridge network                                               |
| `host-gateway-ip`         | The address that `host-gateway` stands for in a container's extra hosts                                                 |
| `host-gateway-ips`        | The addresses that `host-gateway` stands for in a container's extra hosts                                               |
| `icc`                     | Whether the containers on the default bridge network reach each other                                                   |
| `ip`                      | The host address of the ports that a container publishes without one                                                    |
| `ip-forward`              | Whether the daemon enables IP forwarding on the node                                                                    |
| `ip-forward-no-drop`      | Whether the daemon sets the policy of the filter FORWARD chain to drop                                                  |
| `ip-masq`                 | Whether the default bridge network masquerades its containers' egress                                                   |
| `ip6tables`               | Whether the daemon programs the IPv6 firewall                                                                           |
| `iptables`                | Whether the daemon programs the IPv4 firewall                                                                           |
| `ipv6`                    | Whether the default bridge network has IPv6                                                                             |
| `mtu`                     | The MTU of the default bridge network                                                                                   |
| `network-diagnostic-port` | The port of the daemon's network diagnostic server                                                                      |
| `resolv-conf`             | The host's resolver configuration that the daemon reads                                                                 |
| `runtimes`                | The runtimes that a container can name                                                                                  |
| `userland-proxy`          | Whether a proxy process relays the traffic to published ports                                                           |
| `userland-proxy-path`     | The program of the proxy that relays the traffic to published ports                                                     |
| `userns-remap`            | Whether containers run in a user namespace                                                                              |

The optional host service of the networking specs ([The baseline](../README.md#readme-baseline) in
[Behavior specifications](../README.md)) is firewalld.

<a id="network-readme-firewall-backends"></a>

#### Firewall backends

The *iptables backend* means that the daemon's `firewall-backend` is
`iptables`, the default. The *nftables backend* means that the daemon's
`firewall-backend` is `nftables`.

A *generation* is the firewall state that one release creates under one firewall
backend. A *previous generation* is a generation that a daemon left on the node
before the current start of the daemon. The expectations of a section with the title
"Cross-generation cleanup" are about state that the previous daemon of a start left on
the node ([Releases](../README.md#readme-releases) in [Behavior specifications](../README.md)).

<a id="network-readme-firewalld"></a>

#### firewalld

In the *firewalld configuration of an expectation*, firewalld's default zone
applies to the node's interfaces. Otherwise, firewalld's configuration is the one that
[The baseline](../README.md#readme-baseline) in [Behavior specifications](../README.md) gives an optional host service.

Where an expectation holds on a node where firewalld runs, the expectation holds there
with the firewalld configuration of the expectation and the firewalld configuration that
the daemon programs. [firewalld events](#network-readme-firewalld-events) says which firewalld
reloads, starts and stops an expectation covers, and how an expectation about such an
event is timed.

<a id="network-readme-limits"></a>

### Limits

This document states these limits ([Limits](../README.md#readme-limits) in [Behavior specifications](../README.md)):

- An expectation about a published port, or about traffic between a container and an
  address outside the container's networks, holds where each container that the port is
  published for, and each container that is the sender or the destination of the
  traffic, is on at least one network that is not `internal` when the traffic is sent.
  The `none` and `host` networks are not `internal`.
- An expectation about a query that the embedded resolver ([Names](#network-readme-names))
  forwards upstream, to a nameserver outside the networks of the container that sends
  the query, holds for a container that has external access
  ([Networks and interfaces](#network-readme-networks-and-interfaces)).
- An expectation about the addresses that a network allocates, or about its
  `Status.IPAM`, holds for a network that uses the default IPAM driver.
- While a container runs and has a network that is not `internal`, an expectation
  about reaching a port that the daemon publishes for the container on a bridge network,
  at an address of the node ([The node's addresses](#network-readme-the-nodes-addresses)), holds where the
  bridge network's gateway mode for the family of that address is not `routed`.
- An expectation that says that a published port answers holds at an address of the node
  only where the container has an address of the family of that address on the network
  of its gateway endpoint for that family
  ([Networks and interfaces](#network-readme-networks-and-interfaces)). For a container that has an endpoint
  on a bridge network, the expectation holds at that address only where that gateway
  endpoint is on a bridge network. In this limit, for a container that has no gateway
  endpoint for IPv6, its gateway endpoint for IPv4 takes the place of its gateway
  endpoint for IPv6.
- An expectation about a published port, or about traffic between two containers, also
  holds with `userland-proxy` false, other than at an IPv6 link-local
  address of the node for an expectation that says that a published port answers
  ([Port publishing](bridge-networking.md#bridge-networking-port-publishing) in [Bridge networking surface area](bridge-networking.md)). An example is
  an expectation about hairpin traffic to a published port. An expectation about the
  source address that a container observes does not cover an IPv6 link-local address of
  the node.
- An expectation about egress from a container on a network of a node-local driver, or
  from the containers of such a network, holds for a container whose default route for
  that traffic's IP version is through that network.
- An expectation about traffic that reaches a container on a bridge network at the
  container's IPv4 address, or that leaves the container through the network's IPv4
  gateway address, holds where the network does not have
  `com.docker.network.bridge.inhibit_ipv4`. That traffic includes the
  container's IPv4 egress and traffic to a published port at an IPv4 address of the
  node. It also includes traffic to a published port at an IPv6 address of the node,
  when the userland proxy relays that traffic to the container's IPv4 address.
- An expectation about a `POST /networks/{id}/connect` request or a `docker network connect` command for a running container holds for a container whose
  `HostConfig.NetworkMode` is none of `host`, `none` and
  `container:<name>`.
- An expectation covers only a container whose process does not exit between the
  earliest of the first action of the expectation, its first observation and a stop or a
  kill of the daemon that its *Applies to* paragraph states, and the last observation of
  the expectation, other than by an exit that the expectation states, that an action of
  the expectation causes, or that brings the container into a state in which the
  statement of the expectation sends a request, such as a start sent while the container
  is stopped. An action causes an exit where, because of the action, the daemon ends the
  process or sends the process a signal. A start of the container does not cause the
  exit of the process that it starts. Examples of an action that causes an exit are a
  request that stops the container, and a start of the daemon at which the daemon stops
  the container. An example of a container that such an expectation does not cover is a
  container whose command is `true`.

The networking specs do not cover a daemon in rootless mode yet.

On a node that is a system container ([The baseline](../README.md#readme-baseline) in [Behavior specifications](../README.md)), an
expectation about traffic between the node and another node or host holds only where all
of these hold:

- Each node and host that the traffic involves has an interface that is a port of one
  Linux bridge, which is the physical network between them.
- The firewall of the host that runs the system container does not filter the traffic on
  that bridge.

[Traffic](#network-readme-traffic), [Published ports](#network-readme-published-ports), [Drivers and scopes](#network-readme-drivers-and-scopes), [Names and records](#network-readme-names-and-records), [firewalld](#network-readme-firewalld), [firewalld events](#network-readme-firewalld-events), [The node's addresses](#network-readme-the-nodes-addresses), [Endpoint interfaces](network-common.md#network-common-endpoint-interfaces) in [Common networking surface area](network-common.md), [DOCKER-USER](bridge-networking.md#bridge-networking-ipt-chain-docker-user) in [Bridge networking surface area](bridge-networking.md), [Cross-generation cleanup](bridge-networking.md#bridge-networking-cross-generation-cleanup) in [Bridge networking surface area](bridge-networking.md), [Isolation](bridge-networking.md#bridge-networking-isolation) in [Bridge networking surface area](bridge-networking.md), the introduction of [Container DNS surface area](container-dns.md), [resolv.conf](container-dns.md#container-dns-file-resolv-conf) in [Container DNS surface area](container-dns.md) and [Forwarding](container-dns.md#container-dns-forwarding) in [Container DNS surface area](container-dns.md) give further limits. The limits of [Limits in a Swarm](../swarm/network/README.md#swarm-network-readme-limits-in-a-swarm) in [Swarm networking behavior specifications](../swarm/network/README.md) also hold where the conventions of that README hold.

<a id="network-readme-timing"></a>

## Timing

The timing of the effects in a Swarm is in [Swarm behavior specifications](../swarm/README.md) and
[Swarm networking behavior specifications](../swarm/network/README.md).

<a id="network-readme-firewalld-events"></a>

### firewalld events

A *firewalld event* is a firewalld reload, firewalld starting or firewalld stopping
while the daemon runs. A firewalld event is a change whose effect holds within 30
seconds of the event. An expectation about that effect is read as an expectation that
links a 30-second ceiling timed from the event. For such an expectation, a change to
firewalld is also a later change that ends the interval in which its statement holds.
Such an expectation covers a firewalld that removes the iptables rules and chains that
the daemon created on that event, and one that keeps them. An expectation that names
none of these events does not cover them.

<a id="network-readme-observed-from"></a>

## Observed from

The networking specs use these vantage points, besides those of
[Vantage points](../README.md#readme-vantage-points) in [Behavior specifications](../README.md):

| Code       | Vantage point                                                                                                                                                                                                                                                                                                          |
|------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `underlay` | The physical network between nodes. Its traffic can be observed at any host on it, including at a node's own network interfaces. Traffic on it can come from any host on it other than the node under test, such as another node, or a container outside the node under test that is attached to the physical network. |
| `client`   | A host other than the node under test that can reach one of the node's addresses. It can be another node of the same Swarm.                                                                                                                                                                                            |

In the networking specs, `node` observes from the node's host network namespace.

<a id="network-readme-the-sender"></a>

### The sender

In an expectation observed from `ctr`, the *sender* is the container that sends.
From `node`, the sender is a process in the node's host network namespace. Otherwise,
the sender is the `client`.

<a id="network-readme-the-nodes-addresses"></a>

### The node's addresses

Where an expectation refers to the *node's address*, or to any address of the node,
it holds at each address that is assigned to an interface in the node's host network
namespace and that the sender can reach. A client can reach the node's addresses on the
networks that the client shares with the node. A client can also reach an address of the
node that the expectation gives the client a route to. A route that the expectation does
not name is not part of its setup. From a container, the node's addresses include the
gateway addresses of every bridge network of the node, whether or not the sending
container is attached to that network. From a container, the node's addresses do not
include a loopback address, which is the container's own. For a port published on a host
address, the node's address is that address. [Limits](#network-readme-limits) gives the
limits of an expectation about a published port at an address of the node.

<a id="network-readme-host-requirements"></a>

## Host requirements

The settings that the host requirements of the networking specs use are these:

| Setting            | Holds when                                                                                                                          |
|--------------------|-------------------------------------------------------------------------------------------------------------------------------------|
| `iptables-backend` | The daemon option `firewall-backend` is `iptables`                                                                                  |
| `nftables-backend` | The daemon option `firewall-backend` is `nftables`                                                                                  |
| `iptables-legacy`  | The program, `iptables` or `ip6tables`, that the requirement is about and that the daemon runs is the legacy implementation         |
| `iptables-nft`     | The program, `iptables` or `ip6tables`, that the requirement is about and that the daemon runs is the nftables-based implementation |
| `iptables`         | The daemon option `iptables` is true                                                                                                |
| `nft-command`      | The daemon runs the **nft** command: its build does not [embed libnftables](../../../project/PACKAGERS.md#embedded-nftables)        |

The requirements of [Common networking surface area](network-common.md), and [*BR-HOST-NO-FORWARD-DROP*](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), cover every document of the networking specs and of the Swarm networking specs. The requirements of [Container DNS surface area](container-dns.md) also cover [Swarm networking surface area](../swarm/network/swarm-networking.md), [Swarm networking: traffic](../swarm/network/swarm-traffic.md) and [Swarm networking: lifecycle](../swarm/network/swarm-lifecycle.md). [Host requirements](../swarm/network/README.md#swarm-network-readme-host-requirements) in [Swarm networking behavior specifications](../swarm/network/README.md) names the Swarm networking requirements that also cover these specs.

The tags of the host requirements of the networking specs
([Host requirements](../README.md#readme-host-requirements) in [Behavior specifications](../README.md)) are these:

| Tag       | Feature              |
|-----------|----------------------|
| `macvlan` | The `macvlan` driver |

* [Common networking surface area](network-common.md)
  * [Requirements](network-common.md#network-common-requirements)
  * [Rationales](network-common.md#network-common-rationales)
  * [Host requirements](network-common.md#network-common-host-requirements)
  * [Network API](network-common.md#network-common-network-api)
  * [Endpoint interfaces](network-common.md#network-common-endpoint-interfaces)
  * [The macvlan driver](network-common.md#network-common-the-macvlan-driver)
  * [Default gateway](network-common.md#network-common-default-gateway)
  * [`/etc/hosts`](network-common.md#network-common-file-etc-hosts)
  * [Driver properties](network-common.md#network-common-driver-properties)
  * [Daemon restart](network-common.md#network-common-daemon-restart)
* [Bridge networking surface area](bridge-networking.md)
  * [Requirements](bridge-networking.md#bridge-networking-requirements)
  * [Rationales](bridge-networking.md#bridge-networking-rationales)
  * [Host requirements](bridge-networking.md#bridge-networking-host-requirements)
  * [Firewall anchors & host integration](bridge-networking.md#bridge-networking-firewall-anchors-host-integration)
  * [Network and endpoint options](bridge-networking.md#bridge-networking-network-and-endpoint-options)
  * [Data path](bridge-networking.md#bridge-networking-data-path)
  * [Deliberately not asserted](bridge-networking.md#bridge-networking-deliberately-not-asserted)
* [ipvlan networking surface area](ipvlan-networking.md)
  * [Requirements](ipvlan-networking.md#ipvlan-networking-requirements)
  * [Host requirements](ipvlan-networking.md#ipvlan-networking-host-requirements)
  * [Endpoint options](ipvlan-networking.md#ipvlan-networking-endpoint-options)
  * [Networks and interfaces](ipvlan-networking.md#ipvlan-networking-networks-and-interfaces)
* [Container DNS surface area](container-dns.md)
  * [Requirements](container-dns.md#container-dns-requirements)
  * [Rationales](container-dns.md#container-dns-rationales)
  * [Host requirements](container-dns.md#container-dns-host-requirements)
  * [`resolv.conf`](container-dns.md#container-dns-file-resolv-conf)
  * [Names and answers](container-dns.md#container-dns-names-and-answers)
  * [Forwarding](container-dns.md#container-dns-forwarding)
  * [Port 53 in the container](container-dns.md#container-dns-port-53-in-the-container)
  * [Deliberately not asserted](container-dns.md#container-dns-deliberately-not-asserted)
* [Writing the networking specs](authoring.md)
  * [A case that tells the outcomes apart](authoring.md#network-authoring-a-case-that-tells-the-outcomes-apart)
  * [Host requirements](authoring.md#network-authoring-host-requirements)
  * [Settings that change a container's networking as a whole](authoring.md#network-authoring-whole-container-settings)
