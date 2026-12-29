<!-- Code generated from src/network/bridge-networking.rst by "make md". DO NOT EDIT. -->

# Bridge networking surface area

Scope: the bridge network driver and the daemon's firewall integration.

This document is not yet complete.

The mirror of this document, [Bridge networking surface area in a Swarm](../swarm/network/bridge-networking.md)
([Mirrors](../README.md#readme-mirrors) in [Behavior specifications](../README.md)), covers the cases of the sections of this
document that need a Swarm. [Swarm-scoped networks](../swarm/network/swarm-networking.md#swarm-networking-swarm-scoped-networks) in
[Swarm networking surface area](../swarm/network/swarm-networking.md) covers what is specific to Swarm-scoped bridge
networks. [Default gateway](../swarm/network/network-common.md#swarm-network-network-common-default-gateway) in
[Common networking surface area in a Swarm](../swarm/network/network-common.md) and
[Egress & the gateway network](../swarm/network/swarm-traffic.md#swarm-traffic-egress-the-gateway-network) in [Swarm networking: traffic](../swarm/network/swarm-traffic.md)
cover what is specific to `docker_gwbridge`.

<a id="bridge-networking-requirements"></a>

## Requirements

<a id="REQ-BR-PUBLISH-DEFAULTS"></a>

**Requirement REQ-BR-PUBLISH-DEFAULTS**: Without a host address or port, a port is published on all addresses

*Source kind:* docs · *Source:* https://docs.docker.com/engine/network/drivers/bridge/#default-host-binding-address; https://docs.docker.com/engine/daemon/ipv6/#create-an-ipv6-network; https://docs.docker.com/reference/cli/docker/container/run/#publish-all

*Refined by:* [BR-PUB-INTERNAL-ONLY-CONNECT](#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-PROXY-V6-TO-IPV4-CTR](#BR-PUB-PROXY-V6-TO-IPV4-CTR)

A mapping without a host address publishes the port on all host addresses, IPv4 and
IPv6. A mapping without a host port gets a host port that the daemon picks at random
from the ephemeral range. **docker port** and **docker inspect**
report that host port.

*End of requirement REQ-BR-PUBLISH-DEFAULTS*

<a id="bridge-networking-rationales"></a>

## Rationales

<a id="bridge-networking-host-requirements"></a>

## Host requirements

IPv6 is not a requirement: [Hosts without IPv6](#bridge-networking-hosts-without-ipv6) states what holds
on a host without it.

<a id="bridge-networking-kernel-facilities"></a>

### Kernel facilities

<a id="BR-HOST-NETNS-VETH-BRIDGE"></a>

**Host requirement BR-HOST-NETNS-VETH-BRIDGE**: Network namespaces, veth pairs and Linux bridges

*Platforms:* linux · *Kind:* os · *Kernel options:* `NET_NS`, `VETH`, `BRIDGE`

*Required by:* [BR-CLEAN-STATE-LOST](#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [NET-DRVPROP-ADDS-INTERFACE](network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT)

*Needed when:* Always.

*End of host requirement BR-HOST-NETNS-VETH-BRIDGE*

<a id="needextend-network-bridge-networking-0"></a>

<a id="bridge-networking-programs"></a>

### Programs

<a id="bridge-networking-host-configuration"></a>

### Host configuration

<a id="BR-HOST-NO-FORWARD-DROP"></a>

**Host requirement BR-HOST-NO-FORWARD-DROP**: No other firewall table drops forwarded traffic

*Platforms:* linux · *When:* nftables-backend · *Kind:* config

*Required by:* [BR-CLEAN-STATE-LOST](#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-RESTART-BRIDGE-NETWORK-KEPT](network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](../swarm/network/swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](../swarm/network/swarm-networking.md#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](../swarm/network/network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](../swarm/network/network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](../swarm/network/swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](../swarm/network/swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](../swarm/network/swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](../swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](../swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](../swarm/network/swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](../swarm/network/swarm-networking.md#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](../swarm/network/swarm-networking.md#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](../swarm/network/swarm-networking.md#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](../swarm/network/swarm-networking.md#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](../swarm/network/network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](../swarm/network/network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](../swarm/network/network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](../swarm/network/swarm-networking.md#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](../swarm/network/swarm-networking.md#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](../swarm/network/swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](../swarm/network/swarm-networking.md#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](../swarm/network/swarm-networking.md#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](../swarm/network/swarm-networking.md#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](../swarm/network/swarm-networking.md#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](../swarm/network/swarm-networking.md#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](../swarm/network/swarm-networking.md#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Facility:* Outside the daemon's own nftables tables, no table of the host's
firewall drops forwarded traffic of a bridge network, whatever the network's subnets
and the addresses of its endpoints. The forwarded traffic of a bridge network is
traffic to or from an endpoint on the network that passes the node's forward path.
Such traffic includes egress, traffic to a published port, traffic between networks,
and traffic within a network where the netfilter hooks for bridged traffic are
loaded. The endpoints on `docker_gwbridge` that carry the egress and the
routing mesh of Swarm tasks are such endpoints. For example, the iptables filter
table's `FORWARD` chain has policy ACCEPT. Policy DROP in that chain does
not meet the requirement, also where an earlier run of the daemon with the iptables
backend set it. firewalld's tables are not part of this requirement:
[firewalld](README.md#network-readme-firewalld) in [Networking behavior specifications](README.md) says with which firewalld
configuration an expectation holds.

*Needed when:* The daemon option `firewall-backend` is `nftables`.

Without the facility, forwarded traffic that such a table drops does not reach its
destination.

*End of host requirement BR-HOST-NO-FORWARD-DROP*

<a id="needextend-network-bridge-networking-1"></a>

<a id="bridge-networking-firewall-anchors-host-integration"></a>

## Firewall anchors & host integration

This section covers the firewall anchors and the cleanup of the firewall state of
previous generations. This section also covers the firewall backends and firewalld, and
the content of the daemon's firewall rules.

In this section, IPv4 is an *enabled IP version* while the daemon option
`iptables` is true. IPv6 is an enabled IP version while the daemon option
`ip6tables` is true. Both definitions apply under either firewall backend,
and whether or not `ipv6` is set.

The anchors of this spec are the `DOCKER-USER` iptables chain, and the hooks
and priorities of the bridge driver's nftables base chains. In `DOCKER-USER`,
an operator filters forwarded container traffic before the daemon's own rules. By the
hooks and priorities, an operator orders a base chain of its own before or after the
daemon's base chain on the same hook.

<a id="bridge-networking-base-chain-priorities"></a>

### Base-chain priorities

<a id="bridge-networking-ipt-chain-docker-user"></a>

### `DOCKER-USER`

The expectations in this section hold under the iptables backend.

<a id="bridge-networking-cross-generation-cleanup"></a>

### Cross-generation cleanup

The expectations in this section hold for each enabled IP version.

In this section, the *built-in chains* are the chains that iptables itself provides
in each table. Examples are the filter table's `FORWARD` chain and the nat
table's `PREROUTING` chain.

In this section, the *firewall rules for a port binding* of a daemon are all the
rules that the daemon adds to publish the port of that binding. They include the rules
that name the binding's host port, and the rules that name only the container's address
and port, such as a rule that accepts the forwarded traffic to the container's port.

<a id="BR-CLEAN-STOPPED-AT-START"></a>

**Expectation (contract) BR-CLEAN-STOPPED-AT-START**: A port binding of a container that the daemon stops at its start is removed

*Observed from:* node, client · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [PRIN-NO-LEAKS](../principles.md#PRIN-NO-LEAKS) · *Requires:* [BR-HOST-NETNS-VETH-BRIDGE](#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A daemon with the iptables backend, and a running container C on a
bridge network, whose restart policy is `no` and whose
`HostConfig.PortBindings` maps a port of C, on which a process of C
listens, to a host port P, where no other container uses P, and no process of the
node uses P other than the daemon and its userland proxy where they publish P for C

The daemon is killed with `SIGKILL`, or is stopped while its
`live-restore` is true. The daemon then starts again with
`live-restore` false and `userland-proxy` true. The
previous daemon has any `userland-proxy`, and, for a kill, any
`live-restore`. From when the daemon's API responds until a request
that starts a container, C included, or that connects a container to a network,
publishes P for that container with the protocol of C's port binding, all of these
hold:

- P does not answer, with the protocol of C's port binding, at any address of the
  node.
- No process of the userland proxy that the previous daemon started for C runs.
- No firewall rule for the port binding of C to P, of the previous daemon or of the
  daemon, exists on the node.

The three conditions of that list hold whatever
`com.docker.network.bridge.host_binding_ipv4` and gateway modes C's bridge
networks have.

*End of expectation BR-CLEAN-STOPPED-AT-START*

<a id="BR-CLEAN-STATE-LOST"></a>

**Expectation (contract) BR-CLEAN-STATE-LOST**: Without the network's state, no port binding of an earlier daemon is kept

*Observed from:* api, node · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [PRIN-NO-LEAKS](../principles.md#PRIN-NO-LEAKS) · *Requires:* [BR-HOST-NETNS-VETH-BRIDGE](#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A daemon with `live-restore` true,
`userland-proxy` true and the iptables backend, and a running container
on a user-defined bridge network, whose `HostConfig.PortBindings` maps a
port of the container to a host port P

The daemon is killed with `SIGKILL`, `network/files/local-kv.db` in
its data root is deleted, and the daemon starts again. No process of the userland
proxy that a daemon on the node started for the container before the kill then runs,
also while the container has no network that is not `internal`. While `GET /containers/{id}/json` reports no binding for the container in
`NetworkSettings.Ports`, no firewall rule for the port binding, of a
daemon on the node, exists, also while the container has no network that is not
`internal`.

*End of expectation BR-CLEAN-STATE-LOST*

<a id="bridge-networking-firewall-backend-and-firewalld"></a>

### Firewall backend and firewalld

<a id="bridge-networking-rule-content"></a>

### Rule content

<a id="bridge-networking-network-and-endpoint-options"></a>

## Network and endpoint options

<a id="bridge-networking-data-path"></a>

## Data path

<a id="bridge-networking-isolation"></a>

### Isolation

In this subsection, an expectation about reaching a container's published ports at the
container's own address on a network whose gateway mode for that address's family is
`nat` or not set holds for a container whose default route for that IP version is
through that network.

In this subsection, a container's addresses on a network
([Networks and interfaces](README.md#network-readme-networks-and-interfaces) in [Networking behavior specifications](README.md)) also include the IPv6
link-local addresses of the container's interface on the network, both the kernel's and
those in `IPAMConfig.LinkLocalIPs`, reached with that interface as the zone.

In this subsection, a *network without ICC* is a bridge network whose
`com.docker.network.bridge.enable_icc` is `false`. The default bridge network
of a daemon with `icc` false is a network without ICC. A *network with
ICC* is a bridge network that is not a network without ICC.

<a id="bridge-networking-port-publishing"></a>

### Port publishing

<a id="BR-PUB-PROXY-V6-TO-IPV4-CTR"></a>

**Expectation (contract) BR-PUB-PROXY-V6-TO-IPV4-CTR**: With the userland proxy, a port of an IPv4-only container answers at the node's IPv6 addresses

*Observed from:* api, client · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [REQ-BR-PUBLISH-DEFAULTS](#REQ-BR-PUBLISH-DEFAULTS) · *Requires:* [BR-HOST-NETNS-VETH-BRIDGE](#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A daemon with `userland-proxy` true on a node that has an
IPv6 address, and a running container on a bridge network whose gateway mode for
IPv4 is not `routed` and whose gateway mode for IPv6 is not `routed`. The
container's `HostConfig.PortBindings` maps a port of the container, on
which a process of the container listens, to a host port without a host address. The
container's endpoint on that network has no IPv6 address and is the container's
gateway endpoint for IPv4. The container has no gateway endpoint for IPv6.

`GET /containers/{id}/json` reports, for the port in
`NetworkSettings.Ports`, a binding whose `HostIp` is
`0.0.0.0` and a binding whose `HostIp` is `::`, with the same
`HostPort`. The port answers at that host port at each IPv6 address of
the node.

*End of expectation BR-PUB-PROXY-V6-TO-IPV4-CTR*

<a id="BR-PUB-INTERNAL-ONLY-START"></a>

**Expectation (contract) BR-PUB-INTERNAL-ONLY-START**: An internal-only container starts and its published ports do not answer

*Observed from:* api, client · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [PRIN-FAITHFUL](../principles.md#PRIN-FAITHFUL) · *Requires:* [BR-HOST-NETNS-VETH-BRIDGE](#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A created or stopped container for which `GET /containers/{id}/json` reports only `internal` bridge networks in
`NetworkSettings.Networks`, and whose
`HostConfig.PortBindings` maps a port of the container, on which the
container's command listens once the container runs, to a host port P that no other
container and no process of the node uses

`POST /containers/{id}/start` for the container responds 204. P then does
not answer at any address of the node.

*End of expectation BR-PUB-INTERNAL-ONLY-START*

<a id="BR-PUB-INTERNAL-ONLY-CONNECT"></a>

**Expectation (contract) BR-PUB-INTERNAL-ONLY-CONNECT**: A connect to a non-internal network makes the published ports answer

*Observed from:* api, client · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [PRIN-FAITHFUL](../principles.md#PRIN-FAITHFUL), [REQ-BR-PUBLISH-DEFAULTS](#REQ-BR-PUBLISH-DEFAULTS) · *Requires:* [BR-HOST-NETNS-VETH-BRIDGE](#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A bridge network N that is not `internal`, and a running container
whose networks are only `internal` bridge networks and whose
`HostConfig.PortBindings` maps a port of the container, on which a
process of the container listens, without a host address, with one host port P as
its `HostPort`. No other container uses P. No process of the node uses P,
other than the daemon and its userland proxy where they publish P for the container.

`POST /networks/{id}/connect` to N, for the container, responds 200. P then
answers at any address of the node.

*End of expectation BR-PUB-INTERNAL-ONLY-CONNECT*

<a id="BR-PUB-INTERNAL-ONLY-DISCONNECT"></a>

**Expectation (contract) BR-PUB-INTERNAL-ONLY-DISCONNECT**: A disconnect that leaves only internal networks stops the ports answering

*Observed from:* api, client · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [PRIN-FAITHFUL](../principles.md#PRIN-FAITHFUL) · *Requires:* [BR-HOST-NETNS-VETH-BRIDGE](#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A bridge network N that is not `internal`, and a running container
whose networks are N and one or more `internal` bridge networks and whose
`HostConfig.PortBindings` maps a port of the container, on which a
process of the container listens, to a host port P. No other container uses P. No
process of the node uses P, other than the daemon and its userland proxy where they
publish P for the container.

`POST /networks/{id}/disconnect` from N, for the container, responds 200.
The container's networks are then only `internal` bridge networks, and P does not
answer at any address of the node while the container's networks are only
`internal` bridge networks.

*End of expectation BR-PUB-INTERNAL-ONLY-DISCONNECT*

<a id="bridge-networking-egress"></a>

### Egress

<a id="bridge-networking-gateway-modes"></a>

### Gateway modes

<a id="bridge-networking-default-gateway"></a>

### Default gateway

This subsection covers what is specific to the bridge driver about which endpoint gives
a container its default route, which [Default gateway](network-common.md#network-common-default-gateway) in
[Common networking surface area](network-common.md) covers for every network driver.

<a id="bridge-networking-hosts-without-ipv6"></a>

### Hosts without IPv6

<a id="bridge-networking-deliberately-not-asserted"></a>

## Deliberately not asserted

- Whether an operator's `DOCKER-USER` rules survive a firewalld reload.
