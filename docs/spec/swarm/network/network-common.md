<!-- Code generated from src/swarm/network/network-common.rst by "make md". DO NOT EDIT. -->

# Common networking surface area in a Swarm

Scope: the cases of [Common networking surface area](../../network/network-common.md) that need a Swarm.

This document is not yet complete.

<a id="swarm-network-network-common-network-api"></a>

## Network API

<a id="swarm-network-network-common-endpoint-interfaces"></a>

## Endpoint interfaces

On a Linux node in a Swarm, the expectations of
[Endpoint interfaces](../../network/network-common.md#network-common-endpoint-interfaces) in [Common networking surface area](../../network/network-common.md) about
an endpoint also hold for an endpoint on an overlay network
([*SWARM-DRVPROP-OVERLAY-INTERFACE*](#SWARM-DRVPROP-OVERLAY-INTERFACE)).

<a id="swarm-network-network-common-default-gateway"></a>

## Default gateway

This section also covers a container's endpoint on the node's gateway network, and the
starts of a container that give the container that endpoint.

<a id="SWARM-NETGW-GWBRIDGE-ENDPOINT"></a>

**Expectation (contract) SWARM-NETGW-GWBRIDGE-ENDPOINT**: A container on only overlays has an endpoint on the gateway network

*Observed from:* api:mgr, api:wkr (on the container's node) · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-SWARM-OVERLAY-EGRESS](swarm-traffic.md#REQ-SWARM-OVERLAY-EGRESS) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A Linux node in a Swarm, with a running container whose networks are
each a network of the `overlay` driver, where at least one of those networks
is not `internal`

On that node, `GET /networks/{id}` for the node's gateway network reports
the container's ID as a key of `Containers`. `GET /containers/{id}/json` for the container does not report the gateway network in
`NetworkSettings.Networks`.

*End of expectation SWARM-NETGW-GWBRIDGE-ENDPOINT*

<a id="SWARM-NETGW-NO-BR-NETFILTER-START"></a>

**Expectation (contract) SWARM-NETGW-NO-BR-NETFILTER-START**: Without br_netfilter, each start of a container on an overlay has the same outcome

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux

*Refines:* [PRIN-REPEATABLE](../../principles.md#PRIN-REPEATABLE) · *Pins:* [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN) · *Does not cover:* Without br_netfilter, a container on an overlay and a bridge network sometimes starts ([SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START)) · *Concerned by:* [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](swarm-networking.md#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)

*Applies to:* A Linux node in a Swarm that lacks the netfilter hooks for bridged
traffic ([*SWARM-HOST-BR-NETFILTER*](swarm-networking.md#SWARM-HOST-BR-NETFILTER)), whose daemon has `iptables`
true and whose `net.ipv4.ip_forward` is 1, with a created or stopped
standalone container whose networks are `attachable` overlay networks or bridge
networks, and include an `attachable` overlay network that is not `internal`,
where no `POST /containers/{id}/start` for the container, since the node's
daemon last started, responds with a message that contains `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`

All `POST /containers/{id}/start` requests for the container, each sent
while the container is created or stopped, respond with one status.

*End of expectation SWARM-NETGW-NO-BR-NETFILTER-START*

<a id="SWARM-NETGW-NO-BR-NETFILTER-MIXED-START"></a>

**Expectation (defect) SWARM-NETGW-NO-BR-NETFILTER-MIXED-START**: Without br_netfilter, a container on an overlay and a bridge network sometimes starts

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux

*Pins:* [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN) · *Narrows:* [SWARM-NETGW-NO-BR-NETFILTER-START](#SWARM-NETGW-NO-BR-NETFILTER-START) · *Violates:* [PRIN-REPEATABLE](../../principles.md#PRIN-REPEATABLE)

*Applies to:* A Linux node in a Swarm that lacks the netfilter hooks for bridged
traffic ([*SWARM-HOST-BR-NETFILTER*](swarm-networking.md#SWARM-HOST-BR-NETFILTER)), whose daemon has `iptables`
true and whose `net.ipv4.ip_forward` is 1, with a created or stopped
standalone container whose networks are `attachable` overlay networks or bridge
networks, and include an `attachable` overlay network that is not `internal` and
a bridge network that is not `internal`

Repeated `POST /containers/{id}/start` requests for the container, each sent
while the container is created or stopped, give both outcomes: some respond 204, and
others respond with a 4xx or 5xx status.

*End of expectation SWARM-NETGW-NO-BR-NETFILTER-MIXED-START*

<a id="swarm-network-network-common-file-etc-hosts"></a>

## `/etc/hosts`

<a id="swarm-network-network-common-driver-properties"></a>

## Driver properties

<a id="SWARM-DRVPROP-OVERLAY-INTERFACE"></a>

**Expectation (detector) SWARM-DRVPROP-OVERLAY-INTERFACE**: The overlay driver adds an interface

*Observed from:* ctr, task · *Depends on:* os-linux, os-windows · *Platforms:* linux, windows

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-ESP](swarm-networking.md#SWARM-HOST-FIREWALL-ESP), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IP6TABLES-COMMAND](swarm-networking.md#SWARM-HOST-IP6TABLES-COMMAND), [SWARM-HOST-IP6TABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IP6TABLES-LEGACY-KERNEL), [SWARM-HOST-IP6TABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IP6TABLES-NFT-KERNEL), [SWARM-HOST-IPTABLES-COMMAND](swarm-networking.md#SWARM-HOST-IPTABLES-COMMAND), [SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN), [SWARM-HOST-XFRM](swarm-networking.md#SWARM-HOST-XFRM) · *Rationale:* Driver properties decide a container's interfaces and its MAC requests ([RAT-NET-DRIVER-PROPERTY-SETS](../../network/network-common.md#RAT-NET-DRIVER-PROPERTY-SETS))

A container on an `overlay` network has an interface on the network. That
holds for a standalone container and for the container of a task.

*End of expectation SWARM-DRVPROP-OVERLAY-INTERFACE*

<a id="SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC"></a>

**Expectation (detector) SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC**: The overlay driver accepts an endpoint MAC address

*Observed from:* api:active, ctr · *Depends on:* os-linux, os-windows · *Platforms:* linux, windows

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-ESP](swarm-networking.md#SWARM-HOST-FIREWALL-ESP), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IP6TABLES-COMMAND](swarm-networking.md#SWARM-HOST-IP6TABLES-COMMAND), [SWARM-HOST-IP6TABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IP6TABLES-LEGACY-KERNEL), [SWARM-HOST-IP6TABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IP6TABLES-NFT-KERNEL), [SWARM-HOST-IPTABLES-COMMAND](swarm-networking.md#SWARM-HOST-IPTABLES-COMMAND), [SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN), [SWARM-HOST-XFRM](swarm-networking.md#SWARM-HOST-XFRM) · *Assumes:* [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC) · *Does not cover:* Attachment failures that the network decides time out ([SWARM-OVL-ATTACH-FAILURE-TIMEOUT](swarm-networking.md#SWARM-OVL-ATTACH-FAILURE-TIMEOUT)) · *Rationale:* Driver properties decide a container's interfaces and its MAC requests ([RAT-NET-DRIVER-PROPERTY-SETS](../../network/network-common.md#RAT-NET-DRIVER-PROPERTY-SETS))

*Applies to:* A node whose availability is `active`, and an `attachable`
`overlay` network whose name no other network of the node has

For a standalone container on that node, each request of each MAC attempt on that
network, as [*NET-DRVPROP-ENDPOINT-MAC*](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC) defines a MAC attempt, succeeds, and
the container's interface on the network then has that MAC address.

*End of expectation SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC*
