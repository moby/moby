<!-- Code generated from src/swarm/network/swarm-traffic.rst by "make md". DO NOT EDIT. -->

# Swarm networking: traffic

Scope: traffic in a Swarm: what a container observes, reachability between containers,
service discovery, load balancing, published ports and egress.

This document is not yet complete.

A service's published port ([Published ports](README.md#swarm-network-readme-published-ports) in
[Swarm networking behavior specifications](README.md)) is *chosen* when the request that creates or updates the service
sets its `PublishedPort`. A published port in ingress mode is
*auto-assigned* when that request does not set its `PublishedPort`.

<a id="swarm-traffic-requirements"></a>

## Requirements

<a id="REQ-SWARM-NO-NETWORK-DEFAULT-BRIDGE"></a>

**Requirement REQ-SWARM-NO-NETWORK-DEFAULT-BRIDGE**: A task of a service without a network is on the node's default network

*Source kind:* issue · *Source:* https://github.com/moby/moby/issues/27082: a maintainer's description of the behavior in a feature design

*Refined by:* [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE) · *Violates:* [PRIN-LEAST-ACCESS](../../principles.md#PRIN-LEAST-ACCESS)

When a service names no network and publishes no port in ingress mode, its tasks are
attached to the node's default network. On Linux, that network is the default
bridge.

*End of requirement REQ-SWARM-NO-NETWORK-DEFAULT-BRIDGE*

<a id="REQ-SWARM-OVERLAY-EGRESS"></a>

**Requirement REQ-SWARM-OVERLAY-EGRESS**: Non-internal overlays give egress via the node, and internal ones do not

*Source kind:* docs · *Source:* https://docs.docker.com/reference/cli/docker/network/create/#internal; https://docs.docker.com/engine/swarm/networking/#key-network-concepts; https://docs.docker.com/engine/swarm/networking/#customize-the-docker_gwbridge

*Refines:* [PRIN-LEAST-ACCESS](../../principles.md#PRIN-LEAST-ACCESS) · *Refined by:* [SWARM-EGRESS-INTERNAL-ONLY](#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NON-INTERNAL](#SWARM-EGRESS-NON-INTERNAL), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT)

When a container connects to an overlay, Docker also connects the container to a
bridge network (docker_gwbridge). That bridge network gives the container external
connectivity through the node, with masquerading. An overlay created as internal
gives its containers no access to other networks.

*End of requirement REQ-SWARM-OVERLAY-EGRESS*

<a id="swarm-traffic-rationales"></a>

## Rationales

<a id="swarm-traffic-observable-state-inside-a-container"></a>

## Observable state inside a container

<a id="swarm-traffic-east-west-reachability"></a>

## East-west reachability

<a id="swarm-traffic-service-discovery"></a>

## Service discovery

This section covers how a container in a Swarm finds services, their tasks and other
containers by name: the names that resolve to a service's VIP or to its tasks, service
aliases, how a task's health and a change to a service change the answers, and the names
that the embedded resolver forwards upstream. [Names](../../network/README.md#network-readme-names) in
[Networking behavior specifications](../../network/README.md) and [Names](README.md#swarm-network-readme-names) in [Swarm networking behavior specifications](README.md) say
when a name resolves, when the embedded resolver has records for a name, and for which
addresses an expectation about a reverse lookup holds.

<a id="swarm-traffic-load-balancing-east-west-vip"></a>

## Load balancing (east-west VIP)

<a id="swarm-traffic-distribution"></a>

### Distribution

This subsection covers how evenly a service's VIP spreads flows over the service's
running tasks.

<a id="swarm-traffic-health-and-drain"></a>

### Health and drain

Every expectation in this subsection holds for flows through the service's VIP and for
flows that enter through an ingress-mode published port. In these expectations, a task's
process ignores its stop signal and keeps accepting connections until the process is
killed at the end of the stop grace period.

<a id="swarm-traffic-published-ports"></a>

## Published ports

This section covers a service's published ports in either mode: which ports a service
can publish, the defaults of their protocol and publish mode, what a client reaches
through them, how an update or a removal changes them, and their reach over IPv6 and
from the node and its containers. The [mode=ingress](#swarm-traffic-api-value-mode-ingress)
subsection covers what is specific to the routing mesh. The
[mode=host](#swarm-traffic-api-value-mode-host) subsection covers what is specific to
`mode=host`.

For a port that a service publishes in `mode=host`, an expectation in this
section that refers to a node's address, or to the node's addresses, without saying
which node, holds at each address of each node that runs a task of the service.

<a id="swarm-traffic-hairpin"></a>

### Hairpin

In this subsection, the node's addresses are its non-loopback IPv4 addresses.

<a id="swarm-traffic-api-value-mode-ingress"></a>

### `mode=ingress`

<a id="swarm-traffic-port-allocation"></a>

#### Port allocation

The *auto-assignment range* is the set of published ports that an auto-assigned
port can get.

<a id="swarm-traffic-api-value-mode-host"></a>

### `mode=host`

<a id="swarm-traffic-egress-the-gateway-network"></a>

## Egress & the gateway network

This section covers a container's egress ([Networks and interfaces](../../network/README.md#network-readme-networks-and-interfaces)
in [Networking behavior specifications](../../network/README.md)) on a node in a Swarm, and the node's gateway network.

In this section, a container has *egress to an address* when the packets of the TCP
and UDP traffic that the container sends to that address, to every port, arrive within 5
seconds at the network interface that has that address, as observed on the physical
network. The firewall of the host that has that address, and whether that host answers
the traffic, do not change that verdict. A container *has egress* when, wherever an
address is the data-path address of another node of the Swarm whose daemon runs and only
a default route of the container covers the address, the container has egress to the
address.

<a id="SWARM-EGRESS-NON-INTERNAL"></a>

**Expectation (contract) SWARM-EGRESS-NON-INTERNAL**: A container on a non-internal overlay reaches the physical network

*Observed from:* task or ctr → underlay · *Depends on:* os-linux, os-windows · *Platforms:* linux, windows

*Refines:* [REQ-SWARM-OVERLAY-EGRESS](#REQ-SWARM-OVERLAY-EGRESS) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A container whose networks, other than its node's gateway network and
the ingress network, are all overlay networks, at least one of which is not
`internal`, on a node of a Swarm with another node whose data-path address only a
default route of the container covers

The container has egress.

*End of expectation SWARM-EGRESS-NON-INTERNAL*

<a id="SWARM-EGRESS-INTERNAL-ONLY"></a>

**Expectation (contract) SWARM-EGRESS-INTERNAL-ONLY**: No traffic of a container on only internal overlays arrives at another node

*Observed from:* task or ctr → underlay · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [REQ-SWARM-OVERLAY-EGRESS](#REQ-SWARM-OVERLAY-EGRESS) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A container whose networks are all `internal` overlay networks, on a
node of a Swarm with another node

No packet of the TCP and UDP traffic that the container sends to an address of the
other node on the physical network arrives at the network interface that has that
address, as observed on the physical network. The firewall of the other node does
not change that verdict.

*End of expectation SWARM-EGRESS-INTERNAL-ONLY*

<a id="SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE"></a>

**Expectation (contract) SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE**: A task of a service with no network is on the default bridge only

*Observed from:* api:mgr, api:wkr (on the task's node) · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-SWARM-NO-NETWORK-DEFAULT-BRIDGE](#REQ-SWARM-NO-NETWORK-DEFAULT-BRIDGE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A Linux node that runs a task whose `Spec` names no
network, of a service that had no port in ingress mode at any moment since the task
was created, whether or not the service publishes a port in host mode

On that node, `GET /containers/{id}/json` for the task's container reports
the default bridge network, `bridge`, and no other network in
`NetworkSettings.Networks`.

*End of expectation SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE*

<a id="swarm-traffic-gateway-network"></a>

### Gateway network
