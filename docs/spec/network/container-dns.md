<!-- Code generated from src/network/container-dns.rst by "make md". DO NOT EDIT. -->

# Container DNS surface area

Scope: name resolution inside a container, whatever the drivers of the container's
networks: the `/etc/resolv.conf` that the daemon writes for a container, and
the embedded resolver.

This document is not yet complete.

A *valid* `ndots` is an integer of 0 or more.

A *bridge-mode container* is a container whose `HostConfig.NetworkMode`
is the default bridge.

A container's *configured nameservers* are its `--dns` nameservers or,
for a container created without them, the nameservers in the daemon's `dns`
setting when the container last started. A container created without `--dns`
nameservers, on a daemon without a `dns` setting when the container last
started, has no configured nameservers.

On Linux nodes, an expectation of this spec does not cover a container for which any of
these holds:

- The container is attached only to the default bridge network, and has not had an
  endpoint on a user-defined network since it started.
- The container uses the host's network.
- The container is attached to the `none` network.

An expectation of this spec does not cover a query that the embedded resolver forwards
to an upstream nameserver, where both of these hold:

- The query that the nameserver receives has an EDNS0 OPT record.
- The nameserver's answer over UDP is longer than the UDP size that the record
  advertises.

<a id="container-dns-requirements"></a>

## Requirements

<a id="REQ-DNS-FWD-INTERNAL"></a>

**Requirement REQ-DNS-FWD-INTERNAL**: An internal-only container uses only configured nameservers on its networks

*Source kind:* docs · *Source:* https://github.com/moby/moby/security/advisories/GHSA-mq39-4gv4-mvpx; https://docs.docker.com/engine/release-notes/26.0/#2600; https://docs.docker.com/engine/release-notes/26.1/#2613; https://github.com/moby/moby/pull/47821; https://docs.docker.com/engine/release-notes/28/#2800

