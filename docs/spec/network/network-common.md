<!-- Code generated from src/network/network-common.rst by "make md". DO NOT EDIT. -->

# Common networking surface area

Scope: the behavior that every network driver must have, the Engine API requests for
networks and endpoints whose behavior does not depend on the network's driver, and
the macvlan driver, which has no spec of its own.

This document is not yet complete.

[Network lifecycle & API surface](../swarm/network/swarm-networking.md#swarm-networking-network-lifecycle-api-surface) in
[Swarm networking surface area](../swarm/network/swarm-networking.md) covers the requests that are specific to
Swarm-scoped networks.

An endpoint *requests an interface name* when its
`com.docker.network.endpoint.ifname` is set to that name and that name is not
empty. The endpoint requests only that name, as the option gives it, also where the name
contains `%d`.

<a id="network-common-requirements"></a>

## Requirements

<a id="REQ-NET-API-BACKWARD-COMPATIBLE"></a>

**Requirement REQ-NET-API-BACKWARD-COMPATIBLE**: Code written against an API version keeps working on later daemons

*Source kind:* docs · *Source:* https://docs.docker.com/reference/api/engine/#versioned-api-and-sdk; https://docs.docker.com/reference/api/engine/#minimum-api-version

*Refines:* [PRIN-STABLE](../principles.md#PRIN-STABLE) · *Refined by:* [NET-IFACE-NAME-PATTERN](#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED-WINDOWS](#NET-IFACE-NAME-REQUESTED-WINDOWS)

Code that uses the Engine API keeps working without changes against later daemons
that support the API version that the code uses. The daemon adjusts requests and
responses to the API version that the client uses.

*End of requirement REQ-NET-API-BACKWARD-COMPATIBLE*

<a id="REQ-NET-IFACE-NAME"></a>

**Requirement REQ-NET-IFACE-NAME**: An endpoint's ifname option names its interface in the container

*Source kind:* docs · *Source:* https://docs.docker.com/engine/release-notes/28/#2800

*Refined by:* [NET-IFACE-NAME-REQUESTED](#NET-IFACE-NAME-REQUESTED) · *Violated by:* [NET-IFACE-NAME-KERNEL-REWRITE](#NET-IFACE-NAME-KERNEL-REWRITE)

The endpoint option com.docker.network.endpoint.ifname sets the name of the
container's interface, for every built-in driver on Linux.

*End of requirement REQ-NET-IFACE-NAME*

<a id="REQ-NET-INSPECT-CONFIGURATION"></a>

**Requirement REQ-NET-INSPECT-CONFIGURATION**: Network inspect reports the network's configuration as created

*Source kind:* api · *Source:* api/openapi.yaml: definition Network (Created/Scope/Driver/EnableIPv6/IPAM/Internal/Attachable/Ingress/ConfigFrom/Labels); api/openapi.yaml: operation NetworkInspect

*Refined by:* [NET-API-INSPECT-CONFIGURATION](#NET-API-INSPECT-CONFIGURATION), [NET-RESTART-BRIDGE-NETWORK-KEPT](#NET-RESTART-BRIDGE-NETWORK-KEPT), [SWARM-SCOPED-INSPECT](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT) · *Violated by:* [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [SWARM-INGRESS-INSPECT-NO-LABELS](../swarm/network/swarm-networking.md#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-SCALE-UNALLOCATABLE-INSPECT](../swarm/network/swarm-networking.md#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT-CREATED-LOCAL)

GET /networks/{id} reports a network's scope, when it was created, and its IPAM
configuration. GET /networks/{id} also reports the name of the driver given at
create, and the EnableIPv6, Internal, Attachable, Ingress, ConfigFrom and Labels
given at create. The IPAM configuration holds the subnets and gateways given at
create. For each address family for which no subnet was given at create, it also
holds the subnet that the daemon chose. For each subnet without a gateway given at
create, it also holds the gateway that the daemon chose.

*End of requirement REQ-NET-INSPECT-CONFIGURATION*

<a id="REQ-NET-LIVE-RESTORE"></a>

**Requirement REQ-NET-LIVE-RESTORE**: With live-restore, containers keep running while the daemon is down

*Source kind:* docs · *Source:* https://docs.docker.com/engine/daemon/live-restore/

*Refined by:* [NET-RESTART-LIVE-RESTORE-PORTS](#NET-RESTART-LIVE-RESTORE-PORTS)

With live-restore enabled, containers keep running when the daemon terminates or
restarts, so that daemon crashes, outages and upgrades do not interrupt them.

*End of requirement REQ-NET-LIVE-RESTORE*

<a id="REQ-NET-NAME-UNIQUE"></a>

**Requirement REQ-NET-NAME-UNIQUE**: Creating a network with an existing network's name is refused

*Source kind:* api · *Source:* https://docs.docker.com/reference/api/engine/version-history/#v144-api-changes; https://github.com/moby/moby/pull/35030

*Refined by:* [NET-API-CREATE-DUPLICATE-NAME](#NET-API-CREATE-DUPLICATE-NAME), [SWARM-SCOPED-NAME-CONFLICT](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-CONFLICT) · *Violated by:* [SWARM-SCOPED-NAME-COLLISION-LOCAL](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-LOCAL)

Network names must be unique. A create with the name of an existing network is
refused at every API version, with the status 409.

*End of requirement REQ-NET-NAME-UNIQUE*

<a id="network-common-rationales"></a>

## Rationales

<a id="RAT-NET-DRIVER-PROPERTY-SETS"></a>

**Rationale RAT-NET-DRIVER-PROPERTY-SETS**: Driver properties decide a container's interfaces and its MAC requests

*Rationale of:* [NET-DRVPROP-ADDS-INTERFACE](#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](#NET-DRVPROP-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](../swarm/network/network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](../swarm/network/network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE)

Expectations in several specs are scoped by a property of the network's driver.
Examples of such a property are "a driver that adds an interface to the container"
and "a driver that accepts an endpoint MAC address". Those expectations do not list
the drivers. The detectors that link this rationale say which built-in drivers have
each property. A driver that started or stopped adding an interface would add or
remove an interface in every container on its networks. The operator's tooling and
debugging inside the container would then see a different set of interfaces. A
driver that started or stopped accepting an endpoint MAC address would change which
requests that set `MacAddress` for an endpoint on its networks succeed.
Either change should be deliberate.

*End of rationale RAT-NET-DRIVER-PROPERTY-SETS*

<a id="network-common-host-requirements"></a>

## Host requirements

<a id="network-common-kernel-facilities"></a>

### Kernel facilities

<a id="NET-HOST-NETNS"></a>

**Host requirement NET-HOST-NETNS**: Network namespaces

*Platforms:* linux · *Kind:* os · *Kernel options:* `NET_NS`

*Required by:* [BR-CLEAN-STATE-LOST](bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-RESTART-BRIDGE-NETWORK-KEPT](#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](../swarm/network/swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](../swarm/network/swarm-networking.md#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](../swarm/network/network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](../swarm/network/network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](../swarm/network/swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](../swarm/network/swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](../swarm/network/swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](../swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](../swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](../swarm/network/swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](../swarm/network/swarm-networking.md#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](../swarm/network/swarm-networking.md#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](../swarm/network/swarm-networking.md#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](../swarm/network/swarm-networking.md#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](../swarm/network/network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](../swarm/network/network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](../swarm/network/network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](../swarm/network/swarm-networking.md#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](../swarm/network/swarm-networking.md#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](../swarm/network/swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](../swarm/network/swarm-networking.md#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](../swarm/network/swarm-networking.md#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](../swarm/network/swarm-networking.md#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](../swarm/network/swarm-networking.md#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](../swarm/network/swarm-networking.md#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](../swarm/network/swarm-networking.md#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Needed when:* Always.

Without the facility, the daemon starts no container other than one whose
`HostConfig.NetworkMode` is `host` or `container:<name>`.

*End of host requirement NET-HOST-NETNS*

<a id="needextend-network-network-common-0"></a>

<a id="NET-HOST-MACVLAN"></a>

**Host requirement NET-HOST-MACVLAN**: macvlan links

*Platforms:* linux · *Kind:* os · *Kernel options:* `MACVLAN` · *Tags:* macvlan

*Required by:* [NET-DRVPROP-ADDS-INTERFACE](#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-NAME-KERNEL-REWRITE](#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](#NET-IFACE-NAME-REQUESTED), [SWARM-SCOPED-ATTACHABLE-STANDALONE](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI)

*Needed when:* Always. An expectation links it when a case of the expectation has a
container on a `macvlan` network. Without the facility, a request that
starts such a container is refused.

*End of host requirement NET-HOST-MACVLAN*

<a id="network-common-host-configuration"></a>

### Host configuration

<a id="NET-HOST-FIREWALL-PASSES-TRAFFIC"></a>

**Host requirement NET-HOST-FIREWALL-PASSES-TRAFFIC**: The host's firewall passes the traffic that an expectation involves

*Platforms:* linux, windows · *Kind:* config

*Required by:* [BR-CLEAN-STATE-LOST](bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-REQUESTED-WINDOWS](#NET-IFACE-NAME-REQUESTED-WINDOWS), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-IFACE-WINDOWS-NAME-IGNORED](#NET-IFACE-WINDOWS-NAME-IGNORED), [NET-RESTART-BRIDGE-NETWORK-KEPT](#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](../swarm/network/swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](../swarm/network/swarm-networking.md#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](../swarm/network/network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](../swarm/network/network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](../swarm/network/swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](../swarm/network/swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](../swarm/network/swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](../swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](../swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](../swarm/network/swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](../swarm/network/swarm-networking.md#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](../swarm/network/swarm-networking.md#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](../swarm/network/swarm-networking.md#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](../swarm/network/swarm-networking.md#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](../swarm/network/network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](../swarm/network/network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](../swarm/network/network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](../swarm/network/swarm-networking.md#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](../swarm/network/swarm-networking.md#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](../swarm/network/swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](../swarm/network/swarm-networking.md#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](../swarm/network/swarm-networking.md#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](../swarm/network/swarm-networking.md#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](../swarm/network/swarm-networking.md#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](../swarm/network/swarm-networking.md#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](../swarm/network/swarm-networking.md#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](../swarm/network/swarm-networking.md#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](../swarm/network/swarm-networking.md#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Facility:* The host's firewall passes the traffic that an expectation involves, to
and from the node, its containers and its published ports. The host's firewall is
every firewall rule of the node, and on a node where firewalld runs also firewalld's
configuration, other than all of these:

- the firewall rules and the firewalld configuration that the daemon programs
- the firewalld configuration of an expectation ([firewalld](README.md#network-readme-firewalld) in
  [Networking behavior specifications](README.md))
- the firewall rules that firewalld programs for those two firewalld configurations

Rules that an operator or the operating system adds outside firewalld are part of
the host's firewall, also on a node where firewalld runs.

*Needed when:* Always.

Traffic that the host's firewall drops does not reach its destination.

*End of host requirement NET-HOST-FIREWALL-PASSES-TRAFFIC*

<a id="needextend-network-network-common-1"></a>

<a id="network-common-network-api"></a>

## Network API

<a id="NET-API-CREATE-DUPLICATE-NAME"></a>

**Expectation (contract) NET-API-CREATE-DUPLICATE-NAME**: Creating a network with an existing network's name responds 409

*Observed from:* api · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [REQ-API-ERROR-STATUS](../api/api-common.md#REQ-API-ERROR-STATUS), [REQ-NET-NAME-UNIQUE](#REQ-NET-NAME-UNIQUE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* An existing network whose name is not the name of a predefined
network, whether or not it was created with `ConfigOnly` set

On the node that has the network, `POST /networks/create` with the network's
name responds 409, whether or not the request sets `ConfigOnly`. That
holds also for a request whose `Driver` is `host`. The 409 response
adds no network: `GET /networks` on that node then lists the same networks
with that name as before the request.

*End of expectation NET-API-CREATE-DUPLICATE-NAME*

<a id="NET-API-CONNECT-MISSING-START-FAILS"></a>

**Expectation (defect) NET-API-CONNECT-MISSING-START-FAILS**: A connect to a missing network gives no warning of the start's 404

*Observed from:* api:solo · *Depends on:* none · *Platforms:* linux, windows

*Pinned by:* [NET-API-CONNECT-MISSING-CREATED-LATER](#NET-API-CONNECT-MISSING-CREATED-LATER) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Violates:* [PRIN-WARN-AHEAD](../principles.md#PRIN-WARN-AHEAD)

*Applies to:* A node that is not in a Swarm, with a created or stopped container
whose `HostConfig.NetworkMode` is not `container:<name>`, and that was
not created with `NetworkDisabled` true

`POST /networks/{id}/connect` for the container, with an `{id}` that is
not the name or an ID prefix of any network, responds 200 with an empty body. That
response gives no warning. `POST /containers/{id}/start` for the container
then responds 404 while no network has that name, with a message that contains
`network <name> not found`.

*End of expectation NET-API-CONNECT-MISSING-START-FAILS*

<a id="NET-API-CONNECT-MISSING-CREATED-LATER"></a>

**Expectation (detector) NET-API-CONNECT-MISSING-CREATED-LATER**: A container connected to a missing network uses it once it is created

*Observed from:* api · *Depends on:* none · *Platforms:* linux, windows

*Pins:* [NET-API-CONNECT-MISSING-START-FAILS](#NET-API-CONNECT-MISSING-START-FAILS) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A created or stopped container whose
`HostConfig.NetworkMode` is none of `host`, `none` and
`container:<name>`, and that was not created with `NetworkDisabled`
true

`POST /networks/{id}/connect` for the container, with an `{id}` that is
not the name or an ID prefix of any network, responds 200. A client then creates a
network with that name that is not config-only, with `POST /networks/create`
without a `Driver`. `POST /containers/{id}/start` for the
container then responds 204. The container then has an address on that network.

*End of expectation NET-API-CONNECT-MISSING-CREATED-LATER*

<a id="NET-API-INSPECT-CONFIGURATION"></a>

**Expectation (contract) NET-API-INSPECT-CONFIGURATION**: GET /networks/{id} reports Scope local and the network's create fields

*Observed from:* api · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [REQ-NET-INSPECT-CONFIGURATION](#REQ-NET-INSPECT-CONFIGURATION) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Concerned by:* [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET)

*Applies to:* A network that a `POST /networks/create` request created
without `ConfigFrom`, where that request gave no `Scope` or
gave `Scope` as `local`, and whose driver is one of these:

- a built-in node-local driver
- on Windows, `nat`, `transparent`, `l2bridge`,
  `l2tunnel`, `internal`, `private` or `ics`

`GET /networks/{id}` for the network reports `Scope` as
`local`. `GET /networks/{id}` reports as `Created` a time. By
the node's clock, that time is not before the daemon received the `POST /networks/create` request for the network. By the node's clock, that time is also
not after the daemon sent the response to that request. For each of
`Driver`, `Internal`, `Attachable`,
`EnableIPv6` and `Labels` that the request gave, `GET /networks/{id}` reports the value that the request gave. For each subnet that the
request gave in `IPAM.Config`, of an IP version for which `GET /networks/{id}` reports `EnableIPv4` or `EnableIPv6` as true,
and whose address is not zero in every bit that its prefix length covers, the
`IPAM.Config` that `GET /networks/{id}` reports has an entry
whose `Subnet` is the same prefix as that subnet. For a create request
without `com.docker.network.enable_ipv4` and
`com.docker.network.enable_ipv6` in its `Options`, on a daemon
whose `default-network-opts` gives neither option for the network's
driver, `GET /networks/{id}` reports `EnableIPv4` as true unless
the request gives `EnableIPv4` as false, and reports
`EnableIPv6` as true where, and only where, the request sets
`EnableIPv6`. Two prefixes are the same when they have the same IP
version and the same prefix length, and their addresses are equal in the bits that
the prefix length covers. Where the request gave a subnet as an IPv4-mapped IPv6
prefix with a length of 96 or more, the subnet that the request gave is, for that
comparison, for its IP version and for the bits of its address, the IPv4 prefix
whose length is 96 less. A reported `Subnet` is compared as the response
gives it. For example, for a request that gave `::ffff:10.20.0.0/120`, the
reported `IPAM.Config` has an entry whose `Subnet` is
`10.20.0.0/24`. A reported `::ffff:10.20.0.0/120` is an IPv6 prefix, and is not
the same prefix as `10.20.0.0/24`.

*End of expectation NET-API-INSPECT-CONFIGURATION*

<a id="NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET"></a>

**Expectation (defect) NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET**: A subnet of an IP version that the network disables is dropped without a warning

*Observed from:* api · *Depends on:* none · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Concerns:* [NET-API-INSPECT-CONFIGURATION](#NET-API-INSPECT-CONFIGURATION) · *Violates:* [REQ-NET-INSPECT-CONFIGURATION](#REQ-NET-INSPECT-CONFIGURATION)

*Applies to:* A node that is not in a Swarm

`POST /networks/create` for a `bridge` or `macvlan` network,
without `ConfigFrom`, that gives in `IPAM.Config` a subnet S
of an IP version that the request does not enable, and that enables the other IP
version ([*NET-API-INSPECT-CONFIGURATION*](#NET-API-INSPECT-CONFIGURATION)), responds 201 with an empty
`Warning`. `GET /networks/{id}` for the network then reports an
`IPAM.Config` without an entry whose `Subnet` is the same
prefix as S. Where both networks use the default IPAM driver, a later `POST /networks/create` for a `bridge` network, whose `IPAM.Config` has
one entry, which gives S and no other field, and that enables the IP version of S,
responds 201 when no network of the node other than the first network has a subnet
that overlaps S in the `IPAM.Config` that `GET /networks/{id}`
reports for it.

*End of expectation NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET*

<a id="network-common-endpoint-interfaces"></a>

## Endpoint interfaces

In this section, an endpoint is an endpoint of a network driver that adds an interface
to the container ([Driver properties](#network-common-driver-properties)).

The *interface prefix* of a network is the value of its
`com.docker.network.container_iface_prefix` where the network is a bridge
network and that value is not empty. The interface prefix of every other network is
`eth`.

<a id="NET-IFACE-NAME-REQUESTED"></a>

**Expectation (contract) NET-IFACE-NAME-REQUESTED**: An endpoint's interface has the name that it requests

*Observed from:* api, ctr · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [REQ-NET-IFACE-NAME](#REQ-NET-IFACE-NAME) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](#NET-HOST-MACVLAN), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Assumes:* [NET-DRVPROP-ADDS-INTERFACE](#NET-DRVPROP-ADDS-INTERFACE) · *Concerned by:* [NET-IFACE-NAME-KERNEL-REWRITE](#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-WINDOWS-NAME-IGNORED](#NET-IFACE-WINDOWS-NAME-IGNORED)

*Applies to:* For the start, a created or stopped container, and, for the connect, a
running container and a network that the container is not on, where the endpoints of
the container that request an interface name, and for the connect the endpoint of
the request, each request a different name, and each name that such an endpoint
requests meets all of these:

- It is a valid interface name that contains no `%`, and it is neither `all` nor
  `default`.
- No interface of a new network namespace of the node, such as `lo`, has
  that name.
- It is not decimal digits appended to `eth` or to the interface prefix of a
  network of the container or, for the connect, of the network of the connect.
- For the connect, no interface in the container's network namespace has that name.

`POST /containers/{id}/start` for the created or stopped container responds
204, and the container's interface for each endpoint that requests an interface name
then has the name that the endpoint requests. `POST /networks/{id}/connect`
to the network for the running container, with an endpoint that requests an
interface name, responds 200. The container's interface on that network then has the
name that the endpoint requests.

*End of expectation NET-IFACE-NAME-REQUESTED*

<a id="NET-IFACE-NAME-PATTERN"></a>

**Expectation (contract) NET-IFACE-NAME-PATTERN**: A requested name with %d is accepted

*Observed from:* api, ctr · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [REQ-NET-API-BACKWARD-COMPATIBLE](#REQ-NET-API-BACKWARD-COMPATIBLE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](#NET-HOST-MACVLAN), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Assumes:* [NET-DRVPROP-ADDS-INTERFACE](#NET-DRVPROP-ADDS-INTERFACE) · *Concerned by:* [NET-IFACE-NAME-KERNEL-REWRITE](#NET-IFACE-NAME-KERNEL-REWRITE)

*Applies to:* A Linux node, with an endpoint E that requests an interface name of
the form that this expectation gives, where E is, for the start, an endpoint of a
created or stopped container, and, for the connect, the endpoint of a connect of a
running container to a network that the container is not on, and where all of these
hold:

- No other endpoint of the container requests an interface name.
- E does not set `com.docker.network.endpoint.sysctls`.
- E is not on an `ipvlan` network whose `ipvlan_mode` is `l3` or
  `l3s`.

The form is a valid interface name in which `%d` appears once and no other `%`
appears. No name that the form gives, with `%d` replaced by a decimal number, is
decimal digits appended to `eth` or to the interface prefix of a network of the
container or, for the connect, of the network of the connect.

`POST /containers/{id}/start` for the created or stopped container responds
204. `POST /networks/{id}/connect` to the network for the running container,
with E, responds 200. After each of these requests, the container has an interface
on the network of E.

*End of expectation NET-IFACE-NAME-PATTERN*

<a id="NET-IFACE-NAME-KERNEL-REWRITE"></a>

**Expectation (defect) NET-IFACE-NAME-KERNEL-REWRITE**: A requested name with %d gives an interface a number in its place

*Observed from:* api, ctr · *Depends on:* os-linux · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](#NET-HOST-MACVLAN), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Assumes:* [NET-DRVPROP-ADDS-INTERFACE](#NET-DRVPROP-ADDS-INTERFACE) · *Concerns:* [NET-IFACE-NAME-PATTERN](#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](#NET-IFACE-NAME-REQUESTED) · *Violates:* [PRIN-FAILS-CLOSED](../principles.md#PRIN-FAILS-CLOSED), [REQ-NET-IFACE-NAME](#REQ-NET-IFACE-NAME)

*Applies to:* An endpoint E that [*NET-IFACE-NAME-PATTERN*](#NET-IFACE-NAME-PATTERN) applies to, for the
start or for the connect

`POST /containers/{id}/start` for the created or stopped container responds
204. `POST /networks/{id}/connect` to the network for the running container,
with E, responds 200. After each of these requests, the name of the container's
interface for E is the requested name with `%d` replaced by a decimal number.

*End of expectation NET-IFACE-NAME-KERNEL-REWRITE*

<a id="NET-IFACE-NAME-TAKEN-CONNECT-REFUSED"></a>

**Expectation (contract) NET-IFACE-NAME-TAKEN-CONNECT-REFUSED**: A connect is refused when the interface name is taken in the container

*Observed from:* api · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [PRIN-FAILS-CLOSED](../principles.md#PRIN-FAILS-CLOSED), [PRIN-OWNS-ONLY-ITS-OWN](../principles.md#PRIN-OWNS-ONLY-ITS-OWN) · *Requires:* [BR-HOST-NETNS-VETH-BRIDGE](bridge-networking.md#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Concerned by:* [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT)

*Applies to:* A running container C and a bridge network N that C is not on, where
an interface in C's network namespace has the name that the endpoint of the connect
gets, which is one of these:

- for an endpoint that requests an interface name, that name, where the name is a
  valid interface name that contains no `%`
- for an endpoint that requests no interface name, where no endpoint of C requests
  an interface name, the interface prefix of N followed by the smallest whole
  number, written in decimal, for which no interface of an endpoint of C has that
  name

`POST /networks/{id}/connect` to N for C is refused. `GET /containers/{id}/json` for C then reports the same networks as before the connect.
`GET /networks/{id}` for N then does not report C in
`Containers`.

*End of expectation NET-IFACE-NAME-TAKEN-CONNECT-REFUSED*

<a id="NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT"></a>

**Expectation (defect) NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT**: A refused connect leaves its interface in the container until the container stops

*Observed from:* ctr, node · *Depends on:* os-linux · *Platforms:* linux

*Requires:* [BR-HOST-NETNS-VETH-BRIDGE](bridge-networking.md#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Concerns:* [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED) · *Violates:* [PRIN-NO-LEAKS](../principles.md#PRIN-NO-LEAKS)

*Applies to:* A running container C and a bridge network N that
[*NET-IFACE-NAME-TAKEN-CONNECT-REFUSED*](#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED) applies to

`POST /networks/{id}/connect` to N for C is refused. While C runs after that
refusal, C's network namespace has a veth interface that it did not have before the
connect, and the peer of that veth interface is a port of N's bridge on the node.

*End of expectation NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT*

<a id="NET-IFACE-NAME-REQUESTED-WINDOWS"></a>

**Expectation (contract) NET-IFACE-NAME-REQUESTED-WINDOWS**: On Windows, a container whose endpoint requests an interface name starts

*Observed from:* api · *Depends on:* os-windows · *Platforms:* windows

*Refines:* [REQ-NET-API-BACKWARD-COMPATIBLE](#REQ-NET-API-BACKWARD-COMPATIBLE) · *Requires:* [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY) · *Assumes:* [NET-DRVPROP-ADDS-INTERFACE](#NET-DRVPROP-ADDS-INTERFACE) · *Concerned by:* [NET-IFACE-WINDOWS-NAME-IGNORED](#NET-IFACE-WINDOWS-NAME-IGNORED)

*Applies to:* Windows nodes with a created or stopped container with an endpoint
that requests an interface name

`POST /containers/{id}/start` for the container responds 204. `GET /containers/{id}/json` then reports `State.Running` true. The response to
that GET also reports a non-empty `EndpointID` for the network.

*End of expectation NET-IFACE-NAME-REQUESTED-WINDOWS*

<a id="NET-IFACE-WINDOWS-NAME-IGNORED"></a>

**Expectation (defect) NET-IFACE-WINDOWS-NAME-IGNORED**: On Windows, the interface does not get the requested name

*Observed from:* ctr · *Depends on:* os-windows · *Platforms:* windows

*Requires:* [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY) · *Assumes:* [NET-DRVPROP-ADDS-INTERFACE](#NET-DRVPROP-ADDS-INTERFACE) · *Concerns:* [NET-IFACE-NAME-REQUESTED](#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-REQUESTED-WINDOWS](#NET-IFACE-NAME-REQUESTED-WINDOWS) · *Violates:* [PRIN-FAILS-CLOSED](../principles.md#PRIN-FAILS-CLOSED)

*Applies to:* A running Windows container with an endpoint whose
`com.docker.network.endpoint.ifname` names a name N, where a container on
the same node with the same networks, whose endpoints request no name, has no
interface named N

The container has an interface on that network. That interface does not have the
name N.

*End of expectation NET-IFACE-WINDOWS-NAME-IGNORED*

<a id="NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT"></a>

**Expectation (contract) NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT**: A connect with MacAddress is refused where the driver does not accept it

*Observed from:* api · *Depends on:* none · *Platforms:* linux

*Refines:* [PRIN-FAILS-CLOSED](../principles.md#PRIN-FAILS-CLOSED) · *Exact form:* [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Assumes:* [NET-DRVPROP-ENDPOINT-MAC](#NET-DRVPROP-ENDPOINT-MAC) · *Concerned by:* [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500)

*Applies to:* A network of a driver that [*NET-DRVPROP-ENDPOINT-MAC*](#NET-DRVPROP-ENDPOINT-MAC) lists as
one that does not accept an endpoint MAC address, such as `ipvlan`, and a
running container that is not attached to that network

`POST /networks/{id}/connect` to that network, for the container, with
`MacAddress` set to a unicast MAC address, `00:00:00:00:00:00`
included, at API version 1.54 or later, responds with a 4xx or 5xx status.
`GET /networks/{id}` then does not list the container.

*End of expectation NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT*

<a id="network-common-the-macvlan-driver"></a>

## The macvlan driver

<a id="network-common-default-gateway"></a>

## Default gateway

This section covers which endpoint gives a container its default route, for every
network driver.

<a id="network-common-file-etc-hosts"></a>

## `/etc/hosts`

This section covers the lines that the daemon writes to a container's
`/etc/hosts`: the lines for the container's own addresses and names, the lines for
the loopback addresses, and the lines for the entries of
`HostConfig.ExtraHosts`.

<a id="network-common-driver-properties"></a>

## Driver properties

This section holds the expectations that list which built-in drivers have each driver
property. It also holds [*NET-DRVPROP-PUBLISHED-PORT*](#NET-DRVPROP-PUBLISHED-PORT) and the defects that narrow
it. The networks of the `overlay` driver are Swarm objects.
[Driver properties](../swarm/network/network-common.md#swarm-network-network-common-driver-properties) in
[Common networking surface area in a Swarm](../swarm/network/network-common.md) lists the driver properties of `overlay`.

<a id="NET-DRVPROP-ADDS-INTERFACE"></a>

**Expectation (detector) NET-DRVPROP-ADDS-INTERFACE**: Every built-in driver but host and null adds an interface

*Observed from:* ctr · *Depends on:* os-linux, os-windows · *Platforms:* linux, windows

*Requires:* [BR-HOST-NETNS-VETH-BRIDGE](bridge-networking.md#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](#NET-HOST-MACVLAN), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Assumed by:* [NET-IFACE-NAME-KERNEL-REWRITE](#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-REQUESTED-WINDOWS](#NET-IFACE-NAME-REQUESTED-WINDOWS), [NET-IFACE-WINDOWS-NAME-IGNORED](#NET-IFACE-WINDOWS-NAME-IGNORED) · *Rationale:* Driver properties decide a container's interfaces and its MAC requests ([RAT-NET-DRIVER-PROPERTY-SETS](#RAT-NET-DRIVER-PROPERTY-SETS))

A container on a network of one of these drivers has an interface on the network:

- `bridge`
- `macvlan`
- `ipvlan`
- Windows: `nat`, `transparent`, `l2bridge`,
  `internal`, `private`
- Windows, on a node where `POST /networks/create` for a network of the
  driver responds 201: `l2tunnel`, `ics`

A container on a network of one of these drivers does not have an interface on the
network:

- `host`
- `null` (the `none` network)

*End of expectation NET-DRVPROP-ADDS-INTERFACE*

<a id="NET-DRVPROP-ENDPOINT-MAC"></a>

**Expectation (detector) NET-DRVPROP-ENDPOINT-MAC**: Built-in drivers that add an interface accept an endpoint MAC address, except ipvlan

*Observed from:* api, ctr · *Depends on:* os-linux, os-windows · *Platforms:* linux, windows

*Requires:* [BR-HOST-NETNS-VETH-BRIDGE](bridge-networking.md#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](#NET-HOST-MACVLAN), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Assumed by:* [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](../swarm/network/network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC) · *Rationale:* Driver properties decide a container's interfaces and its MAC requests ([RAT-NET-DRIVER-PROPERTY-SETS](#RAT-NET-DRIVER-PROPERTY-SETS))

In this expectation, a MAC attempt on a network of a driver is either of these,
where the container's endpoint on the network sets `MacAddress` to a
unicast MAC address other than `00:00:00:00:00:00` that no other interface on the
network has:

- `POST /containers/create` for a container on the network, at API version
  1.44 or later, and then the first `POST /containers/{id}/start` for that
  container
- `POST /networks/{id}/connect` to the network for a running container, at
  API version 1.54 or later

A create at an API version before 1.44, and a connect at an API version before 1.54,
are not MAC attempts. A driver accepts an endpoint MAC address when, for each MAC
attempt on a network of the driver, each request of the attempt succeeds and the
container's interface on the network then has that MAC address. A driver does not
accept an endpoint MAC address when, for each MAC attempt on a network of the
driver, a request of the attempt responds with a 4xx or 5xx status.

These drivers accept an endpoint MAC address:

- Linux: `bridge`, `macvlan`
- Windows: `nat`, `transparent`, `l2bridge`,
  `internal`, `private`
- Windows, on a node where `POST /networks/create` for a network of the
  driver responds 201: `l2tunnel`, `ics`

These drivers do not accept an endpoint MAC address:

- `ipvlan`

For these drivers, the property does not apply, because they add no interface:

- `host`
- `null` (the `none` network)

*End of expectation NET-DRVPROP-ENDPOINT-MAC*

<a id="NET-DRVPROP-PUBLISHED-PORT"></a>

**Expectation (contract) NET-DRVPROP-PUBLISHED-PORT**: A container's attach publishes its port or is refused

*Observed from:* api, client · *Depends on:* os-linux, os-windows · *Platforms:* linux, windows

*Refines:* [PRIN-FAILS-CLOSED](../principles.md#PRIN-FAILS-CLOSED) · *Requires:* [BR-HOST-NETNS-VETH-BRIDGE](bridge-networking.md#BR-HOST-NETNS-VETH-BRIDGE), [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](#NET-HOST-MACVLAN), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](../swarm/network/swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Does not cover:* A connect to a macvlan or ipvlan network ignores the container's published ports ([NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED)), A create in the host network mode discards the container's published ports ([NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE)), A container in the none network mode starts with its published ports ignored ([NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE)), A start on a macvlan or ipvlan network ignores the container's published ports ([NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED))

*Applies to:* A host port P that no other container and no process of the node uses,
and, for the connect, a running container for which `GET /containers/{id}/json` reports an empty `NetworkSettings.Networks`, whose
`HostConfig.PortBindings` maps a port of the container, on which a
process of the container listens, to P

In each of these cases, one of its requests responds with a 4xx or 5xx status, or,
once its last request has responded with a success status, P answers at the node's
address:

- on a Linux node, `POST /containers/create` with a
  `HostConfig.NetworkMode` that refers to a network of a built-in driver
  or a network mode, and with a `HostConfig.PortBindings` that maps a
  port of the container, on which the container's command listens once the container
  runs, to P, followed by `POST /containers/{id}/start` for the container
  that the create creates
- on a Windows node, the same two requests, where
  `HostConfig.NetworkMode` refers to a network of the `nat`
  driver
- on a Linux node, `POST /networks/{id}/connect` to a network of the
  `bridge`, `macvlan` or `ipvlan` driver, for the running
  container

*End of expectation NET-DRVPROP-PUBLISHED-PORT*

<a id="NET-DRVPROP-PUBLISHED-PORT-START-IGNORED"></a>

**Expectation (defect) NET-DRVPROP-PUBLISHED-PORT-START-IGNORED**: A start on a macvlan or ipvlan network ignores the container's published ports

*Observed from:* api, client · *Depends on:* os-linux · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](#NET-HOST-MACVLAN), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Narrows:* [NET-DRVPROP-PUBLISHED-PORT](#NET-DRVPROP-PUBLISHED-PORT) · *Violates:* [PRIN-FAILS-CLOSED](../principles.md#PRIN-FAILS-CLOSED), [PRIN-USER-INFORMED](../principles.md#PRIN-USER-INFORMED)

*Applies to:* A macvlan or ipvlan network, and a created or stopped container whose
`HostConfig.NetworkMode` names that network, for which `GET /containers/{id}/json` reports only that network in
`NetworkSettings.Networks`, and whose
`HostConfig.PortBindings` maps a port of the container, on which the
container's command listens once the container runs, to a host port that no other
container and no process of the node uses

`POST /containers/{id}/start` for the container responds 204. The published
port then does not answer at any address of the node. `GET /containers/{id}/json` then reports an empty `NetworkSettings.Ports`.

*End of expectation NET-DRVPROP-PUBLISHED-PORT-START-IGNORED*

<a id="NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED"></a>

**Expectation (defect) NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED**: A connect to a macvlan or ipvlan network ignores the container's published ports

*Observed from:* api, client · *Depends on:* os-linux · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](#NET-HOST-MACVLAN), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Narrows:* [NET-DRVPROP-PUBLISHED-PORT](#NET-DRVPROP-PUBLISHED-PORT) · *Violates:* [PRIN-FAILS-CLOSED](../principles.md#PRIN-FAILS-CLOSED), [PRIN-USER-INFORMED](../principles.md#PRIN-USER-INFORMED)

*Applies to:* A macvlan or ipvlan network, and a running container for which
`GET /containers/{id}/json` reports an empty
`NetworkSettings.Networks` and whose `HostConfig.PortBindings`
maps a port of the container, on which a process of the container listens, to a host
port that no other container and no process of the node uses

`POST /networks/{id}/connect` to the network, for the container, responds
200. The published port then does not answer at any address of the node.

*End of expectation NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED*

<a id="NET-DRVPROP-PUBLISHED-PORT-HOST-MODE"></a>

**Expectation (defect) NET-DRVPROP-PUBLISHED-PORT-HOST-MODE**: A create in the host network mode discards the container's published ports

*Observed from:* api, client · *Depends on:* os-linux · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Narrows:* [NET-DRVPROP-PUBLISHED-PORT](#NET-DRVPROP-PUBLISHED-PORT) · *Violates:* [PRIN-FAILS-CLOSED](../principles.md#PRIN-FAILS-CLOSED)

*Applies to:* A Linux node, and a host port P that no container and no process of
the node uses

`POST /containers/create` with `HostConfig.NetworkMode` `host`,
not an ID of the `host` network, and with a
`HostConfig.PortBindings` that maps a port of the container other than P,
on which the container's command listens once the container runs, to P, responds
201. That response has a `Warnings` entry `Published ports are discarded when using host network mode`. After `POST /containers/{id}/start`
for the container responds 204, P does not answer at any address of the node.

*End of expectation NET-DRVPROP-PUBLISHED-PORT-HOST-MODE*

<a id="NET-DRVPROP-PUBLISHED-PORT-NONE-MODE"></a>

**Expectation (defect) NET-DRVPROP-PUBLISHED-PORT-NONE-MODE**: A container in the none network mode starts with its published ports ignored

*Observed from:* api, client · *Depends on:* os-linux · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Narrows:* [NET-DRVPROP-PUBLISHED-PORT](#NET-DRVPROP-PUBLISHED-PORT) · *Violates:* [PRIN-FAILS-CLOSED](../principles.md#PRIN-FAILS-CLOSED), [PRIN-USER-INFORMED](../principles.md#PRIN-USER-INFORMED)

*Applies to:* A Linux node, and a created or stopped container whose
`HostConfig.NetworkMode` is `none`, the full ID of the `none`
network, or a prefix of that ID that is neither the name of a network nor a prefix
of another network's ID, and whose `HostConfig.PortBindings` maps a port
of the container, on which the container's command listens once the container runs,
to a host port that no other container and no process of the node uses

`POST /containers/{id}/start` for the container responds 204. The published
port then does not answer at any address of the node. `GET /containers/{id}/json` then reports an empty `NetworkSettings.Ports`.

*End of expectation NET-DRVPROP-PUBLISHED-PORT-NONE-MODE*

<a id="network-common-daemon-restart"></a>

## Daemon restart

<a id="NET-RESTART-LIVE-RESTORE-PORTS"></a>

**Expectation (contract) NET-RESTART-LIVE-RESTORE-PORTS**: With live-restore, a container keeps its addresses and published ports across a restart

*Observed from:* api, client · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [REQ-NET-LIVE-RESTORE](#REQ-NET-LIVE-RESTORE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Concerned by:* [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED)

*Applies to:* A daemon with `live-restore` true,
`userland-proxy` true and the iptables backend, and a running container
on one or more bridge networks whose `HostConfig.PortBindings` has a
binding for a port of the container, on which a process of the container listens,
whatever `HostPort` the binding gives, an empty one or a range of ports
included

The daemon is stopped with `SIGTERM` or killed with `SIGKILL`, and
starts again. `GET /containers/{id}/json` then reports for the container, on
each of its bridge networks, the addresses that it reported for the container before
the stop or the kill. For each binding that `GET /containers/{id}/json`
reported for a published port of the container in `NetworkSettings.Ports`
before the stop or the kill, the port then answers at the binding's
`HostPort`, at the addresses that the binding's `HostIp`
selects:

- each IPv4 address of the node, where the binding's `HostIp` is
  `0.0.0.0`
- each IPv6 address of the node, where the binding's `HostIp` is `::`
- the binding's `HostIp`, where it is another address

*End of expectation NET-RESTART-LIVE-RESTORE-PORTS*

<a id="NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED"></a>

**Expectation (defect) NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED**: Where a live-restored container's bridge is replaced, the API still reports its ports

*Observed from:* api, client · *Depends on:* os-linux · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN) · *Concerns:* [NET-RESTART-LIVE-RESTORE-PORTS](#NET-RESTART-LIVE-RESTORE-PORTS) · *Violates:* [PRIN-USER-INFORMED](../principles.md#PRIN-USER-INFORMED)

*Applies to:* A daemon with `live-restore` true,
`userland-proxy` true and the iptables backend, that was killed with
`SIGKILL` while a container ran on a user-defined bridge network N and on no
other network. The container's `HostConfig.PortBindings` maps a port of
the container, on which a process of the container listens, to a host port P. While
the daemon is down, N's bridge is replaced by an interface that is not a bridge and
that has the name of N's bridge.

The daemon starts again. `GET /networks` then lists N. `GET /containers/{id}/json` then reports the container's endpoint on N
([Networks and interfaces](README.md#network-readme-networks-and-interfaces) in [Networking behavior specifications](README.md)), and a binding of P
in `NetworkSettings.Ports`. The container receives no traffic to P at any
address of the node.

*End of expectation NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED*

<a id="NET-RESTART-BRIDGE-NETWORK-KEPT"></a>

**Expectation (contract) NET-RESTART-BRIDGE-NETWORK-KEPT**: A user-defined bridge network keeps its ID across a restart

*Observed from:* api · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-NET-INSPECT-CONFIGURATION](#REQ-NET-INSPECT-CONFIGURATION) · *Requires:* [BR-HOST-NO-FORWARD-DROP](bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](../swarm/network/swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](../swarm/network/swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](../swarm/network/swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](../swarm/network/swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](../swarm/network/swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](../swarm/network/swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](../swarm/network/swarm-networking.md#SWARM-HOST-VXLAN)

*Applies to:* A user-defined bridge network that is not Swarm-scoped
([Drivers and scopes](README.md#network-readme-drivers-and-scopes) in [Networking behavior specifications](README.md))

The daemon is stopped with `SIGTERM` or killed with `SIGKILL`, and
starts again, whether `live-restore` is true or false. `GET /networks/{id}` with the network's ID then responds 200, and reports the
`Name` and the `Driver` that it reported before the stop or
the kill.

*End of expectation NET-RESTART-BRIDGE-NETWORK-KEPT*
