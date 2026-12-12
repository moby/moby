<!-- Code generated from src/swarm/network/README.rst by "make md". DO NOT EDIT. -->

# Swarm networking behavior specifications

Each document here specifies a part of the networking of a node in a Swarm. The Swarm
networking specs extend the networking specs of [Networking behavior specifications](../../network/README.md) to a node in
a Swarm, by the carry-over rule of [Swarm behavior specifications](../README.md). In this document, the networking
specs are the specs that [Networking behavior specifications](../../network/README.md) covers, and not the Swarm
networking specs. This document gives the conventions that only the Swarm networking
specs use. This document covers these documents:

| Document                                                          | Scope                                                                                                                                                                                                                      |
|-------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [Swarm networking surface area](swarm-networking.md)              | Swarm networking: the cluster settings that change its verdicts, the node addresses of init and join, Swarm-scoped networks, the overlay network driver's options and networks, and the ingress network. Not yet complete. |
| [Swarm networking: traffic](swarm-traffic.md)                     | Traffic in a Swarm: what a container observes, reachability between containers, service discovery, load balancing, published ports and egress. Not yet complete.                                                           |
| [Swarm networking: lifecycle](swarm-lifecycle.md)                 | A Swarm over time and on the wire: encryption, the wire format, restarts, convergence, churn, exhaustion, failure reporting and the firewall state that belongs to Swarm and the overlay driver. Not yet complete.         |
| [Common networking surface area in a Swarm](network-common.md)    | The cases of [Common networking surface area](../../network/network-common.md) that need a Swarm. Not yet complete.                                                                                                        |
| [Bridge networking surface area in a Swarm](bridge-networking.md) | The cases of [Bridge networking surface area](../../network/bridge-networking.md) that need a Swarm. Not yet complete.                                                                                                     |
| [Container DNS surface area in a Swarm](container-dns.md)         | The cases of [Container DNS surface area](../../network/container-dns.md) that need a Swarm. Not yet complete.                                                                                                             |

