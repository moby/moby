<!-- Code generated from src/network/ipvlan-networking.rst by "make md". DO NOT EDIT. -->

# ipvlan networking surface area

Scope: the ipvlan network driver.

This document is not yet complete.

<a id="ipvlan-networking-requirements"></a>

## Requirements

<a id="ipvlan-networking-host-requirements"></a>

## Host requirements

<a id="ipvlan-networking-kernel-facilities"></a>

### Kernel facilities

<a id="IPVL-HOST-IPVLAN"></a>

**Host requirement IPVL-HOST-IPVLAN**: ipvlan links in Linux 4.2 or later

*Platforms:* linux · *Kind:* os · *Kernel options:* `IPVLAN`

*Required by:* [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-DRVPROP-ADDS-INTERFACE](network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](network-common.md#NET-IFACE-NAME-REQUESTED), [SWARM-SCOPED-ATTACHABLE-STANDALONE](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI)

*Facility:* ipvlan links, in Linux 4.2 or later

*Needed when:* Always. An expectation links it when a case of the expectation has an ipvlan
network. The daemon checks the kernel version. On a kernel older than Linux 4.2, a
request that creates such a network is refused, whether or not the kernel has ipvlan
links. On a later kernel without the facility, a request that starts a container on
such a network is refused.

*End of host requirement IPVL-HOST-IPVLAN*

<a id="needextend-network-ipvlan-networking-0"></a>

<a id="ipvlan-networking-endpoint-options"></a>

## Endpoint options

[Endpoint interfaces](network-common.md#network-common-endpoint-interfaces) in [Common networking surface area](network-common.md) covers the endpoints
of every driver that adds an interface to the container, ipvlan among them. This section
covers what is specific to the endpoints of an ipvlan network.

<a id="IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500"></a>

**Expectation (defect) IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500**: An ipvlan connect with a MacAddress responds 500

*Observed from:* api · *Depends on:* none · *Platforms:* linux

*Exact form of:* [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Concerns:* [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT) · *Violates:* [REQ-API-ERROR-STATUS](../api/api-common.md#REQ-API-ERROR-STATUS)

*Applies to:* An ipvlan network, and a running container that is not attached to it

`POST /networks/{id}/connect` to that network, for the container, with
`MacAddress` set to a unicast MAC address, `00:00:00:00:00:00`
included, at API version 1.54 or later, responds 500. The message of that response
contains `ipvlan interfaces do not support custom mac address assignment`.

*End of expectation IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500*

<a id="ipvlan-networking-networks-and-interfaces"></a>

## Networks and interfaces