*Refines:* [PRIN-LEAST-ACCESS](../principles.md#PRIN-LEAST-ACCESS) · *Refined by:* [DNS-FWD-INTERNAL](#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](#DNS-FWD-INTERNAL-NETWORK-NAMESERVER)

For a container connected only to internal networks, the daemon forwards no request
to a nameserver outside the container's networks. The daemon also forwards no
request from such a container to a nameserver from the host's /etc/resolv.conf,
whatever the nameserver's address. The embedded resolver still forwards the queries
of such a container to each of its configured nameservers whose address is in a
subnet of one of the container's internal networks, where the container can reach
that nameserver from its own network namespace.

*End of requirement REQ-DNS-FWD-INTERNAL*

<a id="REQ-DNS-NAMES-TCP"></a>

**Requirement REQ-DNS-NAMES-TCP**: A name resolves over TCP as over UDP

*Source kind:* observable · *Source:* Clients whose resolver retries a query over TCP when the UDP answer has the TC bit set; as the resolver of glibc does. They rely on that retry to get every address of a name that has more addresses than a UDP answer holds; such as a network alias that many containers share

*Refined by:* [DNS-FWD-TCP](#DNS-FWD-TCP), [DNS-NAMES-TCP](#DNS-NAMES-TCP)

The embedded resolver answers a DNS query over TCP as it answers the query over UDP,
where it answers the query from its own records, or where the upstream nameservers
to which it forwards the query answer the query over TCP as they answer it over UDP.
Over UDP, the embedded resolver sets the TC bit in an answer that it truncates.

*End of requirement REQ-DNS-NAMES-TCP*

<a id="container-dns-rationales"></a>

## Rationales

<a id="container-dns-host-requirements"></a>

## Host requirements

<a id="container-dns-kernel-facilities"></a>

### Kernel facilities

<a id="DNS-HOST-NFTABLES-NAT"></a>

**Host requirement DNS-HOST-NFTABLES-NAT**: nftables with the NAT expression

*Platforms:* linux · *When:* nftables-backend · *Kind:* os · *Kernel options:* `NF_TABLES`, `NF_TABLES_IPV4`, `NFT_NAT`, `NFT_CHAIN_NAT_IPV4`

*Required by:* [DNS-FWD-INTERNAL](#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](#DNS-NAMES-TCP)

*Needed when:* The daemon option `firewall-backend` is `nftables`. An expectation links it when a case of the expectation has a
container or a task that sends a query to the embedded resolver. Without the
facility, the daemon cannot set up the NAT rules for the embedded resolver in the
container's network namespace.

*Kernel options:* `NF_TABLES`, `NF_TABLES_IPV4`,
`NFT_NAT`. Before Linux 5.1, also `NFT_CHAIN_NAT_IPV4`.

*End of host requirement DNS-HOST-NFTABLES-NAT*

<a id="needextend-network-container-dns-0"></a>

<a id="container-dns-programs"></a>

### Programs

<a id="DNS-HOST-IPTABLES-COMMAND"></a>

**Host requirement DNS-HOST-IPTABLES-COMMAND**: iptables with the nat table and the DNAT and SNAT targets

*Platforms:* linux · *When:* iptables-backend · *Kind:* program

*Required by:* [DNS-FWD-INTERNAL](#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](#DNS-NAMES-TCP)

*Facility:* **iptables**, accepting the nat table and the `DNAT`
and `SNAT` targets

*Needed when:* The daemon option `firewall-backend` is `iptables`. An expectation links it when a case of the expectation has a
container or a task that sends a query to the embedded resolver.

*End of host requirement DNS-HOST-IPTABLES-COMMAND*

<a id="needextend-network-container-dns-1"></a>

<a id="DNS-HOST-NFT-COMMAND"></a>

**Host requirement DNS-HOST-NFT-COMMAND**: The nft command

*Platforms:* linux · *When:* nftables-backend, nft-command · *Kind:* program

*Required by:* [DNS-FWD-INTERNAL](#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](#DNS-NAMES-TCP)

*Facility:* **nft**

*Needed when:* The daemon option `firewall-backend` is `nftables` and the daemon runs the **nft** command: its build does not [embed libnftables](../../../project/PACKAGERS.md#embedded-nftables). An expectation links it when a case of the expectation has a
container or a task that sends a query to the embedded resolver.

*End of host requirement DNS-HOST-NFT-COMMAND*

<a id="needextend-network-container-dns-2"></a>

<a id="DNS-HOST-IPTABLES-KERNEL"></a>

**Host requirement DNS-HOST-IPTABLES-KERNEL**: Kernel options for iptables

*Platforms:* linux · *When:* iptables-backend · *Kind:* os · *Kernel options:* `NETFILTER`, `NETFILTER_XTABLES`, `NF_CONNTRACK`, `NF_NAT`, `NETFILTER_XT_NAT`

*Required by:* [DNS-FWD-INTERNAL](#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](#DNS-NAMES-TCP)

*Needed when:* The daemon option `firewall-backend` is `iptables`. An expectation links it when a case of the expectation has a
container or a task that sends a query to the embedded resolver. Without the
facility, the daemon cannot set up the NAT rules for the embedded resolver in the
container's network namespace.

The kernel options that **iptables** needs, whichever implementation provides
it. *Kernel options:* `NETFILTER`, `NETFILTER_XTABLES`,
`NF_CONNTRACK`, `NF_NAT`, `NETFILTER_XT_NAT`

*End of host requirement DNS-HOST-IPTABLES-KERNEL*

<a id="needextend-network-container-dns-3"></a>

<a id="DNS-HOST-IPTABLES-LEGACY-KERNEL"></a>

**Host requirement DNS-HOST-IPTABLES-LEGACY-KERNEL**: Kernel options for iptables from iptables-legacy

*Platforms:* linux · *When:* iptables-backend, iptables-legacy · *Kind:* os · *Kernel options:* `IP_NF_IPTABLES`, `IP_NF_NAT`, `IP_NF_IPTABLES_LEGACY`, `NETFILTER_XTABLES_LEGACY`

*Required by:* [DNS-FWD-INTERNAL](#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](#DNS-NAMES-TCP)

*Needed when:* The daemon option `firewall-backend` is `iptables` and the program, `iptables` or `ip6tables`, that the requirement is about and that the daemon runs is the legacy implementation. An expectation links it when a case of the expectation has a
container or a task that sends a query to the embedded resolver. Without the
facility, the daemon cannot set up the NAT rules for the embedded resolver in the
container's network namespace.

The kernel options that **iptables** needs when iptables-legacy provides it.
*Kernel options:* `IP_NF_IPTABLES`, `IP_NF_NAT`.
`IP_NF_IPTABLES_LEGACY` from Linux 6.9, and
`NETFILTER_XTABLES_LEGACY` from Linux 6.17.

*End of host requirement DNS-HOST-IPTABLES-LEGACY-KERNEL*

<a id="needextend-network-container-dns-4"></a>

<a id="DNS-HOST-IPTABLES-NFT-KERNEL"></a>

**Host requirement DNS-HOST-IPTABLES-NFT-KERNEL**: Kernel options for iptables from iptables-nft

*Platforms:* linux · *When:* iptables-backend, iptables-nft · *Kind:* os · *Kernel options:* `NF_TABLES`, `NF_TABLES_IPV4`, `NFT_COMPAT`, `NFT_NAT`, `NFT_CHAIN_NAT_IPV4`

*Required by:* [DNS-FWD-INTERNAL](#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](#DNS-NAMES-TCP)

*Needed when:* The daemon option `firewall-backend` is `iptables` and the program, `iptables` or `ip6tables`, that the requirement is about and that the daemon runs is the nftables-based implementation. An expectation links it when a case of the expectation has a
container or a task that sends a query to the embedded resolver. Without the
facility, the daemon cannot set up the NAT rules for the embedded resolver in the
container's network namespace.

The kernel options that **iptables** needs when iptables-nft provides it.
*Kernel options:* `NF_TABLES`, `NF_TABLES_IPV4`,
`NFT_COMPAT`, `NFT_NAT`. Before Linux 5.1,
`NFT_CHAIN_NAT_IPV4` in place of `NFT_NAT`.

*End of host requirement DNS-HOST-IPTABLES-NFT-KERNEL*

<a id="needextend-network-container-dns-5"></a>

<a id="container-dns-host-configuration"></a>

### Host configuration

<a id="container-dns-file-resolv-conf"></a>

## `resolv.conf`

The expectations of this section hold for a `/etc/resolv.conf` that has not
changed since the daemon wrote it.

<a id="container-dns-names-and-answers"></a>

## Names and answers

The *order of the networks* ranks the querying container's networks on a Linux
node. On a node that is not in a Swarm, the order of the networks follows these rules,
in this order:

1. Endpoints with a higher `GwPriority` first.
2. Networks that are not `internal` first.
3. Endpoints that give the querying container a gateway or a default route for more IP
   versions first. This rule applies whether or not the querying container's default
   route for a version goes through those endpoints.
4. Network names in byte order.

Each rule orders only the networks that the earlier rules leave equal.

<a id="DNS-NAMES-TCP"></a>

**Expectation (contract) DNS-NAMES-TCP**: A name with records gets the same answer over TCP as over UDP

*Observed from:* ctr · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [REQ-DNS-NAMES-TCP](#REQ-DNS-NAMES-TCP) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [DNS-HOST-IPTABLES-COMMAND](#DNS-HOST-IPTABLES-COMMAND), [DNS-HOST-IPTABLES-KERNEL](#DNS-HOST-IPTABLES-KERNEL), [DNS-HOST-IPTABLES-LEGACY-KERNEL](#DNS-HOST-IPTABLES-LEGACY-KERNEL), [DNS-HOST-IPTABLES-NFT-KERNEL](#DNS-HOST-IPTABLES-NFT-KERNEL), [DNS-HOST-NFT-COMMAND](#DNS-HOST-NFT-COMMAND), [DNS-HOST-NFTABLES-NAT](#DNS-HOST-NFTABLES-NAT), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A querying container, and a name that the embedded resolver has
records for on one of the querying container's networks

The embedded resolver answers an A, AAAA or MX query for the name over UDP and over
TCP from its own records, without forwarding the query, with the same rcode over
both. The answer over TCP has every record of the answer over UDP. The answer over
UDP has every record of the answer over TCP, or has the TC bit. In this expectation,
the records of an answer are those of its answer section.

*End of expectation DNS-NAMES-TCP*

<a id="container-dns-forwarding"></a>

## Forwarding

On Windows nodes, the expectations of this section that state what the embedded resolver
forwards, or how it answers a query that it forwards, hold for a container whose
endpoints are each on a `nat` network that was created without
`com.docker.network.windowsshim.disable_gatewaydns` set to true.

An expectation of this section that says that the embedded resolver forwards a query
upstream does not cover a container whose configured nameservers are all `127.0.0.11`.
A sentence that says where the queries that the embedded resolver sends arrive, or that
the embedded resolver sends no query, does not say that the embedded resolver forwards a
query.

<a id="DNS-FWD-TCP"></a>

**Expectation (contract) DNS-FWD-TCP**: A forwarded query gets the same answer over TCP as over UDP

*Observed from:* ctr · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [REQ-DNS-NAMES-TCP](#REQ-DNS-NAMES-TCP) · *Exact form:* [DNS-FWD-TCP-UNTRUNCATED](#DNS-FWD-TCP-UNTRUNCATED) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [DNS-HOST-IPTABLES-COMMAND](#DNS-HOST-IPTABLES-COMMAND), [DNS-HOST-IPTABLES-KERNEL](#DNS-HOST-IPTABLES-KERNEL), [DNS-HOST-IPTABLES-LEGACY-KERNEL](#DNS-HOST-IPTABLES-LEGACY-KERNEL), [DNS-HOST-IPTABLES-NFT-KERNEL](#DNS-HOST-IPTABLES-NFT-KERNEL), [DNS-HOST-NFT-COMMAND](#DNS-HOST-NFT-COMMAND), [DNS-HOST-NFTABLES-NAT](#DNS-HOST-NFTABLES-NAT), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A querying container, and a question that the embedded resolver
forwards to the querying container's upstream nameservers for a query over UDP,
where each of those nameservers receives each query with that question that the
embedded resolver sends it, over UDP and over TCP, and answers it within 1 second,
and all of those answers have the same rcode and the same records in any order

The embedded resolver answers a query with that question over UDP and over TCP, with
the same rcode over both. The answer over TCP has every record of the answer over
UDP. The answer over UDP has every record of the answer over TCP, or has the TC bit.
In this expectation, the records of an answer are those of its answer section,
without their TTLs.

*End of expectation DNS-FWD-TCP*

<a id="DNS-FWD-TCP-UNTRUNCATED"></a>

**Expectation (detector) DNS-FWD-TCP-UNTRUNCATED**: A forwarded answer over UDP has every record, whatever its size

*Observed from:* ctr · *Depends on:* none · *Platforms:* linux, windows

*Exact form of:* [DNS-FWD-TCP](#DNS-FWD-TCP) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [DNS-HOST-IPTABLES-COMMAND](#DNS-HOST-IPTABLES-COMMAND), [DNS-HOST-IPTABLES-KERNEL](#DNS-HOST-IPTABLES-KERNEL), [DNS-HOST-IPTABLES-LEGACY-KERNEL](#DNS-HOST-IPTABLES-LEGACY-KERNEL), [DNS-HOST-IPTABLES-NFT-KERNEL](#DNS-HOST-IPTABLES-NFT-KERNEL), [DNS-HOST-NFT-COMMAND](#DNS-HOST-NFT-COMMAND), [DNS-HOST-NFTABLES-NAT](#DNS-HOST-NFTABLES-NAT), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A querying container, and a question that the embedded resolver
forwards to the querying container's upstream nameservers for a query over UDP,
where each of those nameservers receives each query with that question that the
embedded resolver sends it, over UDP and over TCP, and answers it within 1 second,
and all of those answers have the same rcode and the same records in any order

The answer of the embedded resolver over UDP to a query with that question has every
record of its answer over TCP to such a query, also where the query over UDP has no
EDNS0 OPT record and the answer over UDP is longer than 512 bytes. In this
expectation, the records of an answer are those of its answer section, without their
TTLs.

*End of expectation DNS-FWD-TCP-UNTRUNCATED*

<a id="DNS-FWD-INTERNAL"></a>

**Expectation (contract) DNS-FWD-INTERNAL**: An internal-only container never queries unreachable or host nameservers

*Observed from:* ctr, node, underlay · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-DNS-FWD-INTERNAL](#REQ-DNS-FWD-INTERNAL) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [DNS-HOST-IPTABLES-COMMAND](#DNS-HOST-IPTABLES-COMMAND), [DNS-HOST-IPTABLES-KERNEL](#DNS-HOST-IPTABLES-KERNEL), [DNS-HOST-IPTABLES-LEGACY-KERNEL](#DNS-HOST-IPTABLES-LEGACY-KERNEL), [DNS-HOST-IPTABLES-NFT-KERNEL](#DNS-HOST-IPTABLES-NFT-KERNEL), [DNS-HOST-NFT-COMMAND](#DNS-HOST-NFT-COMMAND), [DNS-HOST-NFTABLES-NAT](#DNS-HOST-NFTABLES-NAT), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* Linux nodes whose daemon has any `dns` setting or has
none, with a container that has one or more networks, each of them `internal`

No query of the container that the embedded resolver sends to a nameserver arrives
at a listener at which a query that the container itself sends from its own network
namespace, to the same address and port, would not arrive. Where the container has
no configured nameservers, or each of its configured nameservers is `127.0.0.11`,
the embedded resolver sends no DNS query message for a query of the container onto
any interface of the container's network namespace or of the node's host network
namespace, whatever nameservers, if any, the host's `resolv.conf` names. A DNS
query message is a DNS message whose QR bit is 0.

*End of expectation DNS-FWD-INTERNAL*

<a id="DNS-FWD-INTERNAL-NETWORK-NAMESERVER"></a>

**Expectation (contract) DNS-FWD-INTERNAL-NETWORK-NAMESERVER**: An internal-only container resolves through a nameserver on its networks

*Observed from:* ctr · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [REQ-DNS-FWD-INTERNAL](#REQ-DNS-FWD-INTERNAL) · *Requires:* [BR-HOST-NETNS-VETH-BRIDGE](bridge-networking.md#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [DNS-HOST-IPTABLES-COMMAND](#DNS-HOST-IPTABLES-COMMAND), [DNS-HOST-IPTABLES-KERNEL](#DNS-HOST-IPTABLES-KERNEL), [DNS-HOST-IPTABLES-LEGACY-KERNEL](#DNS-HOST-IPTABLES-LEGACY-KERNEL), [DNS-HOST-IPTABLES-NFT-KERNEL](#DNS-HOST-IPTABLES-NFT-KERNEL), [DNS-HOST-NFT-COMMAND](#DNS-HOST-NFT-COMMAND), [DNS-HOST-NFTABLES-NAT](#DNS-HOST-NFTABLES-NAT), [NET-HOST-FIREWALL-PASSES-TRAFFIC](network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A Linux node with all of these:

- an `internal` bridge network N that was created without
  `com.docker.network.bridge.enable_icc`
- a running container S on N, in which a DNS server listens on UDP and TCP port 53
  at S's IPv4 address on N and has an A record for a name X of two or more labels,
  such as `ns.example`
- a running container C that is attached only to `internal` networks, N among
  them, and that was created with `--dns` naming only S's IPv4 address on
  N, where no endpoint on C's networks has the name X, and X is not
  `<name>.<network>` for one of C's networks

From C, X resolves to the address that S's A record for X gives, for a query over
UDP and for a query over TCP.

*End of expectation DNS-FWD-INTERNAL-NETWORK-NAMESERVER*

<a id="container-dns-port-53-in-the-container"></a>

## Port 53 in the container

<a id="container-dns-deliberately-not-asserted"></a>

## Deliberately not asserted

- The comments the daemon writes into `resolv.conf`, such as the file's header and
  the comment that records where `ndots` came from.
- The firewall rules that the daemon programs in a container's network namespace:
  whether they exist, their content and names, and the hooks and priorities of their
  base chains.