These documents are one spec ([IDs](#swarm-network-readme-ids)). The Swarm networking
documents that mirror no document ([Mirrors](../../README.md#readme-mirrors) in [Behavior specifications](../../README.md)) are
these:

<a id="swarm-network-readme-documents-that-mirror-none"></a>
* [Swarm networking surface area](swarm-networking.md)
* [Swarm networking: traffic](swarm-traffic.md)
* [Swarm networking: lifecycle](swarm-lifecycle.md)

<a id="swarm-network-readme-swarm-scoped-networks"></a>

## Swarm-scoped networks

<a id="swarm-network-readme-drivers-overlay-and-ingress-networks"></a>

### Drivers, overlay and ingress networks

A *multi-host driver* is `overlay`, or a driver of a managed plugin that
reports the scope `global` in its capabilities.

The driver of a Swarm-scoped network ([Drivers and scopes](../../network/README.md#network-readme-drivers-and-scopes) in
[Networking behavior specifications](../../network/README.md)) is a multi-host driver or a node-local driver.

A Swarm-scoped network created with `Ingress` set is an *ingress
network*. The network that `POST /swarm/init` creates is a network created with
`Ingress` set. A Swarm-scoped network named `ingress` with the label
`com.docker.swarm.internal` in `Labels` is also an ingress network,
whatever its driver and the label's value, and also where another ingress network
existed when it was created ([*SWARM-INGRESS-LABEL-SECOND*](swarm-networking.md#SWARM-INGRESS-LABEL-SECOND)).

An ingress network exists from when `GET /networks` on a manager first lists it,
after `POST /swarm/init` or the `POST /networks/create` that creates the
network. The ingress network exists until the response to the `DELETE /networks/{id}` that deletes the network. *The ingress network* is the ingress
network that exists in the Swarm. A Swarm is *without an ingress network* while no
ingress network exists.

In the Swarm networking specs, an *overlay network* is a network of the
`overlay` driver other than the ingress network.

A network is *encrypted* when, and only when, it is a network of the
`overlay` driver and the `Options` of the request that creates the
network have the key `encrypted`, whatever the value of that key. An
*encrypted overlay network* is an overlay network that is encrypted. A
*cleartext overlay network* is an overlay network that is not encrypted.

The entries of the `com.docker.network.driver.overlay.vxlanid_list` of a network
of the `overlay` driver are the parts of the option's value that its commas
separate. An empty value has one entry, which is empty. The first entry gives the
network's first IPv4 subnet its VNI, the second entry its second IPv4 subnet, and so on,
in the order of the IPv4 subnets in the `IPAM.Config` of the request that
creates the network. A network created without an IPv4 subnet in
`IPAM.Config` has one IPv4 subnet. An entry after the entry of the network's
last IPv4 subnet gives no subnet a VNI.

<a id="swarm-network-readme-allocation"></a>

### Allocation

A Swarm-scoped network is *allocated* once `GET /networks/{id}` on any
manager reports the network's `Driver`. From that moment, the network is
allocated for an expectation about any manager. A Swarm-scoped network *cannot be
allocated* while, and only while, it is a network of the `overlay` driver that
is not allocated and any of these holds:

- A VNI that the network's `com.docker.network.driver.overlay.vxlanid_list`
  gives to a subnet of the network is the VNI of another subnet of the network, or of an
  allocated network of the `overlay` driver other than the network.
- The network is created without a subnet and uses the default IPAM driver, and each
  subnet that has the Swarm's `SubnetSize` as its length and that is inside a
  prefix of the Swarm's `DefaultAddrPool` overlaps a subnet of another
  allocated network of the `overlay` driver that uses the default IPAM driver.
  That other network's subnet can be one that its create request gave.
- The network's requested subnet overlaps a subnet of another allocated network of the
  `overlay` driver, where both networks use the default IPAM driver.
- The request that creates the network gives an IPv6 subnet in `IPAM.Config`,
  and the network uses the default IPAM driver. A network created with
  `EnableIPv6` set and without an IPv6 subnet in `IPAM.Config`
  does not meet this condition.
- The network uses the default IPAM driver, and two subnets that the request that
  creates the network gives in `IPAM.Config` overlap.
- The network uses the default IPAM driver, and the request that creates the network
  gives, as the `Gateway` of a subnet whose prefix length is 30 or less, the
  first or the last address of that subnet.
- The network's `com.docker.network.driver.overlay.vxlanid_list` has an entry
  that is not a string of one or more of the digits 0 to 9 with a value below
  4294967296, or gives a subnet of the network a VNI of 16777216 or more.

An example of a network that cannot be allocated and then can be is a network whose
requested subnet overlaps the subnet of another network that a `DELETE /networks/{id}` request then deletes.

<a id="swarm-network-readme-networks-of-node-local-drivers"></a>

### Networks of node-local drivers

The expectations of the networking specs that hold for a network of a node-local driver,
whether or not they name the driver, also hold for a Swarm-scoped network of that
driver. In such an expectation, a node has a Swarm-scoped network while `GET /networks` on the node lists the network.

An expectation of the networking specs about a network of a node-local driver has these
limits for a Swarm-scoped network of that driver:

- The node in an expectation is the node of the container that the expectation names.
- An expectation about two containers on the network holds for containers on the same
  node.

The *configuration of a Swarm-scoped network* of a node-local driver on a node is
its options, its `EnableIPv4` and `EnableIPv6` settings and its
IPAM configuration on that node. For a network created with `ConfigFrom`, it
is that of the config-only network that `ConfigFrom` names on that node
([*SWARM-SCOPED-CONFIG-FROM-WORKER*](swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-WORKER)). For a network created without
`ConfigFrom`, it is no options, `EnableIPv4` true,
`EnableIPv6` true where its create request sets `EnableIPv6` to
`true`, and false otherwise, the default IPAM driver and no subnet.

In an expectation of the networking specs that holds for a Swarm-scoped network of a
node-local driver, the network's options, its `EnableIPv4` and
`EnableIPv6` settings and its IPAM configuration on a node are those of the
configuration of the Swarm-scoped network on that node.

An expectation that names the configuration of a Swarm-scoped network, and an
expectation of the networking specs about a Swarm-scoped network of a node-local driver,
cover a network of a node-local driver created without `ConfigFrom` only
where its create request gives no options, no `IPAM.Options` and no
`IPAM.Config`, gives no `IPAM.Driver` other than `default`, and
does not give `EnableIPv4` as `false`.

<a id="swarm-network-readme-predefined-networks-and-names"></a>

### Predefined networks and names

The *Swarm's predefined networks* are the two Swarm-scoped networks named
`bridge` and `host` that a manager has, whose `Labels`
include `com.docker.swarm.predefined`. The term "predefined network" does not include
them. In a Swarm, the `host` driver also has the Swarm's predefined
`host` network.

A request that names `bridge` or `host`, by name or as
`HostConfig.NetworkMode`, names the node's predefined network and not a Swarm
object, unless the request is `GET /networks/{id}` with the query
`scope=swarm`, or names the network among the networks of a service's task
template in `POST /services/create` or `POST /services/{id}/update`.

<a id="swarm-network-readme-terms-of-a-swarm"></a>

## Terms of a Swarm

The terms of every Swarm spec are in [Terms of a Swarm](../README.md#swarm-readme-terms-of-a-swarm) in
[Swarm behavior specifications](../README.md).

<a id="swarm-network-readme-attachments"></a>

### Attachments

A node has a *local attachment* to a network from when a running standalone
container of the node is on the network. A node also has a local attachment to each
network of a task of the node, from when `GET /tasks` first reports the task's
`Status.State` as `ready`, `starting` or `running`. The local
attachment lasts while that container runs or while the task is in one of those states,
and after that until the node's daemon deletes its own copy of the network. A manager
deletes its own copy too, although `GET /networks` on the manager still lists
the network. Every local attachment of a node also ends when the node's daemon stops or
is killed. Each node of a Swarm also has a local attachment to an ingress network
created with `Ingress` set, until the network is deleted. No node has a local
attachment to the Swarm's predefined networks
([Swarm-scoped networks](#swarm-network-readme-swarm-scoped-networks)).

[Local attachments to an ingress network](#swarm-network-readme-local-attachments-to-an-ingress-network) gives when a node's
local attachment to an ingress network starts.

For a Swarm-scoped network, the interval in which [*PRIN-NODE-LOCAL*](../../principles.md#PRIN-NODE-LOCAL) lets the
network use a node-local object on a node starts with the node's local attachment to the
network. It ends when the local attachment has ended and the node's daemon has removed
what it set up for the network. After the daemon stops or is killed, the restarted
daemon removes it. A node itself uses an ingress network, for the routing of
ingress-mode ports, during its local attachment to the network.

A service *requests an endpoint option* on a network when the
`DriverOpts` of the network's entry in the `Networks` of the
service's `TaskTemplate` give the option. The options of the endpoint of the
container of a service's task on a network, such as
`com.docker.network.endpoint.ifname`, are the `DriverOpts` of that
network's entry in the `Networks` of the task's `Spec`, as
`GET /tasks` reports them.

A container *names a network* by the `NetworkID` of its endpoint
settings for the network where that `NetworkID` is not empty and the key of
those endpoint settings is none of `default`, the name of a predefined network of the
node, and `container:<name>`. Otherwise, the container names the network by the key of
those endpoint settings.

<a id="swarm-network-readme-endpoints-and-addresses"></a>

### Endpoints and addresses

A node's *load-balancer endpoint* on an overlay network or an ingress network is
the endpoint that the node's daemon creates on the network for the network's load
balancing, outside every container.

A VIP *load-balances* across a set of tasks when every task in the set receives at
least one of the flows to the VIP.

The addresses that a start of a container requests on a network are those that the
`IPAMConfig.IPv4Address` and the `IPAMConfig.IPv6Address` of the
container's entry for the network in `NetworkSettings.Networks` give. The
addresses that a connect requests are those that the
`EndpointConfig.IPAMConfig.IPv4Address` and the
`EndpointConfig.IPAMConfig.IPv6Address` of its request give. A container's
*static addresses* on a network are the addresses that a start of the container
requests on the network.

An address is *in use* on a network while a running container, on any node, has
that address on the network. An address is also in use on a network while `GET /tasks` on a manager lists a task that has that address on the network and whose
`Status.State` is `new`, `allocated`, `pending`, `assigned`,
`accepted`, `preparing`, `ready`, `starting` or `running`. That task can be a
task of a service or an attachment task, also an attachment task of an earlier start or
connect of the container that requests the address. The address is in use whatever the
state of the task's container, and whether or not that container has reported healthy.
Whether an address that a start or a connect requests is in use or available is decided
without the attachment task of that start or connect, and without the endpoint that that
start or connect gives the container. An address is *available on a network* when
the address is inside the network's subnets, is not in use on the network, and is none
of these addresses:

- the gateway address of one of the network's subnets
- the network address of one of the network's subnets
- the broadcast address of one of the network's subnets
- the virtual IP address of a service on the network
- the address of a node's load-balancer endpoint on the network

<a id="swarm-network-readme-names"></a>

### Names

<a id="swarm-network-readme-names-and-records"></a>

#### Names and records

In the rules of [Names and records](../../network/README.md#network-readme-names-and-records) in [Networking behavior specifications](../../network/README.md),
these also hold:

- On an overlay network, the endpoint of a service's task counts as an endpoint only
  while the task is a running task ([Terms of a Swarm](../README.md#swarm-readme-terms-of-a-swarm) in
  [Swarm behavior specifications](../README.md)).
- A service's network aliases are not network aliases of its tasks' endpoints.
- An endpoint on an ingress network, and a container's endpoint on the node's gateway
  network ([*SWARM-NETGW-GWBRIDGE-ENDPOINT*](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT)), have no names.
- On a Windows node, a container also sends a query to the embedded resolver when it
  sends the query to the gateway address of a subnet of one of its networks of the
  `overlay` driver.

`<service>` is the name of a service. `<alias>` is one of the service's
network aliases. Where an expectation says that a name resolves to the addresses of
tasks, those addresses are the tasks' addresses on one of the overlay networks that the
querying container shares with the service. That overlay network is not the ingress
network. Those addresses are all on the same network.

An expectation that says that a name resolves, of a Swarm networking document that
mirrors no document ([listed in the introduction](#swarm-network-readme-documents-that-mirror-none)), is about A queries for the name.

An expectation about a name holds where no service on the querying container's networks,
other than those that the expectation names, has that name ([Names](../../network/README.md#network-readme-names)
in [Networking behavior specifications](../../network/README.md)).

<a id="swarm-network-readme-nameservers-and-dns-options"></a>

#### Nameservers and DNS options

For the container of a service's task, the `--dns` nameservers, the search
domains and the DNS options that the container was created with are the
`Nameservers`, `Search` and `Options` of the
`DNSConfig` in the service's container spec. Where the container spec has no
`DNSConfig`, or its `DNSConfig` gives no value in one of those
three fields, the task's container was created without the nameservers, search domains
or DNS options of that field.

<a id="swarm-network-readme-data-path"></a>

### Data path

A node's *gateway network* is the bridge network through which containers on the
node's non-internal overlays reach the physical network.

The *inner MTU* of a container's interface on an overlay network or on an ingress
network is the MTU of that interface. `base` of an overlay network or of an ingress
network is the value of the network's `com.docker.network.driver.mtu` option, or
1500 when the option is 0 or not set.

The *data-path port* is the `DataPathPort` that `GET /info` on a
manager reports in `Swarm.Cluster`.

A node's *data-path address* comes from the last `POST /swarm/init` or
`POST /swarm/join` request that succeeded on the node. Where that request gives
an IP address as its `DataPathAddr`, the data-path address is that IP
address. Where that request gives the name of a network interface as its
`DataPathAddr`, the data-path address is the IPv4 address that the interface
has when the request is made, or its IPv6 address where the interface then has no IPv4
address. Where that request gives no `DataPathAddr`, the data-path address is
the address that `GET /info` on the node reports as `Swarm.NodeAddr`
after that request responds, while the node is in the Swarm that the request inits or
joins. A node keeps that data-path address after it leaves the Swarm, until another
`POST /swarm/init` or `POST /swarm/join` request succeeds on the node.

<a id="swarm-network-readme-published-ports"></a>

### Published ports

A *service's published port* is a port number and a protocol, as the
`PublishedPort` and `Protocol` of an entry in the service's
`EndpointSpec.Ports` give them. The target port of a service's published port
is the `TargetPort` of that entry. A request gives a service a
*published port in ingress mode* when the port's `PublishMode` is
`ingress`, is not set, or is a value that the API reference does not list. The rules
that [Published ports](../../network/README.md#network-readme-published-ports) in [Networking behavior specifications](../../network/README.md) gives for a
published port also hold for a service's published port, where the containers that the
port is published for are the containers of the service's tasks. For the definition of a
host port that a process uses ([Published ports](../../network/README.md#network-readme-published-ports) in
[Networking behavior specifications](../../network/README.md)), a process of each node in the Swarm uses a host port while
`GET /services` reports that host port as the `PublishedPort` of a
published port in ingress mode of a service.

<a id="swarm-network-readme-node-local-failures"></a>

### Node-local failures

*Cluster-scoped configuration* is what a node programs for the Swarm outside the
network namespace of any one task or container. Examples are encryption parameters for a
peer, a load-balancer backend, the firewall rules that publish an ingress port, and an
FDB entry. A task's ingress rules in its own network namespace are not cluster-scoped
configuration.

A *node-local failure* is a failure of one node to program cluster-scoped
configuration. Examples are a failure to program a load-balancer service or backend, to
publish or unpublish an ingress port, to program an overlay peer, and to program an
IPsec security association or policy for a peer.

Each of these is a failure to program the load-balancer service:

- a failure to add or remove a VIP alias on a load-balancer endpoint, or to find that
  endpoint's interface
- under the iptables backend, a failure to add the service's firewall-mark rule
- under the nftables backend, a failure to apply a `dsr` network's
  direct-routing table

Under the nftables backend, a failure to apply the nat table when a load-balancer
backend is added is a failure to program that load-balancer backend.

<a id="swarm-network-readme-objects-across-a-restart"></a>

### Objects across a restart

Across a restart of the daemon ([Daemon restarts](../../README.md#readme-daemon-restarts) in [Behavior specifications](../../README.md)), a
bridge or VXLAN device in the namespace of an overlay network is told apart by the
namespace that holds it ([Objects across a restart](../../network/README.md#network-readme-objects-across-a-restart) in
[Networking behavior specifications](../../network/README.md)).

<a id="swarm-network-readme-observed-from"></a>

## Observed from

In an expectation observed from `task`, the sender is the container of the task that
sends ([The sender](../../network/README.md#network-readme-the-sender) in [Networking behavior specifications](../../network/README.md)). From the
container of a task, the node's addresses are those from a container
([The node's addresses](../../network/README.md#network-readme-the-nodes-addresses) in [Networking behavior specifications](../../network/README.md)).

In a Swarm networking document that mirrors no document ([listed in the
introduction](#swarm-network-readme-documents-that-mirror-none)), a `ctr` is a
standalone container attached to an `attachable` overlay.

<a id="swarm-network-readme-settings"></a>

## Settings

The behavior settings of the Swarm networking specs ([Daemon settings and environment](../../README.md#readme-daemon-settings) in
[Behavior specifications](../../README.md)), besides those of [Settings](../../network/README.md#network-readme-settings) in
[Networking behavior specifications](../../network/README.md) and those of [Daemon settings](../README.md#swarm-readme-daemon-settings) in
[Swarm behavior specifications](../README.md), are these:

| Setting                        | What it changes                                                                            |
|--------------------------------|--------------------------------------------------------------------------------------------|
| `network-control-plane-mtu`    | The size of the packets that the nodes of a Swarm exchange the state of networks in        |
| `swarm-default-advertise-addr` | The address that a node advertises when the request that inits or joins a Swarm gives none |

The cluster settings of the Swarm networking specs ([Cluster settings](../README.md#swarm-readme-cluster-settings)
in [Swarm behavior specifications](../README.md)), besides those that [Swarm behavior specifications](../README.md) lists, are these:

| Setting           | What it changes                                                                          |
|-------------------|------------------------------------------------------------------------------------------|
| `DataPathPort`    | The UDP port of the VXLAN traffic between Linux nodes                                    |
| `DefaultAddrPool` | The pools of the subnets of the Swarm-scoped networks that a request creates without one |
| `SubnetSize`      | The prefix length of the subnets that the Swarm's default address pools give             |

<a id="swarm-network-readme-firewalld-in-a-swarm"></a>

### firewalld in a Swarm

On a node in a Swarm, the firewalld configuration of an expectation
([firewalld](../../network/README.md#network-readme-firewalld) in [Networking behavior specifications](../../network/README.md)) also includes
configuration that a firewalld reload keeps and that opens the traffic that
[*SWARM-HOST-FIREWALL-MANAGER-PORTS*](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [*SWARM-HOST-FIREWALL-CLUSTER-PORTS*](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS) or
[*SWARM-HOST-FIREWALL-ESP*](swarm-networking.md#SWARM-HOST-FIREWALL-ESP) names, for an expectation that needs that requirement
([Host requirements](../../README.md#readme-host-requirements) in [Behavior specifications](../../README.md)).

<a id="swarm-network-readme-limits-in-a-swarm"></a>

## Limits in a Swarm

[Networks of node-local drivers](#swarm-network-readme-networks-of-node-local-drivers), [Names and records](#swarm-network-readme-names-and-records), [Observed from](#swarm-network-readme-observed-from), [firewalld in a Swarm](#swarm-network-readme-firewalld-in-a-swarm), [Swarm-scoped networks](swarm-networking.md#swarm-networking-swarm-scoped-networks) in [Swarm networking surface area](swarm-networking.md), [Overlay networks](swarm-networking.md#swarm-networking-overlay-networks) in [Swarm networking surface area](swarm-networking.md), [Health and drain](swarm-traffic.md#swarm-traffic-health-and-drain) in [Swarm networking: traffic](swarm-traffic.md), [Published ports](swarm-traffic.md#swarm-traffic-published-ports) in [Swarm networking: traffic](swarm-traffic.md), [Hairpin](swarm-traffic.md#swarm-traffic-hairpin) in [Swarm networking: traffic](swarm-traffic.md), [Failure & lifecycle](swarm-lifecycle.md#swarm-lifecycle-failure-lifecycle) in [Swarm networking: lifecycle](swarm-lifecycle.md) and the introduction of [Container DNS surface area in a Swarm](container-dns.md) give further limits. The limits of [Limits](../../network/README.md#network-readme-limits) in [Networking behavior specifications](../../network/README.md) and of [Limits in a Swarm](../README.md#swarm-readme-limits-in-a-swarm) in [Swarm behavior specifications](../README.md) also hold.

<a id="swarm-network-readme-standalone-containers-and-connects"></a>

### Standalone containers and connects

An expectation of the networking specs about a standalone container on a Swarm-scoped
network, or about a `POST /networks/{id}/connect` request or a `docker network connect` command that names a standalone container and such a network, whatever
its outcome, holds only where an expectation of
[Swarm-scoped networks](swarm-networking.md#swarm-networking-swarm-scoped-networks) in [Swarm networking surface area](swarm-networking.md) states that the
container attaches to the network. For this limit, the rule of [Refusals](../../README.md#readme-refusals) in
[Behavior specifications](../../README.md) takes no request out of the scope of an expectation of that section.

An expectation of a Swarm networking document that mirrors no document ([listed in
the introduction](#swarm-network-readme-documents-that-mirror-none)) about a
`POST /containers/{id}/start` or a `POST /networks/{id}/connect`
request, or about a `docker` command that sends such a request, covers only a
request for a standalone container. Such an expectation does not cover a request for the
container of a service's task, whether that container is created, stopped or running. An
expectation of the networking specs about `POST /networks/{id}/connect` for the
container of a service's task covers only a connect to a network that is not
Swarm-scoped.

Take a `POST /containers/{id}/start` for a standalone container on a
Swarm-scoped network, or a `POST /networks/{id}/connect` of a standalone
container to such a network, that is sent after another such request on the same node
for the same network is sent and before that other request responds. An expectation
states nothing about how long after it is sent that request responds, or its attachment
task enters a state or stops being listed
([Attachment tasks](#swarm-network-readme-attachment-tasks)). The other statements of an expectation
about that request and its attachment task hold. This also holds for a `docker`
command that sends such a request.

An expectation about a standalone container on a Swarm-scoped network, or about a
connect to such a network, covers only a container or a connect request that names the
network by its full ID or its name ([Attachments](#swarm-network-readme-attachments)). Where a
container's endpoint settings for the network are keyed by the network's name and have
an empty `NetworkID`, or a connect request names the network by its name, the
expectation covers that container or that request only where no network that is not
Swarm-scoped has that name on the container's node.

An expectation of a Swarm networking document that mirrors no document ([listed in
the introduction](#swarm-network-readme-documents-that-mirror-none)) about traffic
between two containers holds where each of the two is a service task or a `ctr`
([Observed from](#swarm-network-readme-observed-from)).

<a id="swarm-network-readme-addresses-and-the-data-path"></a>

### Addresses and the data path

An expectation holds only in a Swarm whose nodes all have data-path addresses of one IP
version, and where the route of each node whose daemon runs, for its VXLAN traffic to
the other nodes, selects the node's data-path address as the source address. An
expectation about traffic that a network of the `overlay` driver carries in
VXLAN packets between a Linux node and a Windows node holds only when the data-path
addresses of those two nodes are IPv4. The egress of a container on one of those two
nodes to an address of the other node is not such traffic.

An expectation about a `POST /swarm/init` or `POST /swarm/join` request
that gives the name of a network interface, with or without a port, in a field such as
`AdvertiseAddr`, `ListenAddr` or `DataPathAddr`, holds
only for an interface that has at most one IPv4 address and at most one IPv6 address
when the request is made. Both counts include link-local addresses.

An expectation about an overlay network that uses an IPAM driver other than the default
IPAM driver holds where that IPAM driver allocates the network's subnets and addresses
for the leader.

<a id="swarm-network-readme-ingress-gateway-networks-and-vips"></a>

### Ingress, gateway networks and VIPs

An expectation about a published port in ingress mode holds in a Swarm where an ingress
network exists and is allocated ([Allocation](#swarm-network-readme-allocation)).

An expectation that involves the ingress network
([Drivers, overlay and ingress networks](#swarm-network-readme-drivers-overlay-and-ingress-networks)) holds for an ingress
network that is not `internal` and whose options do not have the key `dsr`,
whatever the value of that key. Such an expectation holds while only one ingress network
exists.

An expectation that involves a node's gateway network holds for a gateway network that
the daemon created ([Egress & the gateway network](swarm-traffic.md#swarm-traffic-egress-the-gateway-network) in
[Swarm networking: traffic](swarm-traffic.md)). Such an expectation also holds for a gateway network that the
operator created with the daemon's gateway options, without `EnableIPv6`, and
with no other option than a subnet and a gateway. The *daemon's gateway options*
are all of these:

- `com.docker.network.bridge.name` set to `docker_gwbridge`.
- `com.docker.network.bridge.enable_icc` set to `false`.
- `com.docker.network.bridge.enable_ip_masquerade` set to `true`.

On an overlay network with more than one subnet, an expectation about traffic to a VIP
holds for the VIP and a backend task only when both are in the subnet of the
load-balancer endpoint of the client's node on that network.

<a id="swarm-network-readme-the-swarms-host-network"></a>

### The Swarm's host network

For a task whose `Spec` names the Swarm's predefined `host` network
together with another network, the Swarm networking specs state only what
[*SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED*](swarm-networking.md#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED) states. The same holds for a task
whose `Spec` names the Swarm's predefined `host` network, of a
service that had a port in ingress mode at some moment since the task was created.

<a id="swarm-network-readme-timing"></a>

## Timing

<a id="swarm-network-readme-convergence-ceilings"></a>

### Convergence ceilings

The ceilings of the Swarm networking specs are the items of this section
([Convergence ceilings](../README.md#swarm-readme-convergence-ceilings) in [Swarm behavior specifications](../README.md)).

For an expectation whose verdict is read from traffic, and that links the reassignment
ceiling, that ceiling is timed from the latest of these moments:

- each start that the expectation or [Convergence ceilings](#swarm-network-readme-convergence-ceilings)
  gives for a change that the expectation is about
- the latest moment at which a task that the traffic involves becomes a running task
  ([Terms of a Swarm](../README.md#swarm-readme-terms-of-a-swarm) in [Swarm behavior specifications](../README.md)), or at which a request
  responds that starts a standalone container that the traffic involves, or that
  connects that container, while it runs, to a network

<a id="SWARM-CEIL-REASSIGNMENT"></a>

**Convergence ceiling SWARM-CEIL-REASSIGNMENT**: Reassignment

*Seconds:* 300

*Bounds:* [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED)

An address moving to another endpoint, a task replaced by one on another node, or a
new task, service or endpoint. The effect of a removal is in this class, timed from
when the request that deletes the object responds. So is the effect of an addition,
such as a new task, service or endpoint, or a task's change to healthy. The effect
of an addition is timed from when the request that makes the addition responds, or,
for a new task, from when the task becomes a running task, whichever is later. Where
no request makes it, it is timed from when the new task becomes a running task, or,
for a task's change to healthy, from when the task's node emits the container's
`health_status` event. So is the effect of a change that is neither, such
as a change of a service's endpoint mode, networks, published ports or aliases. An
effect on the requesting node that depends on state from other nodes is in this
class too, timed from when the request responds. An example is what the node reports
of the other nodes' endpoints after the request gives the node its first local
attachment to a Swarm-scoped network. What a node reports from the state that other
nodes send it is in this class. A node's loss of its local attachment to a
Swarm-scoped network, after its last container on that network stops or disconnects,
is a removal, timed from when the request responds. A standalone container that
stops without a request, because its process exits, is a removal too, timed from the
container's `die` event. A task's own state inside its container, and the
state that the daemon sets up on the task's node for the task, are not in this class
([What holds without a ceiling](#swarm-network-readme-what-holds-without-a-ceiling)). The effect on the other
nodes of a task's change to unhealthy, the exit of its container, or a change of its
desired state away from `running` is in this class too. It is timed from when the
task's node emits the container's `health_status` or `die`
event, or from when `GET /tasks` first reports the new
`DesiredState`. What holds once no container of a service is running is
in this class on a node that did not run every container of the service, timed from
the last `die` event of those containers.

Its dominant term is gossip propagation and FDB reprogramming.

*End of convergence ceiling SWARM-CEIL-REASSIGNMENT*

<a id="SWARM-CEIL-REJOIN"></a>

**Convergence ceiling SWARM-CEIL-REJOIN**: Node leave and rejoin

*Seconds:* 120

*Bounds:* [SWARM-CLUSTER-INFO-WORKER](swarm-networking.md#SWARM-CLUSTER-INFO-WORKER), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED)

The effects of `POST /swarm/init`, `POST /swarm/join` and
`POST /swarm/leave`, on the node that sent the request and on the other
nodes, are in this class, timed from when the request responds. So are the effects
of a restart of a node's daemon, timed from when the node's daemon is back after the
restart.

Its dominant term is full cluster re-formation and network re-programming.

*End of convergence ceiling SWARM-CEIL-REJOIN*

<a id="SWARM-CEIL-ALLOCATION"></a>

**Convergence ceiling SWARM-CEIL-ALLOCATION**: Allocation

*Seconds:* 30

*Bounds:* [SWARM-INGRESS-LABEL-SECOND](swarm-networking.md#SWARM-INGRESS-LABEL-SECOND), [SWARM-OVL-IPRANGE](swarm-networking.md#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](swarm-networking.md#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-SCALE-UNALLOCATABLE-INSPECT](swarm-networking.md#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-CREATE-ALLOCATED](swarm-networking.md#SWARM-SCOPED-CREATE-ALLOCATED)

A Swarm-scoped network that can be allocated, or the endpoint (VIPs and published
ports) of a service whose networks are allocated. Also the leader's failed attempt
to allocate a network or a service's endpoint, and what follows from it. The values
that the allocator computes and the API reports are in this class: the subnets and
addresses of a Swarm-scoped network, and the addresses, VIPs, published ports and
address counts of a service. So is the effect on the task's own node of a task's
change to unhealthy, the exit of its container, or a change of its desired state
away from `running`. The ceiling starts when the task's node emits the container's
`health_status` or `die` event, or when `GET /tasks`
first reports the new `DesiredState`. What holds once no container of a
service is running is in this class on a node that ran every container of the
service, from the last of those `die` events. The effect of a change of
leader is in this class, timed from when `GET /nodes` on any manager first
reports `ManagerStatus.Leader` as true for the new leader
([Moments](../README.md#swarm-readme-moments) in [Swarm behavior specifications](../README.md)).

Its dominant term is the allocator of the leader manager.

For allocation, the ceiling starts when `POST /networks/create`,
`POST /services/create` or `POST /services/{id}/update` responds.
For a network that cannot be allocated at a time after its create request responds,
the ceiling of its allocation starts instead when the last request responds after
which the network can be allocated ([Allocation](#swarm-network-readme-allocation)).

*End of convergence ceiling SWARM-CEIL-ALLOCATION*

<a id="swarm-network-readme-what-a-swarm-request-stores"></a>

### What a Swarm request stores

An expectation about a Swarm-scoped network that can be allocated holds once the network
is allocated ([Allocation](#swarm-network-readme-allocation)), except for what the request that
creates the network stores ([What a Swarm request stores](../README.md#swarm-readme-what-a-swarm-request-stores) in
[Swarm behavior specifications](../README.md)), and except for an expectation that states whether or when the network
is allocated, or what a response reports before the network is allocated.

`POST /swarm/init` stores no network
([What a Swarm request stores](../README.md#swarm-readme-what-a-swarm-request-stores) in [Swarm behavior specifications](../README.md)).

<a id="swarm-network-readme-what-holds-without-a-ceiling"></a>

### What holds without a ceiling

Examples of a task's own state inside its container
([What holds without a ceiling](../README.md#swarm-readme-what-holds-without-a-ceiling) in [Swarm behavior specifications](../README.md)) are its
interfaces, the addresses on them, its routes, its `/etc/hosts` and its
`/etc/resolv.conf`. Examples of the state that the daemon sets up on the task's
node for the task are the node's gateway network, the masquerading of the container's
egress through it, the task's port bindings in `host` mode, and the network that
`GET /networks` on the node lists for the task's local attachment.

An expectation about a task whose verdict is read from traffic, and that links no
ceiling, holds from the moment from which the two kinds of state of
[What holds without a ceiling](../README.md#swarm-readme-what-holds-without-a-ceiling) in [Swarm behavior specifications](../README.md) hold.

<a id="swarm-network-readme-attachment-tasks"></a>

### Attachment tasks

An expectation can say that the attachment task of a request is in a state until the
task is deleted, or from an event until the task is deleted. Where the request waits 20
seconds for the attachment before it responds, that expectation says that the task
enters that state within 20 seconds of when the request is sent. It also says that
`GET /tasks` with the filter `runtime=attachment` lists the task in
that state from when the task enters that state, or from that event, until 20 seconds
after the request is sent.

<a id="swarm-network-readme-local-attachments-to-an-ingress-network"></a>

### Local attachments to an ingress network

A node's local attachment to an ingress network created with `Ingress` set
starts no later than when a ceiling has passed. For a network that `POST /networks/create` creates, that ceiling is the [*allocation ceiling
(30 s)*](#SWARM-CEIL-ALLOCATION). For the ingress network that `POST /swarm/init` creates, and for a node that joins a Swarm that has an ingress network,
that ceiling is the [*node leave and rejoin ceiling (120 s)*](#SWARM-CEIL-REJOIN).
Until that ceiling has passed, an expectation states nothing about the node and that
ingress network when the expectation's *Applies to* paragraph or statement, or a defect
that narrows the expectation, names a node's local attachment to a network.

<a id="swarm-network-readme-host-requirements"></a>

## Host requirements

The requirements of [Swarm networking surface area](swarm-networking.md) also cover every document of the networking specs. [*SWARM-HOST-FIREWALL-MANAGER-PORTS*](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS) covers every document of the Swarm specs.

The tags of the host requirements of the Swarm networking specs
([Host requirements](../../README.md#readme-host-requirements) in [Behavior specifications](../../README.md)), besides those of
[Networking behavior specifications](../../network/README.md) and [Swarm behavior specifications](../README.md), are these:

| Tag         | Feature                    |
|-------------|----------------------------|
| `encrypted` | Encrypted overlay networks |

<a id="swarm-network-readme-ids"></a>

## IDs

The Swarm networking specs have this code, the SPEC part of an ID
([IDs, titles and labels](../../authoring.md#authoring-ids-titles-and-labels) in [Authoring the specs](../../authoring.md)):

| Code    | Documents                                                                                          |
|---------|----------------------------------------------------------------------------------------------------|
| `SWARM` | swarm-networking, swarm-traffic, swarm-lifecycle, network-common, bridge-networking, container-dns |

The Swarm networking specs have these codes, the AREA part of an ID
([IDs, titles and labels](../../authoring.md#authoring-ids-titles-and-labels) in [Authoring the specs](../../authoring.md)):

| Document          | Section                             | Area        |
|-------------------|-------------------------------------|-------------|
| swarm-networking  | Cluster & node configuration        | `CLUSTER`   |
| swarm-networking  | Overlay driver options              | `OVLOPT`    |
| swarm-networking  | Swarm-scoped networks               | `SCOPED`    |
| swarm-networking  | Overlay networks                    | `OVL`       |
| swarm-networking  | The ingress network                 | `INGRESS`   |
| swarm-traffic     | Observable state inside a container | `CTR`       |
| swarm-traffic     | East-west reachability              | `EW`        |
| swarm-traffic     | Service discovery                   | `SD`        |
| swarm-traffic     | Load balancing (east-west VIP)      | `LB`        |
| swarm-traffic     | Distribution                        | `LBDIST`    |
| swarm-traffic     | Health and drain                    | `LBHEALTH`  |
| swarm-traffic     | Published ports                     | `PUB`       |
| swarm-traffic     | Hairpin                             | `HAIRPIN`   |
| swarm-traffic     | `mode=ingress`                      | `INGPUB`    |
| swarm-traffic     | Port allocation                     | `PORTALLOC` |
| swarm-traffic     | `mode=host`                         | `HOSTPUB`   |
| swarm-traffic     | Egress & the gateway network        | `EGRESS`    |
| swarm-traffic     | Gateway network                     | `GWNET`     |
| swarm-lifecycle   | Encryption                          | `ENC`       |
| swarm-lifecycle   | All overlay networks                | `WIRE`      |
| swarm-lifecycle   | Cleartext overlay networks          | `WIRECLEAR` |
| swarm-lifecycle   | Encrypted overlay networks          | `WIREENC`   |
| swarm-lifecycle   | Restart and reclamation             | `RESTART`   |
| swarm-lifecycle   | Convergence                         | `CONVERGE`  |
| swarm-lifecycle   | Churn                               | `CHURN`     |
| swarm-lifecycle   | Scale and exhaustion                | `SCALE`     |
| swarm-lifecycle   | Firewall-backend transition         | `BACKEND`   |
| swarm-lifecycle   | Failure reporting                   | `FAILREP`   |
| swarm-lifecycle   | nftables                            | `NFT`       |
| swarm-lifecycle   | iptables                            | `IPT`       |
| swarm-lifecycle   | Cross-generation cleanup            | `CLEAN`     |
| network-common    | Network API                         | `NETAPI`    |
| network-common    | Default gateway                     | `NETGW`     |
| network-common    | `/etc/hosts`                        | `HOSTS`     |
| network-common    | Driver properties                   | `DRVPROP`   |
| bridge-networking | Rule content                        | `BRRULES`   |
| bridge-networking | Isolation                           | `BRISO`     |
| container-dns     | Names and answers                   | `DNSNAMES`  |
| container-dns     | Forwarding                          | `DNSFWD`    |

Besides the abbreviations of [Authoring the specs](../../authoring.md) and [Writing the networking specs](../../network/authoring.md),
a slug of the Swarm networking specs can use these: GW (gateway) and LB (load balancer).

* [Swarm networking surface area](swarm-networking.md)
  * [Requirements](swarm-networking.md#swarm-networking-requirements)
  * [Rationales](swarm-networking.md#swarm-networking-rationales)
  * [Host requirements](swarm-networking.md#swarm-networking-host-requirements)
  * [Cluster & node configuration](swarm-networking.md#swarm-networking-cluster-node-configuration)
  * [Network lifecycle & API surface](swarm-networking.md#swarm-networking-network-lifecycle-api-surface)
  * [Deliberately not asserted](swarm-networking.md#swarm-networking-deliberately-not-asserted)
* [Swarm networking: traffic](swarm-traffic.md)
  * [Requirements](swarm-traffic.md#swarm-traffic-requirements)
  * [Rationales](swarm-traffic.md#swarm-traffic-rationales)
  * [Observable state inside a container](swarm-traffic.md#swarm-traffic-observable-state-inside-a-container)
  * [East-west reachability](swarm-traffic.md#swarm-traffic-east-west-reachability)
  * [Service discovery](swarm-traffic.md#swarm-traffic-service-discovery)
  * [Load balancing (east-west VIP)](swarm-traffic.md#swarm-traffic-load-balancing-east-west-vip)
  * [Published ports](swarm-traffic.md#swarm-traffic-published-ports)
  * [Egress & the gateway network](swarm-traffic.md#swarm-traffic-egress-the-gateway-network)
* [Swarm networking: lifecycle](swarm-lifecycle.md)
  * [Requirements](swarm-lifecycle.md#swarm-lifecycle-requirements)
  * [Rationales](swarm-lifecycle.md#swarm-lifecycle-rationales)
  * [Encryption](swarm-lifecycle.md#swarm-lifecycle-encryption)
  * [Wire format & interop](swarm-lifecycle.md#swarm-lifecycle-wire-format-interop)
  * [Failure & lifecycle](swarm-lifecycle.md#swarm-lifecycle-failure-lifecycle)
  * [Firewall anchors & host integration](swarm-lifecycle.md#swarm-lifecycle-firewall-anchors-host-integration)
* [Common networking surface area in a Swarm](network-common.md)
  * [Network API](network-common.md#swarm-network-network-common-network-api)
  * [Endpoint interfaces](network-common.md#swarm-network-network-common-endpoint-interfaces)
  * [Default gateway](network-common.md#swarm-network-network-common-default-gateway)
  * [`/etc/hosts`](network-common.md#swarm-network-network-common-file-etc-hosts)
  * [Driver properties](network-common.md#swarm-network-network-common-driver-properties)
* [Bridge networking surface area in a Swarm](bridge-networking.md)
  * [Firewall anchors & host integration](bridge-networking.md#swarm-network-bridge-networking-firewall-anchors-host-integration)
  * [Data path](bridge-networking.md#swarm-network-bridge-networking-data-path)
* [Container DNS surface area in a Swarm](container-dns.md)
  * [Names and answers](container-dns.md#swarm-network-container-dns-names-and-answers)
  * [Forwarding](container-dns.md#swarm-network-container-dns-forwarding)
