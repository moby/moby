<!-- Code generated from src/swarm/network/swarm-networking.rst by "make md". DO NOT EDIT. -->

# Swarm networking surface area

Scope: Swarm networking: the cluster settings that change its verdicts, the node addresses
of init and join, Swarm-scoped networks, the overlay network driver's options and
networks, and the ingress network.

This document is not yet complete.

<a id="swarm-networking-requirements"></a>

## Requirements

<a id="REQ-SWARM-ATTACH-FAILURE-START"></a>

**Requirement REQ-SWARM-ATTACH-FAILURE-START**: A container whose network attachment fails does not start

*Source kind:* docs · *Source:* api/openapi.yaml: operation ContainerStart; https://docs.docker.com/engine/containers/run/#exit-status; https://docs.docker.com/engine/release-notes/23.0/#2303

*Refined by:* [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START)

When the daemon cannot attach a container to the container's network, both of these
hold:

- The start request is refused.
- docker run exits non-zero (125 for a daemon error).

*End of requirement REQ-SWARM-ATTACH-FAILURE-START*

<a id="REQ-SWARM-INGRESS-LEGACY-FORM"></a>

**Requirement REQ-SWARM-INGRESS-LEGACY-FORM**: An overlay named ingress with the internal label is the ingress network

*Source kind:* issue · *Source:* https://github.com/moby/swarmkit/pull/2028: the maintainers' request that the API definition of the flag say so; swarmkit api/specs.proto: NetworkSpec.Ingress

*Refined by:* [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE)

Ingress networks created before the Ingress flag existed have the name ingress and
the label com.docker.swarm.internal instead of the flag. Such a network is the
ingress network.

*End of requirement REQ-SWARM-INGRESS-LEGACY-FORM*

<a id="REQ-SWARM-INGRESS-REPLACEABLE"></a>

**Requirement REQ-SWARM-INGRESS-REPLACEABLE**: The ingress network can be deleted and created again with custom options

*Source kind:* docs · *Source:* https://docs.docker.com/engine/swarm/networking/#customize-ingress; https://docs.docker.com/reference/cli/docker/network/create/#ingress; https://github.com/moby/moby/pull/31714

*Refined by:* [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH)

Once no service publishes ports through the ingress network, an operator can delete
the ingress network and create it again with --ingress. The new ingress network can
have any name, and a custom subnet, gateway and driver options, such as its MTU or
encryption. While no ingress network exists, services cannot publish ports through
the routing mesh.

*End of requirement REQ-SWARM-INGRESS-REPLACEABLE*

<a id="REQ-SWARM-INGRESS-SINGLE"></a>

**Requirement REQ-SWARM-INGRESS-SINGLE**: A swarm has at most one ingress network

*Source kind:* docs · *Source:* https://docs.docker.com/engine/swarm/networking/#customize-ingress; https://docs.docker.com/reference/cli/docker/network/create/#ingress

*Refined by:* [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE) · *Violated by:* [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND)

At most one network that GET /networks on a manager lists with Ingress true exists
in a Swarm at a time. A request to create a second such network is refused.

*End of requirement REQ-SWARM-INGRESS-SINGLE*

<a id="REQ-SWARM-NETWORK-ATTACHABLE"></a>

**Requirement REQ-SWARM-NETWORK-ATTACHABLE**: Standalone containers attach only to attachable Swarm networks

*Source kind:* docs · *Source:* https://docs.docker.com/reference/cli/docker/network/create/; https://docs.docker.com/engine/network/drivers/overlay/#attach-a-container-to-an-overlay-network; https://docs.docker.com/reference/api/engine/version/v1.54/#tag/Network/operation/NetworkConnect

*Refined by:* [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI) · *Violated by:* [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)

By default a Swarm-scoped network accepts only Swarm services. A Swarm-scoped
network that is created with Attachable also accepts standalone containers through
docker run and docker network connect, on any node of the Swarm.

*End of requirement REQ-SWARM-NETWORK-ATTACHABLE*

<a id="REQ-SWARM-NETWORK-CONFIG-FROM"></a>

**Requirement REQ-SWARM-NETWORK-CONFIG-FROM**: A Swarm network of a local driver takes each node's config-only network

*Source kind:* docs · *Source:* https://docs.docker.com/reference/cli/docker/network/create/#swarm-networks-with-local-scope-drivers; https://docs.docker.com/reference/api/engine/version/v1.54/#tag/Network/operation/NetworkCreate

*Refined by:* [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER)

An operator can promote a network of a node-local driver to scope swarm, and
services can use that network. Each node takes its node-specific configuration, such
as the subnet, from its own config-only network with the name that --config-from
gives.

*End of requirement REQ-SWARM-NETWORK-CONFIG-FROM*

<a id="REQ-SWARM-SERVICE-HOST-NETWORK"></a>

**Requirement REQ-SWARM-SERVICE-HOST-NETWORK**: A Swarm service can use the host network

*Source kind:* docs · *Source:* https://docs.docker.com/engine/network/drivers/host/

*Refined by:* [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

A Swarm service can use the host network, by passing --network host to docker
service create. The service's containers then send data using the host network of
the daemon and the ports of that host network.

*End of requirement REQ-SWARM-SERVICE-HOST-NETWORK*

<a id="REQ-SWARM-NETWORK-SCOPE-VISIBLE"></a>

**Requirement REQ-SWARM-NETWORK-SCOPE-VISIBLE**: Every manager lists a Swarm network with scope swarm

*Source kind:* docs · *Source:* https://docs.docker.com/engine/swarm/services/#connect-the-service-to-an-overlay-network; https://docs.docker.com/engine/swarm/networking/#create-an-overlay-network; https://docs.docker.com/reference/api/engine/version/v1.54/#tag/Network/operation/NetworkInspect; https://docs.docker.com/reference/api/engine/version-history/#v129-api-changes

*Refined by:* [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT) · *Violated by:* [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE)

After an overlay network is created in swarm mode, all manager nodes have access to
it. After an overlay network is created in swarm mode, network ls and network
inspect on any manager node report the network with its driver and the scope swarm.
After an overlay network is created in swarm mode, a worker node reports the
network, with its driver and the scope swarm, only while the worker node has a local
attachment to the network. The scope parameter of the network list and inspect
requests selects networks by scope.

*End of requirement REQ-SWARM-NETWORK-SCOPE-VISIBLE*

<a id="REQ-SWARM-NETWORK-STATIC-ADDRESS"></a>

**Requirement REQ-SWARM-NETWORK-STATIC-ADDRESS**: A static address that is not available makes the container fail to start

*Source kind:* docs · *Source:* https://docs.docker.com/reference/cli/docker/network/connect/#ip; https://docs.docker.com/reference/cli/docker/network/connect/#network-implications-of-stopping-pausing-or-restarting-containers

*Refined by:* [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE) · *Violated by:* [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED)

A container's requested IP address on a network is applied when the container
starts. If that address is no longer available when the container starts, the
container fails to start. An address from outside the IPRange of the network's
subnet is not given to a container that does not request that address while its
holder is off the network.

*End of requirement REQ-SWARM-NETWORK-STATIC-ADDRESS*

<a id="REQ-SWARM-NETWORK-SUBNET-CONFIG"></a>

**Requirement REQ-SWARM-NETWORK-SUBNET-CONFIG**: An overlay network uses the subnet, gateway and IP range it is given

*Source kind:* docs · *Source:* https://docs.docker.com/engine/swarm/networking/#configure-the-subnet-and-gateway; https://docs.docker.com/reference/cli/docker/network/create/

*Refined by:* [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE)

An overlay network can be created with its own subnets, gateways and IP ranges in
place of a subnet that the Swarm allocates. Each address that the network allocates
in a subnet with an IP range, such as a container address, is then inside that
subnet's IP range. A subnet without an IP range allocates from the whole subnet.

*End of requirement REQ-SWARM-NETWORK-SUBNET-CONFIG*

<a id="REQ-SWARM-NETWORK-WORKER-ON-DEMAND"></a>

**Requirement REQ-SWARM-NETWORK-WORKER-ON-DEMAND**: A Swarm network is extended to a worker that uses it

*Source kind:* docs · *Source:* https://docs.docker.com/engine/swarm/services/#connect-the-service-to-an-overlay-network; https://docs.docker.com/engine/network/drivers/overlay/#use-an-overlay-network-for-standalone-containers

*Refined by:* [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER)

A Swarm network is extended to a worker when a service task or an attached container
on that worker needs it.

*End of requirement REQ-SWARM-NETWORK-WORKER-ON-DEMAND*

<a id="swarm-networking-rationales"></a>

## Rationales

<a id="RAT-SWARM-WORKER-HOLDS-WHAT-IT-USES"></a>

**Rationale RAT-SWARM-WORKER-HOLDS-WHAT-IT-USES**: A worker is given only the cluster state that its own workloads use

*Rationale of:* [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER)

The managers hold the cluster object and every Swarm-scoped network. A worker has no
access to their store. A worker holds a network when a task or an attached
standalone container on that worker uses that network
([*REQ-SWARM-NETWORK-WORKER-ON-DEMAND*](#REQ-SWARM-NETWORK-WORKER-ON-DEMAND)). A worker also holds an ingress network
created with `Ingress` set, through the local attachment that every node
has to it ([Terms of a Swarm](README.md#swarm-network-readme-terms-of-a-swarm) in [Swarm networking behavior specifications](README.md)). A worker
holds no other network and not the cluster object. What a worker's API reports
follows from what the worker holds. A worker that starts to report
`Swarm.Cluster` has been given more of the cluster's state than before.
So has a worker that starts to report a network other than these. How much of that
state reaches the workers is a design decision about the cluster. That amount should
not change as a side effect.

*End of rationale RAT-SWARM-WORKER-HOLDS-WHAT-IT-USES*

<a id="swarm-networking-host-requirements"></a>

## Host requirements

<a id="swarm-networking-kernel-facilities"></a>

### Kernel facilities

<a id="SWARM-HOST-XFRM"></a>

**Host requirement SWARM-HOST-XFRM**: XFRM with ESP in transport mode and rfc4106(gcm(aes))

*Platforms:* linux · *When:* swarm · *Kind:* os · *Kernel options:* `XFRM`, `XFRM_USER`, `XFRM_ALGO`, `INET_ESP`, `CRYPTO_AES`, `CRYPTO_GCM`, `CRYPTO_SEQIV`, `INET_XFRM_MODE_TRANSPORT`, `INET6_ESP`, `INET6_XFRM_MODE_TRANSPORT` · *Tags:* encrypted

*Pinned by:* [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500) · *Required by:* [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI)

*Facility:* XFRM, with ESP in transport mode for the IP version of the node's
data-path address, and the AEAD algorithm `rfc4106(gcm(aes))` with a 64-bit ICV

*Needed when:* The node is in a Swarm. An expectation links it when a case of the expectation has an
encrypted overlay network.

*Kernel options:* `XFRM`, `XFRM_USER`, `XFRM_ALGO`,
`CRYPTO_AES`, `CRYPTO_GCM`, `CRYPTO_SEQIV`. On a node
whose data-path address is an IPv4 address, also `INET_ESP`, and, before
Linux 5.2, `INET_XFRM_MODE_TRANSPORT`. On a node whose data-path address is
an IPv6 address, also `INET6_ESP`, and, before Linux 5.2,
`INET6_XFRM_MODE_TRANSPORT`.

*End of host requirement SWARM-HOST-XFRM*

<a id="SWARM-HOST-VXLAN"></a>

**Host requirement SWARM-HOST-VXLAN**: VXLAN devices

*Platforms:* linux · *When:* swarm · *Kind:* os · *Kernel options:* `VXLAN`

*Required by:* [BR-CLEAN-STATE-LOST](../../network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](../../network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](../../network/bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](../../network/container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](../../network/container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](../../network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](../../network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](../../network/network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](../../network/network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-RESTART-BRIDGE-NETWORK-KEPT](../../network/network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Needed when:* The node is in a Swarm.

*End of host requirement SWARM-HOST-VXLAN*

<a id="needextend-swarm-network-swarm-networking-0"></a>

<a id="SWARM-HOST-NETNS-VETH-BRIDGE"></a>

**Host requirement SWARM-HOST-NETNS-VETH-BRIDGE**: Network namespaces, veth pairs and Linux bridges

*Platforms:* linux · *When:* swarm · *Kind:* os · *Kernel options:* `NET_NS`, `VETH`, `BRIDGE`

*Required by:* [BR-CLEAN-STATE-LOST](../../network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](../../network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](../../network/bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](../../network/container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](../../network/container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](../../network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](../../network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](../../network/network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](../../network/network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-RESTART-BRIDGE-NETWORK-KEPT](../../network/network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Needed when:* The node is in a Swarm.

*End of host requirement SWARM-HOST-NETNS-VETH-BRIDGE*

<a id="needextend-swarm-network-swarm-networking-1"></a>

<a id="SWARM-HOST-BR-NETFILTER"></a>

**Host requirement SWARM-HOST-BR-NETFILTER**: Netfilter hooks for bridged traffic

*Platforms:* linux · *When:* iptables, swarm · *Kind:* os · *Kernel options:* `BRIDGE_NETFILTER`

*Pinned by:* [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START) · *Required by:* [BR-CLEAN-STATE-LOST](../../network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](../../network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](../../network/bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](../../network/container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](../../network/container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](../../network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](../../network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](../../network/network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](../../network/network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-RESTART-BRIDGE-NETWORK-KEPT](../../network/network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Facility:* Netfilter hooks for bridged traffic (`br_netfilter`)

*Needed when:* The daemon option `iptables` is true and the node is in a Swarm.

Without the facility, the daemon cannot set up the `docker_gwbridge`
network where `net.ipv4.ip_forward` is 1 when the daemon sets up that
network. That holds whether the daemon or the host set that value. That holds when
the daemon creates the network, and when the daemon restores a
`docker_gwbridge` network that exists. A task or a container then does not
start on the node when both of these hold for its networks:

- At least one of its networks is a network of the `overlay` driver, and is
  not `internal`.
- Each of its networks that is not `internal` is a network of the
  `overlay` driver.

An example is a task whose only network is an overlay network that is not
`internal`. A task or a container whose networks are all `internal` overlay
networks gets no endpoint on the `docker_gwbridge` network
([Default gateway](network-common.md#swarm-network-network-common-default-gateway) in [Common networking surface area in a Swarm](network-common.md)). This
requirement does not say whether a task or a container starts when it has a
non-internal network of the `overlay` driver, and also a non-internal
network of another driver. [Default gateway](network-common.md#swarm-network-network-common-default-gateway) in
[Common networking surface area in a Swarm](network-common.md) covers that case for a standalone container on an
`attachable` overlay network and a bridge network. This requirement also does not
say whether a task or a container starts where the node lost the facility after the
current start of the daemon, and the daemon created the `docker_gwbridge`
network, or set it up again, before the node lost the facility.

*End of host requirement SWARM-HOST-BR-NETFILTER*

<a id="needextend-swarm-network-swarm-networking-2"></a>

<a id="SWARM-HOST-NFTABLES-ROUTE-CHAINS"></a>

**Host requirement SWARM-HOST-NFTABLES-ROUTE-CHAINS**: nftables with route chains and secpath matching

*Platforms:* linux · *When:* nftables-backend, swarm · *Kind:* os · *Kernel options:* `NF_TABLES`, `NF_TABLES_IPV4`, `NF_TABLES_IPV6`, `XFRM`, `NFT_CHAIN_ROUTE_IPV4`, `NFT_CHAIN_ROUTE_IPV6`

*Required by:* [BR-CLEAN-STATE-LOST](../../network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](../../network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](../../network/bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](../../network/container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](../../network/container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](../../network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](../../network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](../../network/network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](../../network/network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-RESTART-BRIDGE-NETWORK-KEPT](../../network/network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Needed when:* The daemon option `firewall-backend` is `nftables` and the node is in a Swarm.

The overlay driver programs its table each time it sets up a subnet of one of its
networks. Without the facility, the overlay driver cannot program its table. The
setup of that subnet then fails. A task or a container that has an endpoint on that
network then does not start on the node.

*Kernel options:* `NF_TABLES`, `NF_TABLES_IPV4`,
`NF_TABLES_IPV6`, and `XFRM`, which the `meta secpath`
expression of the overlay driver's table needs, also on a node that has no encrypted
overlay network. Before Linux 5.2, also `NFT_CHAIN_ROUTE_IPV4` and
`NFT_CHAIN_ROUTE_IPV6`.

*End of host requirement SWARM-HOST-NFTABLES-ROUTE-CHAINS*

<a id="needextend-swarm-network-swarm-networking-3"></a>

<a id="swarm-networking-programs"></a>

### Programs

<a id="SWARM-HOST-IPTABLES-COMMAND"></a>

**Host requirement SWARM-HOST-IPTABLES-COMMAND**: iptables with the tables, targets and matches it needs

*Platforms:* linux · *When:* iptables-backend, swarm · *Kind:* program

*Required by:* [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI)

*Facility:* **iptables**, accepting the filter, mangle and nat tables, the
`MARK`, `DNAT`, `SNAT` and
`REDIRECT` targets, and the `ipvs`, `conntrack`, `mark`, `bpf`,
`policy`, `owner`, `tcp`, `udp` and `sctp` matches

*Needed when:* The daemon option `firewall-backend` is `iptables` and the node is in a Swarm. An expectation links it when a case of the expectation has traffic to
a VIP or to a port that a service publishes in ingress mode, or has an encrypted
overlay network.

*End of host requirement SWARM-HOST-IPTABLES-COMMAND*

<a id="SWARM-HOST-IP6TABLES-COMMAND"></a>

**Host requirement SWARM-HOST-IP6TABLES-COMMAND**: ip6tables with the tables, targets and matches it needs

*Platforms:* linux · *When:* iptables-backend, swarm · *Kind:* program · *Tags:* encrypted

*Required by:* [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI)

*Facility:* On a node whose data-path address is an IPv6 address,
**ip6tables**, accepting the filter and mangle tables, the `MARK`
target, and the `bpf`, `policy`, `owner`, `mark` and `udp` matches

*Needed when:* The daemon option `firewall-backend` is `iptables` and the node is in a Swarm. An expectation links it when a case of the expectation has an
encrypted overlay network.

*End of host requirement SWARM-HOST-IP6TABLES-COMMAND*

<a id="needextend-swarm-network-swarm-networking-4"></a>

<a id="SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND"></a>

**Host requirement SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND**: nft accepting the overlay driver's table

*Platforms:* linux · *When:* nftables-backend, swarm, nft-command · *Kind:* program

*Required by:* [BR-CLEAN-STATE-LOST](../../network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](../../network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](../../network/bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](../../network/container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](../../network/container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](../../network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](../../network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](../../network/network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](../../network/network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-RESTART-BRIDGE-NETWORK-KEPT](../../network/network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Facility:* **nft**, accepting sets declared with `typeof`, base chains of
type `route` on the `output` hook, and the `meta secpath` and `meta skuid`
expressions

*Needed when:* The daemon option `firewall-backend` is `nftables`, the node is in a Swarm and the daemon runs the **nft** command: its build does not [embed libnftables](../../../../project/PACKAGERS.md#embedded-nftables).

The overlay driver programs its table each time it sets up a subnet of one of its
networks. The setup of that subnet fails when the overlay driver cannot program its
table.

*End of host requirement SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND*

<a id="needextend-swarm-network-swarm-networking-5"></a>

<a id="SWARM-HOST-IPTABLES-KERNEL"></a>

**Host requirement SWARM-HOST-IPTABLES-KERNEL**: Kernel options for iptables

*Platforms:* linux · *When:* iptables-backend, swarm · *Kind:* os · *Kernel options:* `NETFILTER`, `NETFILTER_ADVANCED`, `NETFILTER_XTABLES`, `NF_CONNTRACK`, `NF_NAT`, `NETFILTER_XT_TARGET_MASQUERADE`, `NETFILTER_XT_MATCH_ADDRTYPE`, `NETFILTER_XT_MATCH_CONNTRACK`, `IP_NF_NAT`, `IP_NF_TARGET_MASQUERADE`

*Required by:* [BR-CLEAN-STATE-LOST](../../network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](../../network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](../../network/bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](../../network/container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](../../network/container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](../../network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](../../network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](../../network/network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](../../network/network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-RESTART-BRIDGE-NETWORK-KEPT](../../network/network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Needed when:* The daemon option `firewall-backend` is `iptables` and the node is in a Swarm.

Without the facility, a daemon with its default bridge network and the daemon option
`iptables` true does not start.

The kernel options that **iptables** needs, whichever implementation provides
it. *Kernel options:* `NETFILTER`, `NETFILTER_ADVANCED`,
`NETFILTER_XTABLES`, `NF_CONNTRACK`, `NF_NAT`,
`NETFILTER_XT_TARGET_MASQUERADE`, `NETFILTER_XT_MATCH_ADDRTYPE`,
`NETFILTER_XT_MATCH_CONNTRACK`. Before Linux 5.2, `IP_NF_NAT` and
`IP_NF_TARGET_MASQUERADE` in place of
`NETFILTER_XT_TARGET_MASQUERADE`.

*End of host requirement SWARM-HOST-IPTABLES-KERNEL*

<a id="needextend-swarm-network-swarm-networking-6"></a>

<a id="SWARM-HOST-IPTABLES-LEGACY-KERNEL"></a>

**Host requirement SWARM-HOST-IPTABLES-LEGACY-KERNEL**: Kernel options for iptables from iptables-legacy

*Platforms:* linux · *When:* iptables-backend, iptables-legacy, swarm · *Kind:* os · *Kernel options:* `IP_NF_IPTABLES`, `IP_NF_FILTER`, `IP_NF_NAT`, `IP_NF_RAW`, `IP_NF_IPTABLES_LEGACY`, `NETFILTER_XTABLES_LEGACY`

*Required by:* [BR-CLEAN-STATE-LOST](../../network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](../../network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](../../network/bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](../../network/container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](../../network/container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](../../network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](../../network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](../../network/network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](../../network/network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-RESTART-BRIDGE-NETWORK-KEPT](../../network/network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Needed when:* The daemon option `firewall-backend` is `iptables`, the program, `iptables` or `ip6tables`, that the requirement is about and that the daemon runs is the legacy implementation and the node is in a Swarm.

Without a kernel option of this requirement other than `IP_NF_RAW`, a
daemon with the daemon option `iptables` true does not start. A daemon
with `iptables` false starts without the facility. The daemon adds the
iptables rules of each of these items whatever the value of `iptables`.
Each of these items fails on the node where the item needs a rule that a missing
kernel option of this requirement provides:

- a task of a service that publishes a port in ingress mode
- the setup of a subnet of an encrypted overlay network, and with it the start of a
  task or a container that has an endpoint on that network
- the load balancing of traffic to a VIP or to a port that a service publishes in
  ingress mode

For a failure of that load balancing, the node logs an error that contains
`Failed to add firewall mark rule`. None of these items needs a rule of the raw
table, which `IP_NF_RAW` provides.

A daemon with `iptables` true that lacks only `IP_NF_RAW`
starts. It then cannot add the rule of the raw table that it adds for each endpoint
with an IPv4 address on a bridge network that is not `internal` and whose gateway
mode for IPv4 is `nat` or not set, where the daemon option
`allow-direct-routing` is false. The node's gateway network is such a
network. A task or a container that has such an endpoint does not start on the node.

The kernel options that **iptables** needs when iptables-legacy provides it.
*Kernel options:* `IP_NF_IPTABLES`, `IP_NF_FILTER`,
`IP_NF_NAT`, `IP_NF_RAW`. `IP_NF_IPTABLES_LEGACY` from
Linux 6.9, and `NETFILTER_XTABLES_LEGACY` from Linux 6.17.

*End of host requirement SWARM-HOST-IPTABLES-LEGACY-KERNEL*

<a id="needextend-swarm-network-swarm-networking-7"></a>

<a id="SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL"></a>

**Host requirement SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL**: The mangle table from iptables-legacy

*Platforms:* linux · *When:* iptables-backend, iptables-legacy, swarm · *Kind:* os · *Kernel options:* `IP_NF_MANGLE`, `NETFILTER_XT_MARK`

*Required by:* [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI)

*Facility:* The mangle table and the `MARK` target of
**iptables** when iptables-legacy provides it

*Needed when:* The daemon option `firewall-backend` is `iptables`, the program, `iptables` or `ip6tables`, that the requirement is about and that the daemon runs is the legacy implementation and the node is in a Swarm. An expectation links it when a case of the expectation has traffic to
a VIP or to a port that a service publishes in ingress mode, or has an encrypted
overlay network. Without the facility, the setup of a subnet of an encrypted overlay
network on the node fails. A task or a container that has an endpoint on that
network then does not start on the node. For a VIP or a port that a service
publishes in ingress mode, the node logs an error that contains `Failed to add firewall mark rule`. The node then does not load-balance the traffic to that VIP or
port.

*Kernel options:* `IP_NF_MANGLE`, `NETFILTER_XT_MARK`

*End of host requirement SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL*

<a id="SWARM-HOST-IPTABLES-NFT-KERNEL"></a>

**Host requirement SWARM-HOST-IPTABLES-NFT-KERNEL**: Kernel options for iptables from iptables-nft

*Platforms:* linux · *When:* iptables-backend, iptables-nft, swarm · *Kind:* os · *Kernel options:* `NF_TABLES`, `NF_TABLES_IPV4`, `NFT_COMPAT`, `NFT_NAT`, `NFT_CHAIN_NAT_IPV4`, `NETFILTER_XT_MARK`

*Required by:* [BR-CLEAN-STATE-LOST](../../network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](../../network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](../../network/bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](../../network/container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](../../network/container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](../../network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](../../network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](../../network/network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](../../network/network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-RESTART-BRIDGE-NETWORK-KEPT](../../network/network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Needed when:* The daemon option `firewall-backend` is `iptables`, the program, `iptables` or `ip6tables`, that the requirement is about and that the daemon runs is the nftables-based implementation and the node is in a Swarm.

Without the facility, a daemon with the daemon option `iptables` true
does not start. A daemon with `iptables` false starts without the
facility. The daemon adds the iptables rules of each of these items whatever the
value of `iptables`. Each of these items fails on the node where the
item needs a rule that a missing kernel option of this requirement provides:

- a task of a service that publishes a port in ingress mode
- the setup of a subnet of an encrypted overlay network, and with it the start of a
  task or a container that has an endpoint on that network
- the load balancing of traffic to a VIP or to a port that a service publishes in
  ingress mode

For a failure of that load balancing, the node logs an error that contains
`Failed to add firewall mark rule`.

The kernel options that **iptables** needs when iptables-nft provides it.
*Kernel options:* `NF_TABLES`, `NF_TABLES_IPV4`,
`NFT_COMPAT`, `NFT_NAT`, `NETFILTER_XT_MARK`. Before
Linux 5.1, `NFT_CHAIN_NAT_IPV4` in place of `NFT_NAT`.

*End of host requirement SWARM-HOST-IPTABLES-NFT-KERNEL*

<a id="needextend-swarm-network-swarm-networking-8"></a>

<a id="SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL"></a>

**Host requirement SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL**: The mangle OUTPUT chain from iptables-nft

*Platforms:* linux · *When:* iptables-backend, iptables-nft, swarm · *Kind:* os · *Kernel options:* `NFT_CHAIN_ROUTE_IPV4` · *Tags:* encrypted

*Required by:* [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI)

*Facility:* The `OUTPUT` chain of the mangle table of **iptables**
when iptables-nft provides it

*Needed when:* The daemon option `firewall-backend` is `iptables`, the program, `iptables` or `ip6tables`, that the requirement is about and that the daemon runs is the nftables-based implementation and the node is in a Swarm. An expectation links it when a case of the expectation has an
encrypted overlay network. Without the facility, the setup of a subnet of an
encrypted overlay network on the node fails. A task or a container that has an
endpoint on that network then does not start on the node.

*Kernel options:* Before Linux 5.2, `NFT_CHAIN_ROUTE_IPV4`

*End of host requirement SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL*

<a id="SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL"></a>

**Host requirement SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL**: The iptables bpf, policy, owner and mark extensions

*Platforms:* linux · *When:* iptables-backend, swarm · *Kind:* os · *Kernel options:* `NETFILTER_XT_MATCH_BPF`, `NETFILTER_XT_MATCH_POLICY`, `NETFILTER_XT_MATCH_OWNER`, `NETFILTER_XT_MARK` · *Tags:* encrypted

*Required by:* [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI)

*Facility:* The `bpf`, `policy`, `owner` and `mark` matches and the
`MARK` target of **iptables**, and, on a node whose data-path
address is an IPv6 address, of **ip6tables**

*Needed when:* The daemon option `firewall-backend` is `iptables` and the node is in a Swarm. An expectation links it when a case of the expectation has an
encrypted overlay network. Without the facility, the setup of a subnet of an
encrypted overlay network on the node fails. A task or a container that has an
endpoint on that network then does not start on the node.

*Kernel options:* `NETFILTER_XT_MATCH_BPF`,
`NETFILTER_XT_MATCH_POLICY`, `NETFILTER_XT_MATCH_OWNER`,
`NETFILTER_XT_MARK`

*End of host requirement SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL*

<a id="SWARM-HOST-IP6TABLES-LEGACY-KERNEL"></a>

**Host requirement SWARM-HOST-IP6TABLES-LEGACY-KERNEL**: The filter and mangle tables of ip6tables from iptables-legacy

*Platforms:* linux · *When:* iptables-backend, iptables-legacy, swarm · *Kind:* os · *Kernel options:* `IP6_NF_IPTABLES`, `IP6_NF_FILTER`, `IP6_NF_MANGLE`, `IP6_NF_IPTABLES_LEGACY` · *Tags:* encrypted

*Required by:* [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI)

*Facility:* On a node whose data-path address is an IPv6 address, the filter and
mangle tables of **ip6tables** when iptables-legacy provides it

*Needed when:* The daemon option `firewall-backend` is `iptables`, the program, `iptables` or `ip6tables`, that the requirement is about and that the daemon runs is the legacy implementation and the node is in a Swarm. An expectation links it when a case of the expectation has an
encrypted overlay network. Without the facility, the setup of a subnet of an
encrypted overlay network on the node fails. A task or a container that has an
endpoint on that network then does not start on the node.

*Kernel options:* `IP6_NF_IPTABLES`, `IP6_NF_FILTER` and
`IP6_NF_MANGLE`, and, from Linux 6.9, `IP6_NF_IPTABLES_LEGACY`.

*End of host requirement SWARM-HOST-IP6TABLES-LEGACY-KERNEL*

<a id="needextend-swarm-network-swarm-networking-9"></a>

<a id="SWARM-HOST-IP6TABLES-NFT-KERNEL"></a>

**Host requirement SWARM-HOST-IP6TABLES-NFT-KERNEL**: The filter table and mangle OUTPUT chain of ip6tables from iptables-nft

*Platforms:* linux · *When:* iptables-backend, iptables-nft, swarm · *Kind:* os · *Kernel options:* `NF_TABLES_IPV6`, `NFT_CHAIN_ROUTE_IPV6` · *Tags:* encrypted

*Required by:* [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI)

*Facility:* On a node whose data-path address is an IPv6 address, the filter table
and the `OUTPUT` chain of the mangle table of **ip6tables** when
iptables-nft provides it

*Needed when:* The daemon option `firewall-backend` is `iptables`, the program, `iptables` or `ip6tables`, that the requirement is about and that the daemon runs is the nftables-based implementation and the node is in a Swarm. An expectation links it when a case of the expectation has an
encrypted overlay network. Without the facility, the setup of a subnet of an
encrypted overlay network on the node fails. A task or a container that has an
endpoint on that network then does not start on the node.

*Kernel options:* `NF_TABLES_IPV6`, and, before Linux 5.2,
`NFT_CHAIN_ROUTE_IPV6`.

*End of host requirement SWARM-HOST-IP6TABLES-NFT-KERNEL*

<a id="needextend-swarm-network-swarm-networking-10"></a>

<a id="swarm-networking-windows-facilities"></a>

### Windows facilities

<a id="SWARM-HOST-HNS-OVERLAY"></a>

**Host requirement SWARM-HOST-HNS-OVERLAY**: Host Networking Service overlay networks with VSID policies

*Platforms:* windows · *When:* swarm · *Kind:* os

*Required by:* [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-IFACE-NAME-REQUESTED-WINDOWS](../../network/network-common.md#NET-IFACE-NAME-REQUESTED-WINDOWS), [NET-IFACE-WINDOWS-NAME-IGNORED](../../network/network-common.md#NET-IFACE-WINDOWS-NAME-IGNORED), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT)

*Needed when:* The node is in a Swarm.

*End of host requirement SWARM-HOST-HNS-OVERLAY*

<a id="needextend-swarm-network-swarm-networking-11"></a>

<a id="swarm-networking-host-configuration"></a>

### Host configuration

<a id="SWARM-HOST-FIREWALL-MANAGER-PORTS"></a>

**Host requirement SWARM-HOST-FIREWALL-MANAGER-PORTS**: Firewalls pass the managers' ports

*Platforms:* linux, windows · *When:* swarm · *Kind:* config · *Tags:* swarm

*Required by:* [BR-CLEAN-STATE-LOST](../../network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](../../network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](../../network/bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](../../network/container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](../../network/container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](../../network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](../../network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](../../network/network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](../../network/network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-REQUESTED-WINDOWS](../../network/network-common.md#NET-IFACE-NAME-REQUESTED-WINDOWS), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-IFACE-WINDOWS-NAME-IGNORED](../../network/network-common.md#NET-IFACE-WINDOWS-NAME-IGNORED), [NET-RESTART-BRIDGE-NETWORK-KEPT](../../network/network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Facility:* Each node's firewall and the physical network between nodes pass TCP
from every node in the Swarm, workers included, and from each host from when it
sends `POST /swarm/join` to join the Swarm until that request responds, to
the ports that each manager's `ListenAddr` and `AdvertiseAddr`
name, and to port 2377 where the manager's `ListenAddr` names no port.

*Needed when:* The node is in a Swarm.

*End of host requirement SWARM-HOST-FIREWALL-MANAGER-PORTS*

<a id="needextend-swarm-network-swarm-networking-12"></a>

<a id="SWARM-HOST-FIREWALL-CLUSTER-PORTS"></a>

**Host requirement SWARM-HOST-FIREWALL-CLUSTER-PORTS**: Firewalls pass the gossip and data-path ports

*Platforms:* linux, windows · *When:* swarm · *Kind:* config · *Tags:* swarm

*Required by:* [BR-CLEAN-STATE-LOST](../../network/bridge-networking.md#BR-CLEAN-STATE-LOST), [BR-CLEAN-STOPPED-AT-START](../../network/bridge-networking.md#BR-CLEAN-STOPPED-AT-START), [BR-PUB-INTERNAL-ONLY-CONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-CONNECT), [BR-PUB-INTERNAL-ONLY-DISCONNECT](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-DISCONNECT), [BR-PUB-INTERNAL-ONLY-START](../../network/bridge-networking.md#BR-PUB-INTERNAL-ONLY-START), [BR-PUB-PROXY-V6-TO-IPV4-CTR](../../network/bridge-networking.md#BR-PUB-PROXY-V6-TO-IPV4-CTR), [DNS-FWD-INTERNAL](../../network/container-dns.md#DNS-FWD-INTERNAL), [DNS-FWD-INTERNAL-NETWORK-NAMESERVER](../../network/container-dns.md#DNS-FWD-INTERNAL-NETWORK-NAMESERVER), [DNS-FWD-TCP](../../network/container-dns.md#DNS-FWD-TCP), [DNS-FWD-TCP-UNTRUNCATED](../../network/container-dns.md#DNS-FWD-TCP-UNTRUNCATED), [DNS-NAMES-TCP](../../network/container-dns.md#DNS-NAMES-TCP), [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [NET-API-CONNECT-MISSING-CREATED-LATER](../../network/network-common.md#NET-API-CONNECT-MISSING-CREATED-LATER), [NET-API-CONNECT-MISSING-START-FAILS](../../network/network-common.md#NET-API-CONNECT-MISSING-START-FAILS), [NET-API-CREATE-DUPLICATE-NAME](../../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [NET-API-INSPECT-CONFIGURATION](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION), [NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET), [NET-DRVPROP-ADDS-INTERFACE](../../network/network-common.md#NET-DRVPROP-ADDS-INTERFACE), [NET-DRVPROP-ENDPOINT-MAC](../../network/network-common.md#NET-DRVPROP-ENDPOINT-MAC), [NET-DRVPROP-PUBLISHED-PORT](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT), [NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED), [NET-DRVPROP-PUBLISHED-PORT-HOST-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-HOST-MODE), [NET-DRVPROP-PUBLISHED-PORT-NONE-MODE](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-NONE-MODE), [NET-DRVPROP-PUBLISHED-PORT-START-IGNORED](../../network/network-common.md#NET-DRVPROP-PUBLISHED-PORT-START-IGNORED), [NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT](../../network/network-common.md#NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT), [NET-IFACE-NAME-KERNEL-REWRITE](../../network/network-common.md#NET-IFACE-NAME-KERNEL-REWRITE), [NET-IFACE-NAME-PATTERN](../../network/network-common.md#NET-IFACE-NAME-PATTERN), [NET-IFACE-NAME-REQUESTED](../../network/network-common.md#NET-IFACE-NAME-REQUESTED), [NET-IFACE-NAME-REQUESTED-WINDOWS](../../network/network-common.md#NET-IFACE-NAME-REQUESTED-WINDOWS), [NET-IFACE-NAME-TAKEN-CONNECT-REFUSED](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-REFUSED), [NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT](../../network/network-common.md#NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT), [NET-IFACE-WINDOWS-NAME-IGNORED](../../network/network-common.md#NET-IFACE-WINDOWS-NAME-IGNORED), [NET-RESTART-BRIDGE-NETWORK-KEPT](../../network/network-common.md#NET-RESTART-BRIDGE-NETWORK-KEPT), [NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED), [NET-RESTART-LIVE-RESTORE-PORTS](../../network/network-common.md#NET-RESTART-LIVE-RESTORE-PORTS), [SWARM-CHURN-DELETE-CTR-START-REFUSED](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-CLUSTER-INFO-WORKER](#SWARM-CLUSTER-INFO-WORKER), [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-EGRESS-INTERNAL-ONLY](swarm-traffic.md#SWARM-EGRESS-INTERNAL-ONLY), [SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE](swarm-traffic.md#SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE), [SWARM-EGRESS-NON-INTERNAL](swarm-traffic.md#SWARM-EGRESS-NON-INTERNAL), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-ENC-PEER-STATE-REMOVED](swarm-lifecycle.md#SWARM-ENC-PEER-STATE-REMOVED), [SWARM-INGRESS-ABSENT-PUBLISH](#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE), [SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS), [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND), [SWARM-NETGW-GWBRIDGE-ENDPOINT](network-common.md#SWARM-NETGW-GWBRIDGE-ENDPOINT), [SWARM-NETGW-NO-BR-NETFILTER-MIXED-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-MIXED-START), [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE), [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-CONFIG-FROM-WORKER](#SWARM-SCOPED-CONFIG-FROM-WORKER), [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED), [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE), [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED), [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT), [SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL), [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER), [SWARM-SCOPED-LIST-WORKER](#SWARM-SCOPED-LIST-WORKER), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME), [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT), [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK)

*Facility:* Each node's firewall and the physical network between nodes pass TCP and
UDP on port 7946, and UDP on the data-path port, to and from every node in the
Swarm, workers included. The data-path port is the port that
[Terms of a Swarm](README.md#swarm-network-readme-terms-of-a-swarm) in [Swarm networking behavior specifications](README.md) defines.

*Needed when:* The node is in a Swarm.

*End of host requirement SWARM-HOST-FIREWALL-CLUSTER-PORTS*

<a id="needextend-swarm-network-swarm-networking-13"></a>

<a id="SWARM-HOST-FIREWALL-ESP"></a>

**Host requirement SWARM-HOST-FIREWALL-ESP**: Firewalls pass IP protocol 50 (ESP)

*Platforms:* linux · *When:* swarm · *Kind:* config · *Tags:* encrypted

*Required by:* [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-DRVPROP-OVERLAY-INTERFACE](network-common.md#SWARM-DRVPROP-OVERLAY-INTERFACE), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI)

*Facility:* Each node's firewall and the physical network between nodes pass IP
protocol 50 (ESP) to and from every node in the Swarm

*Needed when:* The node is in a Swarm. An expectation links it when a case of the expectation has an
encrypted overlay network.

*End of host requirement SWARM-HOST-FIREWALL-ESP*

<a id="needextend-swarm-network-swarm-networking-14"></a>

<a id="swarm-networking-cluster-node-configuration"></a>

## Cluster & node configuration

This section covers the cluster settings of the Swarm networking specs
([Settings](README.md#swarm-network-readme-settings) in [Swarm networking behavior specifications](README.md)), the node addresses that
`POST /swarm/init` and `POST /swarm/join` give, and what a node reports
about them.

<a id="SWARM-CLUSTER-INFO-WORKER"></a>

**Expectation (detector) SWARM-CLUSTER-INFO-WORKER**: A worker's GET /info does not include Swarm.Cluster

*Observed from:* api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Within:* [SWARM-CEIL-REJOIN](README.md#SWARM-CEIL-REJOIN) · *Rationale:* A worker is given only the cluster state that its own workloads use ([RAT-SWARM-WORKER-HOLDS-WHAT-IT-USES](#RAT-SWARM-WORKER-HOLDS-WHAT-IT-USES))

On a worker, `GET /info` reports no value for `Swarm.Cluster`:
the response's `Swarm` object has no `Cluster` key, or that
key is `null`.

*End of expectation SWARM-CLUSTER-INFO-WORKER*

<a id="swarm-networking-network-lifecycle-api-surface"></a>

## Network lifecycle & API surface

This section covers Swarm-scoped networks: the requests that create, inspect and list
them, and the attachment of containers and tasks to them. It also covers the options of
the overlay driver, overlay networks and the ingress network.

<a id="swarm-networking-overlay-driver-options"></a>

### Overlay driver options

<a id="swarm-networking-swarm-scoped-networks"></a>

### Swarm-scoped networks

An expectation here about a network that is not Swarm-scoped and that has the name of a
Swarm-scoped network does not cover the Swarm's predefined networks.

<a id="swarm-networking-create-inspect-and-list"></a>

#### Create, inspect and list

<a id="SWARM-SCOPED-CREATE-ALLOCATED"></a>

**Expectation (contract) SWARM-SCOPED-CREATE-ALLOCATED**: A Swarm-scoped network reports its Driver within the allocation ceiling

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-SWARM-NETWORK-SCOPE-VISIBLE](#REQ-SWARM-NETWORK-SCOPE-VISIBLE) · *Pinned by:* [SWARM-SCOPED-INSPECT-FIELDS-TOGETHER](#SWARM-SCOPED-INSPECT-FIELDS-TOGETHER) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Within:* [SWARM-CEIL-ALLOCATION](README.md#SWARM-CEIL-ALLOCATION) · *Does not cover:* A labeled ingress beside a custom one is listed but not allocated ([SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND)), An unallocatable network inspects with empty Driver, IPAM and Options ([SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT))

*Applies to:* A Swarm-scoped network that a `POST /networks/create` request
created

Within the [*allocation ceiling (30 s)*](README.md#SWARM-CEIL-ALLOCATION)
of the network's allocation, `GET /networks/{id}` on a manager reports the
network's `Driver`.

*End of expectation SWARM-SCOPED-CREATE-ALLOCATED*

<a id="SWARM-SCALE-UNALLOCATABLE-INSPECT"></a>

**Expectation (defect) SWARM-SCALE-UNALLOCATABLE-INSPECT**: An unallocatable network inspects with empty Driver, IPAM and Options

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Within:* [SWARM-CEIL-ALLOCATION](README.md#SWARM-CEIL-ALLOCATION) · *Narrows:* [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED) · *Concerned by:* [SWARM-SCOPED-CREATE-UNALLOCATABLE](#SWARM-SCOPED-CREATE-UNALLOCATABLE) · *Violates:* [REQ-NET-INSPECT-CONFIGURATION](../../network/network-common.md#REQ-NET-INSPECT-CONFIGURATION), [REQ-SWARM-NETWORK-SCOPE-VISIBLE](#REQ-SWARM-NETWORK-SCOPE-VISIBLE)

*Applies to:* An overlay network that cannot be allocated

On a manager, `GET /networks/{id}` for that network responds 200 with an
empty `Driver`, `IPAM`, `Options` and
`Status`. The response is the same even when `POST /networks/create` named a driver or a subnet. The response does not report the
failure in any field.

*End of expectation SWARM-SCALE-UNALLOCATABLE-INSPECT*

<a id="SWARM-SCOPED-CREATE-UNALLOCATABLE"></a>

**Expectation (defect) SWARM-SCOPED-CREATE-UNALLOCATABLE**: A create that asks for an unallocatable overlay responds 201

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerns:* [SWARM-SCALE-UNALLOCATABLE-INSPECT](#SWARM-SCALE-UNALLOCATABLE-INSPECT) · *Violates:* [PRIN-FAIL-FAST](../../principles.md#PRIN-FAIL-FAST), [PRIN-FAILS-CLOSED](../../principles.md#PRIN-FAILS-CLOSED), [REQ-SWARM-NETWORK-SCOPE-VISIBLE](#REQ-SWARM-NETWORK-SCOPE-VISIBLE)

`POST /networks/create` for a network of the `overlay` driver
responds 201 when the request meets any of these conditions:

- The network uses the default IPAM driver, and two subnets that the request gives
  in `IPAM.Config` overlap.
- The network uses the default IPAM driver, and the request gives, as the
  `Gateway` of an IPv4 subnet whose prefix length is 30 or less, the
  first or the last address of that subnet.
- The network's `com.docker.network.driver.overlay.vxlanid_list` has an
  entry that is not a string of one or more of the digits 0 to 9 with a value below
  4294967296, or gives a subnet of the network a VNI of 16777216 or more.

The network that the request creates is never allocated: `GET /networks/{id}` on a manager does not report its `Driver`.

*End of expectation SWARM-SCOPED-CREATE-UNALLOCATABLE*

<a id="SWARM-SCOPED-INSPECT-FIELDS-TOGETHER"></a>

**Expectation (detector) SWARM-SCOPED-INSPECT-FIELDS-TOGETHER**: Managers report an overlay network's Driver, Options and IPAM together

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Pins:* [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN)

*Applies to:* An overlay network that `POST /networks/create` created, and
the managers without a local attachment to the network

Each response of such a manager to `GET /networks/{id}` for the network that
has the status 200 reports `Driver`, `Options` and
`IPAM` all empty or all non-empty. Once a manager without a local
attachment to the network has responded with the three fields non-empty, each
`GET /networks/{id}` for the network that is sent after that response to any
manager without a local attachment to the network reports the three fields
non-empty, while the leader of the Swarm does not change.

*End of expectation SWARM-SCOPED-INSPECT-FIELDS-TOGETHER*

<a id="SWARM-SCOPED-INSPECT"></a>

**Expectation (contract) SWARM-SCOPED-INSPECT**: GET /networks/{id} reports Scope swarm and the network's create fields

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-NET-INSPECT-CONFIGURATION](../../network/network-common.md#REQ-NET-INSPECT-CONFIGURATION), [REQ-SWARM-NETWORK-SCOPE-VISIBLE](#REQ-SWARM-NETWORK-SCOPE-VISIBLE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* Inspect of an ingress network created with Ingress set reports no Labels ([SWARM-INGRESS-INSPECT-NO-LABELS](#SWARM-INGRESS-INSPECT-NO-LABELS)), A manager with a local attachment reports when it set up the network as Created ([SWARM-SCOPED-INSPECT-CREATED-LOCAL](#SWARM-SCOPED-INSPECT-CREATED-LOCAL))

*Applies to:* An allocated Swarm-scoped network

`GET /networks/{id}` for that network reports `Scope` as
`swarm`. For a network that `POST /networks/create` created, `GET /networks/{id}` reports as `Created` a time. That time is by the clock of
the manager that was the leader when a manager handled the create request. By that
clock, the time is not before the manager that handled the create request received
the request. By that clock, the time is also not after the manager that handled the
create request sent the response. `GET /networks/{id}` reports
`Ingress` as true for a network created with `Ingress` set,
and for a network named `ingress` created with the label
`com.docker.swarm.internal`. `GET /networks/{id}` reports
`Ingress` as false for any other network. For each of
`Driver`, `Attachable`, `Internal`,
`EnableIPv6`, `ConfigFrom` and `Labels` that the
create request gave, `GET /networks/{id}` reports the value that the create
request gave.

For a network of the `overlay` driver, all of these hold:

- `IPAM.Config` holds each subnet that the allocation gives the network,
  with a gateway in that subnet.
- For each subnet that the create request gave, the allocation gives the network a
  subnet that is the same prefix as that subnet.
- On a manager without a local attachment to the network, `IPAM.Config`
  holds no subnet that is not the same prefix as a subnet that the allocation gives
  the network.
- Where the create request gave a gateway for a subnet, `IPAM.Config`
  holds that gateway address for the subnet that is the same prefix as that subnet.

[*NET-API-INSPECT-CONFIGURATION*](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION) says when two prefixes are the same.

*End of expectation SWARM-SCOPED-INSPECT*

<a id="SWARM-INGRESS-INSPECT-NO-LABELS"></a>

**Expectation (defect) SWARM-INGRESS-INSPECT-NO-LABELS**: Inspect of an ingress network created with Ingress set reports no Labels

*Observed from:* api:mgr, api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Narrows:* [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT) · *Violates:* [REQ-NET-INSPECT-CONFIGURATION](../../network/network-common.md#REQ-NET-INSPECT-CONFIGURATION)

*Applies to:* A node with a local attachment to an ingress network that was created
with `Ingress` set and with `Labels`

`GET /networks/{id}` for that network on that node reports no
`Labels` for the network.

*End of expectation SWARM-INGRESS-INSPECT-NO-LABELS*

<a id="SWARM-SCOPED-INSPECT-CREATED-LOCAL"></a>

**Expectation (defect) SWARM-SCOPED-INSPECT-CREATED-LOCAL**: A manager with a local attachment reports when it set up the network as Created

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Narrows:* [SWARM-SCOPED-INSPECT](#SWARM-SCOPED-INSPECT) · *Violates:* [REQ-NET-INSPECT-CONFIGURATION](../../network/network-common.md#REQ-NET-INSPECT-CONFIGURATION)

*Applies to:* A Swarm-scoped network that `POST /networks/create` created,
and a manager with a local attachment to the network, where that local attachment
started after a moment M, where M is the latest of these moments that comes before
the local attachment started:

- the moment at which a request was sent to the manager's daemon that started a
  standalone container on the network, or that connected one to it, after the create
  request responded, and the manager had no local attachment to the network when the
  request was sent
- the moment at which the manager's daemon was last stopped or killed, where that
  was after the create request responded

While that local attachment lasts, on that manager, `GET /networks/{id}` for
the network, with the network's full ID, its name or a prefix of its ID as `{id}`,
reports a `Created` that, by the manager's clock, is not before M.

*End of expectation SWARM-SCOPED-INSPECT-CREATED-LOCAL*

<a id="SWARM-SCOPED-LIST-WORKER"></a>

**Expectation (contract) SWARM-SCOPED-LIST-WORKER**: A worker lists a Swarm-scoped network while it has an attachment

*Observed from:* api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [REQ-SWARM-NETWORK-WORKER-ON-DEMAND](#REQ-SWARM-NETWORK-WORKER-ON-DEMAND) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN)

*Applies to:* A worker with a local attachment to a Swarm-scoped network

On that worker, `GET /networks` lists the network.

*End of expectation SWARM-SCOPED-LIST-WORKER*

<a id="SWARM-SCOPED-CONFIG-FROM-WORKER"></a>

**Expectation (contract) SWARM-SCOPED-CONFIG-FROM-WORKER**: A worker creates a ConfigFrom network with its config-only network's configuration

*Observed from:* api:wkr · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-SWARM-NETWORK-CONFIG-FROM](#REQ-SWARM-NETWORK-CONFIG-FROM) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN)

*Applies to:* A Swarm-scoped network of a node-local driver created with
`ConfigFrom`, and a worker that has a local attachment to that network
and that has the config-only network that `ConfigFrom` names, where the
create request of that config-only network gave an option and, for each IP version
that the config-only network enables, a subnet in `IPAM.Config`

On that worker, `GET /networks/{id}` for the Swarm-scoped network reports
the `Options`, `EnableIPv4` and `EnableIPv6` that
`GET /networks/{id}` on that worker reports for the config-only network. In
the response for the Swarm-scoped network, `IPAM.Config` holds a subnet
that is the same prefix as each subnet that the create request of the config-only
network gave in `IPAM.Config`, and no other subnet.
[*NET-API-INSPECT-CONFIGURATION*](../../network/network-common.md#NET-API-INSPECT-CONFIGURATION) says when two prefixes are the same.

*End of expectation SWARM-SCOPED-CONFIG-FROM-WORKER*

<a id="swarm-networking-names-shared-with-other-networks"></a>

#### Names shared with other networks

<a id="SWARM-SCOPED-NAME-CONFLICT"></a>

**Expectation (contract) SWARM-SCOPED-NAME-CONFLICT**: Creating a network with a Swarm-scoped network's name responds 409

*Observed from:* api:mgr, api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [REQ-API-ERROR-STATUS](../../api/api-common.md#REQ-API-ERROR-STATUS), [REQ-NET-NAME-UNIQUE](../../network/network-common.md#REQ-NET-NAME-UNIQUE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL)

*Applies to:* A Swarm with a Swarm-scoped network other than the Swarm's predefined
networks

From when `GET /networks` on a manager first lists that network,
`POST /networks/create` on a manager with the name of that network responds
409, whatever `Driver` the request gives, `host` and a driver
that the node does not have included, and whether or not the request sets
`ConfigOnly`. On a worker with a local attachment to that network,
`POST /networks/create` responds 409 for a network that is not Swarm-scoped
and that has the name of that network, whatever its `Driver`,
`host` and a driver that the node does not have included, and whether or not
the request sets `ConfigOnly`. The 409 response adds no network:
`GET /networks` on the node that responded lists the same networks with that
name as before the request.

*End of expectation SWARM-SCOPED-NAME-CONFLICT*

<a id="SWARM-SCOPED-NAME-COLLISION-LOCAL"></a>

**Expectation (defect) SWARM-SCOPED-NAME-COLLISION-LOCAL**: A worker creates a local network with a Swarm-scoped network's name

*Observed from:* api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Pinned by:* [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID), [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerns:* [SWARM-SCOPED-NAME-CONFLICT](#SWARM-SCOPED-NAME-CONFLICT) · *Violates:* [REQ-NET-NAME-UNIQUE](../../network/network-common.md#REQ-NET-NAME-UNIQUE)

*Applies to:* A Swarm with a Swarm-scoped network other than one of the Swarm's
predefined networks, and a worker on which `GET /networks` does not list
that network

`POST /networks/create` on that worker, for a network that is not
Swarm-scoped and that has the name of that Swarm-scoped network, responds 201.
`GET /networks` on the worker then lists the new network.

*End of expectation SWARM-SCOPED-NAME-COLLISION-LOCAL*

<a id="SWARM-SCOPED-NAME-COLLISION-START-BY-NAME"></a>

**Expectation (detector) SWARM-SCOPED-NAME-COLLISION-START-BY-NAME**: A container naming the shared name starts on the local network

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux, windows

*Pins:* [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)

*Applies to:* A node with a network that is not Swarm-scoped, that was not created
with `ConfigOnly` set and that has the name of a Swarm-scoped network,
with a created standalone container that names a network by the name that the two
networks share ([Attachments](README.md#swarm-network-readme-attachments) in [Swarm networking behavior specifications](README.md))

On that node, `POST /containers/{id}/start` for the container responds 204.
`GET /containers/{id}/json` then reports the ID of the network that is not
Swarm-scoped as a `NetworkID`.

*End of expectation SWARM-SCOPED-NAME-COLLISION-START-BY-NAME*

<a id="swarm-networking-services-on-the-host-network"></a>

#### Services on the host network

<a id="SWARM-SCOPED-PREDEFINED-HOST-TASK"></a>

**Expectation (contract) SWARM-SCOPED-PREDEFINED-HOST-TASK**: A task of a service on host is on the node's own host network

*Observed from:* api:mgr, api:wkr (on the task's node) · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-SWARM-SERVICE-HOST-NETWORK](#REQ-SWARM-SERVICE-HOST-NETWORK) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED](#SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED)

*Applies to:* A node that runs a task whose `Spec` names the
`host` network and no other network, of a service that had no port in
ingress mode at any moment since the task was created

On that node, `GET /containers/{id}/json` for the task's container reports
the node's own `host` network, and no other network, in
`NetworkSettings.Networks`. The `NetworkID` that it reports
there is the ID of the network named `host` that `GET /networks` on
that node lists with `Scope` `local`.

*End of expectation SWARM-SCOPED-PREDEFINED-HOST-TASK*

<a id="SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED"></a>

**Expectation (defect) SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED**: A service on host with an overlay or ingress port is created with failing tasks

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerns:* [SWARM-SCOPED-PREDEFINED-HOST-TASK](#SWARM-SCOPED-PREDEFINED-HOST-TASK) · *Violates:* [PRIN-FAIL-FAST](../../principles.md#PRIN-FAIL-FAST)

*Applies to:* A Swarm with an overlay network

`POST /services/create` for a service attached to the `host`
network and to an overlay network responds 201. `POST /services/create` for
a service on `host` that publishes a port in ingress mode also responds
201. Every task that is created while its service is attached to the `host`
network and to an overlay network fails at start. Every task that is created while
its service is on `host` and publishes a port in ingress mode also fails at
start.

*End of expectation SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED*

<a id="swarm-networking-standalone-containers"></a>

#### Standalone containers

The driver on a node *can create the network with its configuration* on the node at
a moment when, in the state of the node at that moment without the Swarm-scoped network,
`POST /networks/create` on that node would succeed for a request that gives only
these: a name that no network of the node has, the driver of the Swarm-scoped network,
`Scope` as `local`, and the options, `EnableIPv4`,
`EnableIPv6` and IPAM configuration of the configuration of the Swarm-scoped
network on that node ([Networks of node-local drivers](README.md#swarm-network-readme-networks-of-node-local-drivers) in
[Swarm networking behavior specifications](README.md)).

<a id="SWARM-SCOPED-ATTACHABLE-STANDALONE"></a>

**Expectation (contract) SWARM-SCOPED-ATTACHABLE-STANDALONE**: A standalone container attaches to an attachable network on any active node

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [REQ-SWARM-NETWORK-ATTACHABLE](#REQ-SWARM-NETWORK-ATTACHABLE) · *CLI form:* [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](../../network/ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](../../network/network-common.md#NET-HOST-MACVLAN), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-ESP](#SWARM-HOST-FIREWALL-ESP), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IP6TABLES-COMMAND](#SWARM-HOST-IP6TABLES-COMMAND), [SWARM-HOST-IP6TABLES-LEGACY-KERNEL](#SWARM-HOST-IP6TABLES-LEGACY-KERNEL), [SWARM-HOST-IP6TABLES-NFT-KERNEL](#SWARM-HOST-IP6TABLES-NFT-KERNEL), [SWARM-HOST-IPTABLES-COMMAND](#SWARM-HOST-IPTABLES-COMMAND), [SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL](#SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL](#SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN), [SWARM-HOST-XFRM](#SWARM-HOST-XFRM) · *Does not cover:* Attachment failures that the network decides time out ([SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT)), Attachment to a Swarm-scoped host network times out ([SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT)), After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)), A connect by the Swarm network's ID is refused beside a same-named local network ([SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID)), A start of a container naming the Swarm network by ID responds 500 ([SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)) · *Concerned by:* [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED)

*Applies to:* A Swarm with all of these:

- a node whose availability is `active`
- an attachable Swarm-scoped network that was not created with
  `ConfigFrom` and whose driver is not a managed plugin, where, for a
  network of a node-local driver, the driver on the node can create the network with
  its configuration on the node
- for the start, a created or stopped container on that node and on the network,
  whose static addresses on the network, if it has any, are available on the network
  from when the start is sent until it responds
- for the connect, a running standalone container on that node that is not attached
  to the network

On that node, `POST /containers/{id}/start` for the created or stopped
container responds 204. That container is then running and has an address on the
network. On that node, `POST /networks/{id}/connect` to the network for the
running standalone container that is not attached to the network responds 200. That
holds for a request in which each address that the connect requests, if it requests
any, is available on the network from when the request is sent until it responds.
That running container then has an address on the network.

*End of expectation SWARM-SCOPED-ATTACHABLE-STANDALONE*

<a id="SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI"></a>

**Expectation (contract) SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI**: docker run and docker network connect attach to an attachable network on active nodes

*Observed from:* api:active · *Depends on:* cli · *Platforms:* linux, windows

*Refines:* [REQ-SWARM-NETWORK-ATTACHABLE](#REQ-SWARM-NETWORK-ATTACHABLE) · *CLI form of:* [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](../../network/ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](../../network/network-common.md#NET-HOST-MACVLAN), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-ESP](#SWARM-HOST-FIREWALL-ESP), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IP6TABLES-COMMAND](#SWARM-HOST-IP6TABLES-COMMAND), [SWARM-HOST-IP6TABLES-LEGACY-KERNEL](#SWARM-HOST-IP6TABLES-LEGACY-KERNEL), [SWARM-HOST-IP6TABLES-NFT-KERNEL](#SWARM-HOST-IP6TABLES-NFT-KERNEL), [SWARM-HOST-IPTABLES-COMMAND](#SWARM-HOST-IPTABLES-COMMAND), [SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL](#SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL](#SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN), [SWARM-HOST-XFRM](#SWARM-HOST-XFRM) · *Does not cover:* Attachment failures that the network decides time out ([SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT)), Attachment to a Swarm-scoped host network times out ([SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT)), A connect by the Swarm network's ID is refused beside a same-named local network ([SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID)), A start of a container naming the Swarm network by ID responds 500 ([SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID))

*Applies to:* A Swarm with all of these:

- a node whose availability is `active`
- an attachable Swarm-scoped network that was not created with
  `ConfigFrom` and whose driver is not a managed plugin, where, for a
  network of a node-local driver, the driver on the node can create the network with
  its configuration on the node
- for the connect, a running standalone container on that node that is not attached
  to the network

On that node, `docker run -d --network` naming the network exits zero. That
holds for a command in which each of `--ip` and `--ip6` that the
command gives, if it gives either, has an address that is available on the network
from when the command runs until it exits. The container that the command creates
then runs and is attached to the network. On that node, `docker network connect` naming the network and the running standalone container exits zero. That
holds for a command in which each of `--ip` and `--ip6` that the
command gives, if it gives either, has an address that is available on the network
from when the command runs until it exits. That running container then has an
address on the network.

*End of expectation SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI*

<a id="SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID"></a>

**Expectation (defect) SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID**: A connect by the Swarm network's ID is refused beside a same-named local network

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux, windows

*Exact form:* [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500) · *Pins:* [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Narrows:* [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI) · *Concerned by:* [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500) · *Violates:* [REQ-SWARM-NETWORK-ATTACHABLE](#REQ-SWARM-NETWORK-ATTACHABLE)

*Applies to:* A node with a network that is not Swarm-scoped and that has the name
of an attachable Swarm-scoped network, and a running standalone container on that
node that is not attached to either network

On that node, `POST /networks/{id}/connect` for the container, with the ID
of the Swarm-scoped network as `{id}`, responds with a 4xx or 5xx status.

*End of expectation SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID*

<a id="SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500"></a>

**Expectation (defect) SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500**: A connect by the Swarm network's full ID beside a same-named local network responds 500

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux, windows

*Exact form of:* [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Narrows:* [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)) · *Concerns:* [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE)

*Applies to:* A node whose availability is `active`, with a network that is not
Swarm-scoped and that has the name of an attachable Swarm-scoped network, and a
running standalone container on that node that is not attached to either network,
where all of these hold:

- The Swarm-scoped network can be allocated from when the connect is sent until it
  responds.
- Where the Swarm-scoped network's driver is a managed plugin, the node has that
  plugin enabled.

On that node, `POST /networks/{id}/connect` for the container, with the full
ID of the Swarm-scoped network as `{id}`, responds 500, with a message that
contains `could not find network <id> after successful attachment`.
`<id>` is the `{id}` of the request. Where the Swarm-scoped network's driver is
a multi-host driver, that holds for a request in which each address that the connect
requests, if it requests any, is available on that network from when the request is
sent until it responds.

*End of expectation SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500*

<a id="SWARM-SCOPED-NAME-COLLISION-START-BY-ID"></a>

**Expectation (defect) SWARM-SCOPED-NAME-COLLISION-START-BY-ID**: A start of a container naming the Swarm network by ID responds 500

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux, windows

*Pins:* [SWARM-SCOPED-NAME-COLLISION-LOCAL](#SWARM-SCOPED-NAME-COLLISION-LOCAL) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Narrows:* [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)) · *Concerns:* [SWARM-SCOPED-NAME-COLLISION-START-BY-NAME](#SWARM-SCOPED-NAME-COLLISION-START-BY-NAME) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE), [REQ-SWARM-NETWORK-ATTACHABLE](#REQ-SWARM-NETWORK-ATTACHABLE)

*Applies to:* A node whose availability is `active`, with a network that is not
Swarm-scoped and that has the name of an attachable Swarm-scoped network, and with a
created or stopped standalone container that names the Swarm-scoped network by its
full ID ([Attachments](README.md#swarm-network-readme-attachments) in [Swarm networking behavior specifications](README.md)), where all of
these hold:

- The Swarm-scoped network can be allocated from when the start is sent until it
  responds.
- Where the Swarm-scoped network's driver is a multi-host driver, the container's
  static addresses on that network, if it has any, are available on that network
  from when the start is sent until it responds.
- Where the Swarm-scoped network's driver is a managed plugin, the node has that
  plugin enabled.

On that node, `POST /containers/{id}/start` for the container responds 500,
with a message that contains `could not find network <ref> after successful attachment`. `<ref>` is the key of the container's endpoint settings
for the Swarm-scoped network, in the `NetworkSettings.Networks` that
`GET /containers/{id}/json` reports for the container just before the start
is sent. The message does not contain the ID of the network that is not Swarm-scoped
and that has the name of the Swarm-scoped network.

*End of expectation SWARM-SCOPED-NAME-COLLISION-START-BY-ID*

<a id="SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT"></a>

**Expectation (defect) SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT**: Attachment to a Swarm-scoped host network times out

*Observed from:* api:mgr, api:wkr, log · *Depends on:* none · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Narrows:* [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)), A connect by the Swarm network's full ID beside a same-named local network responds 500 ([SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500)), A start of a container naming the Swarm network by ID responds 500 ([SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE), [REQ-API-ERROR-STATUS](../../api/api-common.md#REQ-API-ERROR-STATUS)

*Applies to:* A Linux node whose availability is `active`, an attachable
Swarm-scoped network of the `host` driver that was created without
`ConfigFrom`, for the start, a created or stopped standalone container on
that node and on the network, and, for the connect, a running container on that node
that is not attached to the network

On that node, each of these requests responds 500 after 20 seconds with
`attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`:

- `POST /containers/{id}/start` for the created or stopped container
- `POST /networks/{id}/connect` to the network for the running container

For each of the two requests, all of these hold:

- From when the node rejects the request's attachment task until the task is
  deleted, `GET /tasks` with the `runtime=attachment` filter
  lists the task as rejected, with a `Status.Err` that contains
  `only one instance of "host" network is allowed`.
- The attachment task is deleted before the request responds.
- After the request is sent, the node's daemon log has an entry at the error level
  that contains `only one instance of "host" network is allowed`.

*End of expectation SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT*

<a id="SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG"></a>

**Expectation (contract) SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG**: A standalone container attaches where the node has the config-only network or plugin

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-SWARM-NETWORK-ATTACHABLE](#REQ-SWARM-NETWORK-ATTACHABLE) · *CLI form:* [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](../../network/ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](../../network/network-common.md#NET-HOST-MACVLAN), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)), A connect by the Swarm network's ID is refused beside a same-named local network ([SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID)), A start of a container naming the Swarm network by ID responds 500 ([SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)) · *Concerned by:* [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED)

*Applies to:* A Swarm with all of these:

- a node whose availability is `active`
- an attachable Swarm-scoped network that was created with `ConfigFrom`,
  or whose driver is a managed plugin, or both, where, for a network created with
  `ConfigFrom`, the driver is node-local and the node has the config-only
  network that `ConfigFrom` names, and where, for a network whose driver
  is a managed plugin, the node has that plugin enabled, and where, for a network of
  a node-local driver, the driver on the node can create the network with its
  configuration on the node
- for the start, a created or stopped container on that node and on the network,
  whose static addresses on the network, if it has any, are available on the network
  from when the start is sent until it responds
- for the connect, a running standalone container on that node that is not attached
  to the network

On that node, `POST /containers/{id}/start` for the created or stopped
container responds 204. That container is then running and has an address on the
network. On that node, `POST /networks/{id}/connect` to the network for the
running standalone container that is not attached to the network responds 200. That
holds for a request in which each address that the connect requests, if it requests
any, is available on the network from when the request is sent until it responds.
That running container then has an address on the network.

*End of expectation SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG*

<a id="SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI"></a>

**Expectation (contract) SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI**: docker run and docker network connect attach where the node has the config-only network or plugin

*Observed from:* api:active · *Depends on:* cli · *Platforms:* linux

*Refines:* [REQ-SWARM-NETWORK-ATTACHABLE](#REQ-SWARM-NETWORK-ATTACHABLE) · *CLI form of:* [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [IPVL-HOST-IPVLAN](../../network/ipvlan-networking.md#IPVL-HOST-IPVLAN), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-MACVLAN](../../network/network-common.md#NET-HOST-MACVLAN), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* A connect by the Swarm network's ID is refused beside a same-named local network ([SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID)), A start of a container naming the Swarm network by ID responds 500 ([SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID))

*Applies to:* A Swarm with all of these:

- a node whose availability is `active`
- an attachable Swarm-scoped network that was created with `ConfigFrom`,
  or whose driver is a managed plugin, or both, where, for a network created with
  `ConfigFrom`, the driver is node-local and the node has the config-only
  network that `ConfigFrom` names, and where, for a network whose driver
  is a managed plugin, the node has that plugin enabled, and where, for a network of
  a node-local driver, the driver on the node can create the network with its
  configuration on the node
- for the connect, a running standalone container on that node that is not attached
  to the network

On that node, `docker run -d --network` naming the network exits zero. That
holds for a command in which each of `--ip` and `--ip6` that the
command gives, if it gives either, has an address that is available on the network
from when the command runs until it exits. The container that the command creates
then runs and is attached to the network. On that node, `docker network connect` naming the network and the running standalone container exits zero. That
holds for a command in which each of `--ip` and `--ip6` that the
command gives, if it gives either, has an address that is available on the network
from when the command runs until it exits. That running container then has an
address on the network.

*End of expectation SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI*

<a id="SWARM-SCOPED-ATTACH-DRAINED"></a>

**Expectation (defect) SWARM-SCOPED-ATTACH-DRAINED**: Attaching to an attachable network is refused on a drained or paused node

*Observed from:* api:mgr, api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Exact form:* [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerns:* [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG) · *Concerned by:* [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT) · *Violates:* [REQ-SWARM-NETWORK-ATTACHABLE](#REQ-SWARM-NETWORK-ATTACHABLE)

*Applies to:* A node whose availability is `drain` or `pause`, an attachable
Swarm-scoped network, for the start, a created or stopped container on that node and
on the network, and, for the connect, a running standalone container on that node
that is not attached to the network

On that node, `POST /containers/{id}/start` for the created or stopped
container responds with a 4xx or 5xx status. On that node, `POST /networks/{id}/connect` to the network, for the running container, responds with a
4xx or 5xx status. After that connect, `GET /containers/{id}/json` for the
running container does not list the network in
`NetworkSettings.Networks`.

*End of expectation SWARM-SCOPED-ATTACH-DRAINED*

<a id="SWARM-SCOPED-ATTACH-DRAINED-HTTP500"></a>

**Expectation (defect) SWARM-SCOPED-ATTACH-DRAINED-HTTP500**: Attaching on a drained or paused node responds 500 after 20 seconds

*Observed from:* api:mgr, api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Exact form of:* [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED) · *Pinned by:* [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)) · *Concerns:* [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE)

*Applies to:* A node whose availability is `drain` or `pause`, an attachable
Swarm-scoped network, for the start, a created or stopped container on that node and
on the network, and, for the connect, a running standalone container on that node
that is not attached to the network

On that node, `POST /containers/{id}/start` for the created or stopped
container responds 500 after 20 seconds, with a message that contains
`attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`. On that node, `POST /networks/{id}/connect` to the network, for the running container, responds 500
after 20 seconds, with a message that contains the same text.

*End of expectation SWARM-SCOPED-ATTACH-DRAINED-HTTP500*

<a id="SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE"></a>

**Expectation (detector) SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE**: Attachment on a drained or paused node times out

*Observed from:* api:mgr, api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Pins:* [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT))

*Applies to:* A node whose availability is `drain` or `pause`, an attachable
Swarm-scoped network, for the start, a created or stopped standalone container on
that node and on the network, and, for the connect, a running standalone container
on that node that is not attached to the network

The requests of this expectation are these requests on that node:

- `POST /containers/{id}/start` for the created or stopped container
- `POST /networks/{id}/connect` to the network for the running container

Where the network is allocated, the start's container has no static address on the
network and the connect requests no address, the attachment task of each of the two
requests is in the `pending` state until the task is deleted. Where the network is
an overlay network and the node has no local attachment to it, the attachment task
of each of the two requests is in the `new` state, with an empty
`Status.Err`, until the task is deleted, when any of these holds from
when the request is sent until it responds:

- The network cannot be allocated.
- An IPv4 address that the start requests on the network, or that the connect
  requests, is not available on the network.
- An IPv6 address that the start requests on the network, or that the connect
  requests, is not available on the network, and the request requests no IPv4
  address on the network.

`GET /tasks` with the `runtime=attachment` filter reports the
state and the `Status.Err` of the attachment task. The attachment task is
deleted before the request responds.

*End of expectation SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE*

<a id="SWARM-SCOPED-CONFIG-FROM-MISSING-START"></a>

**Expectation (contract) SWARM-SCOPED-CONFIG-FROM-MISSING-START**: A node without the config-only network refuses a container start

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-SWARM-ATTACH-FAILURE-START](#REQ-SWARM-ATTACH-FAILURE-START), [REQ-SWARM-NETWORK-CONFIG-FROM](#REQ-SWARM-NETWORK-CONFIG-FROM) · *Exact form:* [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500)

*Applies to:* A Swarm-scoped network of a node-local driver, created with
`ConfigFrom` naming a config-only network, and a node whose availability
is `active` that has no config-only network with the name that
`ConfigFrom` gives, with a created or stopped container on the network

On that node, `POST /containers/{id}/start` for the container responds with
a 4xx or 5xx status.

*End of expectation SWARM-SCOPED-CONFIG-FROM-MISSING-START*

<a id="SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500"></a>

**Expectation (defect) SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500**: Without the config-only network, start responds 500 after 20 seconds

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux

*Exact form of:* [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)), A start of a container naming the Swarm network by ID responds 500 ([SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)) · *Concerns:* [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE)

*Applies to:* An attachable Swarm-scoped network of a node-local driver, created
with `ConfigFrom` naming a config-only network, and a node whose
availability is `active` that has no config-only network with the name that
`ConfigFrom` gives, with a created or stopped container on the network

On that node, `POST /containers/{id}/start` for the container responds 500
after 20 seconds, with a message that contains `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`.

*End of expectation SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500*

<a id="SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT"></a>

**Expectation (contract) SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT**: A node without the config-only network refuses a connect

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux

*Refines:* [PRIN-FAILS-CLOSED](../../principles.md#PRIN-FAILS-CLOSED), [REQ-SWARM-NETWORK-CONFIG-FROM](#REQ-SWARM-NETWORK-CONFIG-FROM) · *Exact form:* [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500)

*Applies to:* A Swarm-scoped network of a node-local driver, created with
`ConfigFrom` naming a config-only network, and a node whose availability
is `active` that has no config-only network with the name that
`ConfigFrom` gives, with a running standalone container that is not on
the network

On that node, `POST /networks/{id}/connect` to the network, for the
container, responds with a 4xx or 5xx status. `GET /containers/{id}/json`
then does not list the network in `NetworkSettings.Networks`.

*End of expectation SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT*

<a id="SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500"></a>

**Expectation (defect) SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500**: Without the config-only network, connect responds 500 after 20 seconds

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux

*Exact form of:* [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)), A connect by the Swarm network's full ID beside a same-named local network responds 500 ([SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500)) · *Concerns:* [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE)

*Applies to:* An attachable Swarm-scoped network of a node-local driver, created
with `ConfigFrom` naming a config-only network, and a node whose
availability is `active` that has no config-only network with the name that
`ConfigFrom` gives, with a running standalone container that is not on
the network

On that node, `POST /networks/{id}/connect` to the network, for the
container, responds 500 after 20 seconds, with a message that contains
`attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`.

*End of expectation SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500*

<a id="SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT"></a>

**Expectation (defect) SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT**: Attachment failures that a Linux node's own setup decides time out

*Observed from:* api:mgr, api:wkr, log · *Depends on:* none · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)), A connect by the Swarm network's full ID beside a same-named local network responds 500 ([SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500)), A start of a container naming the Swarm network by ID responds 500 ([SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)) · *Concerns:* [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT), [SWARM-SCOPED-CONFIG-FROM-MISSING-START](#SWARM-SCOPED-CONFIG-FROM-MISSING-START) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE)

*Applies to:* A node whose availability is `active`, an attachable Swarm-scoped
network, for the start, a created or stopped standalone container on that node and
on the network, and, for the connect, a running standalone container on that node
that is not attached to the network

The requests of this expectation are these requests on that node:

- `POST /containers/{id}/start` for the created or stopped container
- `POST /networks/{id}/connect` to the network for the running container

In cases 2 and 3 of the table of this expectation, each of the two requests responds
500 after 20 seconds with `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`. For
each case, the table states what happens to the attachment task, the
`Status.Err` of the attachment task, and where the failure is reported.
An empty cell states nothing about its case.

| Case   | The attachment fails when                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | The attachment task                                                                                                                                                                                                                        | `Status.Err` of the attachment task                                                                                                                                                                                                                       | Where the failure is reported                                                                                                                                |
|--------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 1      | The network is a Swarm-scoped network of a node-local driver created with `ConfigFrom`. The container's node has no config-only network with the name that `ConfigFrom` gives. The network's driver is built in, or is a managed plugin that the container's node has enabled.                                                                                                                                                                                                                                                                   | After the container's node rejects the attachment task and until the task is deleted, `GET /tasks` with the `runtime=attachment` filter lists the attachment task as rejected. The attachment task is deleted before the request responds. | After the container's node rejects the attachment task and until the task is deleted, the `Status.Err` of the attachment task contains `configuration network "<name>" does not exist`, where `<name>` is the name that the network's `ConfigFrom` gives. | After each of the two requests is sent, the node's daemon log has an entry at the error level that contains `configuration network "<name>" does not exist`. |
| 2      | The network's driver is a managed plugin that the container's node does not have enabled, whatever options, `IPAM.Options` and `IPAM.Config` the network's create request gave.                                                                                                                                                                                                                                                                                                                                                                  | The attachment task stays in the `pending` state until it is deleted. The attachment task is deleted before the request responds. `GET /tasks` with the `runtime=attachment` filter reports that state.                                    |                                                                                                                                                                                                                                                           |                                                                                                                                                              |
| 3      | The network is a Swarm-scoped network of a node-local driver other than `host` ([*SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT*](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT)). The network's driver is built in, or is a managed plugin that the container's node has enabled. The driver on the container's node cannot create the network with its configuration on the node. The case of the network is not case 1. Examples are a parent interface that the node does not have, and a subnet that overlaps a subnet of another network of the node. |                                                                                                                                                                                                                                            |                                                                                                                                                                                                                                                           | After each of the two requests is sent, the node's daemon log has an entry at the error level whose message is `fatal task error`.                           |

*End of expectation SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT*

<a id="SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT"></a>

**Expectation (defect) SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT**: After an attachment times out, the next start or connect responds 404 at once

*Observed from:* api:mgr, api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Narrows:* [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-ENC-NO-XFRM-CTR-START-HTTP500), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCOPED-ATTACH-DRAINED-HTTP500](#SWARM-SCOPED-ATTACH-DRAINED-HTTP500), [SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE](#SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT), [SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT](#SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG](#SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG), [SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500), [SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500](#SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500), [SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500), [SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID) · *Concerns:* [SWARM-NETGW-NO-BR-NETFILTER-START](network-common.md#SWARM-NETGW-NO-BR-NETFILTER-START), [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-SCOPED-ATTACH-DRAINED](#SWARM-SCOPED-ATTACH-DRAINED) · *Violates:* [PRIN-REPEATABLE](../../principles.md#PRIN-REPEATABLE), [REQ-SWARM-NETWORK-ATTACHABLE](#REQ-SWARM-NETWORK-ATTACHABLE)

*Applies to:* A node without a local attachment to an attachable Swarm-scoped
network N, a standalone container C on that node, and a request R of one of these
kinds, where R responded 500 after 20 seconds with `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`, and where the node's daemon has not restarted since R:

- the last `POST /containers/{id}/start` for C on the node, where C is
  created or stopped and N is its only network
- a `POST /networks/{id}/connect` to N for C on the node, where C is running
  and is not on N, and where no later connect for C on the node has the same
  `{id}` as R

For a start R, the next `POST /containers/{id}/start` for C on the node
responds 404 at once. For a connect R, the next `POST /networks/{id}/connect` for C on the node with the same `{id}` as R responds 404
at once. The message of that 404 contains `network <ref> not found`. For
a start, `<ref>` is the string by which C names N
([Attachments](README.md#swarm-network-readme-attachments) in [Swarm networking behavior specifications](README.md)). For a connect, `<ref>`
is the `{id}` of R. The next request for C on the node after that 404, of the same
kind as R and, for a connect, with the same `{id}` as R, does not respond 404 at
once. A connect for C on the node whose `{id}` names N and is not the `{id}` of
R does not respond 404 at once, where no earlier connect for C on the node with that
`{id}` responded 500 after 20 seconds.

*End of expectation SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT*

<a id="swarm-networking-overlay-networks"></a>

### Overlay networks

This subsection holds the expectations about overlay networks: their VNIs, MTUs,
addresses, VIPs and peers.

In this subsection, the network of an expectation that names none is an overlay network.

<a id="SWARM-OVL-STATIC-ADDRESS-IN-USE"></a>

**Expectation (contract) SWARM-OVL-STATIC-ADDRESS-IN-USE**: A container does not start with a static address that stays in use

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [REQ-SWARM-ATTACH-FAILURE-START](#REQ-SWARM-ATTACH-FAILURE-START), [REQ-SWARM-NETWORK-STATIC-ADDRESS](#REQ-SWARM-NETWORK-STATIC-ADDRESS) · *Exact form:* [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)

*Applies to:* A created or stopped container with a static IPv4 address on an
attachable overlay, where that address is in use on the overlay from when the start
is sent until it responds

`POST /containers/{id}/start` responds with a 4xx or 5xx status.

*End of expectation SWARM-OVL-STATIC-ADDRESS-IN-USE*

<a id="SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500"></a>

**Expectation (defect) SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500**: A static address in use responds 500 after 20 seconds

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux, windows

*Exact form of:* [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)) · *Concerns:* [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE), [REQ-API-ERROR-STATUS](../../api/api-common.md#REQ-API-ERROR-STATUS)

*Applies to:* A created or stopped container with a static IPv4 address on an
attachable overlay, where that address is in use on the overlay from when the start
is sent until it responds

`POST /containers/{id}/start` responds 500 after 20 seconds. The response's
message contains `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`.

*End of expectation SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500*

<a id="SWARM-OVL-ATTACH-FAILURE-TIMEOUT"></a>

**Expectation (defect) SWARM-OVL-ATTACH-FAILURE-TIMEOUT**: Attachment failures that the network decides time out

*Observed from:* api:mgr, api:wkr, log · *Depends on:* none · *Platforms:* linux, windows

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Narrows:* [SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC](network-common.md#SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC), [SWARM-SCOPED-ATTACHABLE-STANDALONE](#SWARM-SCOPED-ATTACHABLE-STANDALONE), [SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI](#SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)), A connect by the Swarm network's full ID beside a same-named local network responds 500 ([SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500)), A start of a container naming the Swarm network by ID responds 500 ([SWARM-SCOPED-NAME-COLLISION-START-BY-ID](#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)) · *Concerns:* [SWARM-OVL-STATIC-ADDRESS-IN-USE](#SWARM-OVL-STATIC-ADDRESS-IN-USE), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE), [SWARM-SCALE-UNALLOCATABLE-CTR-START](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START) · *Concerned by:* [SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED](#SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE), [REQ-API-ERROR-STATUS](../../api/api-common.md#REQ-API-ERROR-STATUS)

*Applies to:* A node whose availability is `active`, an attachable overlay
network, for the start, a created or stopped standalone container on that node and
on the network, and, for the connect, a running standalone container on that node
that is not attached to the network

In each case that the table of this expectation lists, each of these requests on
that node waits 20 seconds:

- `POST /containers/{id}/start` for the created or stopped container
- `POST /networks/{id}/connect` to the network for the running container

Each of the two requests then responds 500 with `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`. The 20-second wait and the 500 response do not apply to these
requests, whose responses other items state:

- the start in case 2 for a static IPv4 address in use
  ([*SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500*](#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500))
- the start in case 2 for a static IPv4 address outside the network's subnets, on a
  node without a local attachment to the network
  ([*SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED*](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED))
- the start in case 3 ([*SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500*](swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500))

For each case, the table also states what happens to the attachment task, the
`Status.Err` of the attachment task, and where the failure is reported.
An empty cell states nothing about its case. The request, or the state of the
network that it names, decides each of these cases.

| Case   | The attachment fails when                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | The attachment task                                                                                                                                                                                                                        | `Status.Err` of the attachment task                                                                                                                                                                                                                                                                                | Where the failure is reported                                                                                                                                                                                                                                                                                                                                                     |
|--------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 1      | The network is an overlay network created with `ConfigFrom`, and neither case 2 nor case 3 holds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | After the container's node rejects the attachment task and until the task is deleted, `GET /tasks` with the `runtime=attachment` filter lists the attachment task as rejected. The attachment task is deleted before the request responds. | After the container's node rejects the attachment task and until the task is deleted, the `Status.Err` of the attachment task contains the error that a service's task gets for the same cause. That error is `user-specified configurations are not supported if the network depends on a configuration network`. | After the attachment task is deleted, no response of the Engine API reports the error that the task's `Status.Err` contained as the error of the attachment task, of the request, or of the container that the request names. After each of the two requests is sent, the node's daemon log has an entry at the error level that contains that error.                             |
| 2      | An address that the start requests on the network, or that the connect requests, is not available on the network from when the request is sent until it responds. For an IPv6 address, case 2 holds only where the request requests no IPv4 address on the network, or an IPv4 address that the request requests is not available on the network from when the request is sent until it responds. Case 2 holds whether or not the node has a local attachment to the network, and whether or not the network was created with `ConfigFrom`. The subnets of an overlay network created with `ConfigFrom` are the subnets that its allocation gives it. | The attachment task stays in the `new` state until it is deleted. The attachment task is deleted before the request responds. `GET /tasks` with the `runtime=attachment` filter reports that state.                                        | The `Status.Err` of the attachment task is empty until the task is deleted.                                                                                                                                                                                                                                        | After each of the two requests is sent, the leader manager's log has an entry at the error level that contains `task allocation failure`. Such an entry gives, in a field, the error of the allocation. The responses to the two requests do not contain that error. The daemon log of a node other than the leader manager has no entry, at any level, that contains that error. |
| 3      | The network cannot be allocated from when the request is sent until it responds. Case 3 holds whether or not the network was created with `ConfigFrom`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | The attachment task stays in the `new` state until it is deleted. The attachment task is deleted before the request responds. `GET /tasks` with the `runtime=attachment` filter reports that state.                                        | The `Status.Err` of the attachment task is empty until the task is deleted.                                                                                                                                                                                                                                        | After each of the two requests is sent, the leader manager's log has an entry at the error level that contains `task allocation failure`. Such an entry gives, in a field, the error of the allocation. The responses to the two requests do not contain that error. The daemon log of a node other than the leader manager has no entry, at any level, that contains that error. |

*End of expectation SWARM-OVL-ATTACH-FAILURE-TIMEOUT*

<a id="SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED"></a>

**Expectation (defect) SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED**: With an available static IPv4 address, a static IPv6 address is ignored

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)) · *Concerns:* [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT) · *Violates:* [REQ-SWARM-NETWORK-STATIC-ADDRESS](#REQ-SWARM-NETWORK-STATIC-ADDRESS)

*Applies to:* A node whose availability is `active`, an attachable overlay network
N, and a created or stopped standalone container C on that node and on N, with a
static IPv4 address on N that is available on N, and a static IPv6 address on N that
is not available on N, from when the start is sent until it responds

`POST /containers/{id}/start` for C on that node responds 204. `GET /containers/{id}/json` for C then reports, in C's entry for N in
`NetworkSettings.Networks`, an `IPAMConfig` that gives C's
static IPv4 address and no `IPv6Address`.

*End of expectation SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED*

<a id="SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED"></a>

**Expectation (defect) SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED**: On an unattached node, a start with an off-subnet address responds 500 after 20 seconds

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux, windows

*Exact form of:* [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)) · *Concerns:* [SWARM-OVL-STATIC-ADDRESS-OUTSIDE](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE), [PRIN-FAIL-FAST](../../principles.md#PRIN-FAIL-FAST), [REQ-API-ERROR-STATUS](../../api/api-common.md#REQ-API-ERROR-STATUS)

*Applies to:* An attachable overlay, and a node without a local attachment to it

On that node, `POST /containers/create` for a container on the overlay, with
a static IPv4 address outside the overlay's subnets, responds 201. `POST /containers/{id}/start` for that container then responds 500 after 20 seconds,
whether or not the node has a local attachment to the overlay when the start is
sent. The message of that response contains `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`.

*End of expectation SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED*

<a id="SWARM-OVL-STATIC-ADDRESS-OUTSIDE"></a>

**Expectation (contract) SWARM-OVL-STATIC-ADDRESS-OUTSIDE**: A static address outside the overlay's subnets is refused at create or start

*Observed from:* api:mgr, api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [PRIN-FAILS-CLOSED](../../principles.md#PRIN-FAILS-CLOSED), [REQ-SWARM-ATTACH-FAILURE-START](#REQ-SWARM-ATTACH-FAILURE-START) · *Exact form:* [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED)

*Applies to:* An attachable overlay, and any node of the Swarm

On that node, `POST /containers/create` for a container on the overlay, with
a static IPv4 address outside the overlay's subnets, responds with a 4xx or 5xx
status. Or `POST /containers/create` responds 201, and `POST /containers/{id}/start` for that container then responds with a 4xx or 5xx status.

*End of expectation SWARM-OVL-STATIC-ADDRESS-OUTSIDE*

<a id="SWARM-OVL-IPRANGE"></a>

**Expectation (contract) SWARM-OVL-IPRANGE**: Addresses that are not static stay inside the subnet's IPRange

*Observed from:* api:mgr, api:wkr · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-SWARM-NETWORK-STATIC-ADDRESS](#REQ-SWARM-NETWORK-STATIC-ADDRESS), [REQ-SWARM-NETWORK-SUBNET-CONFIG](#REQ-SWARM-NETWORK-SUBNET-CONFIG) · *Exact form:* [SWARM-OVL-IPRANGE-GATEWAY](#SWARM-OVL-IPRANGE-GATEWAY) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Within:* [SWARM-CEIL-ALLOCATION](README.md#SWARM-CEIL-ALLOCATION)

*Applies to:* An overlay network with a subnet that has an `IPRange`

Every task address, VIP and node load-balancer address in that subnet is inside that
`IPRange`. A task address is an address of a task other than an
attachment task ([Terms of a Swarm](README.md#swarm-network-readme-terms-of-a-swarm) in [Swarm networking behavior specifications](README.md)). The
address in that subnet of each standalone container that is on the network and does
not request a static address is inside that `IPRange` too. `GET /tasks` reports the task addresses in the network attachments of each task other
than an attachment task. `GET /services/{id}` reports the VIPs in
`Endpoint.VirtualIPs`. `GET /networks/{id}` on a node with a
local attachment to the network reports the addresses of that node's endpoints in
`Containers`. Those endpoints include the endpoints of that node's tasks,
the endpoints of that node's standalone containers and that node's load-balancer
endpoint. When the request that created the network gave no `Gateway` for
the subnet, the `Gateway` that `GET /networks/{id}` on a manager
reports for the subnet is inside that `IPRange` too. Any
`Gateway` of that subnet, whether the create request gave it or the
manager chose it, is not a task address, VIP or node load-balancer address in that
subnet. Such a `Gateway` is also not the address in that subnet of a
standalone container that is on the network and does not request a static address.

*End of expectation SWARM-OVL-IPRANGE*

<a id="SWARM-OVL-IPRANGE-GATEWAY"></a>

**Expectation (detector) SWARM-OVL-IPRANGE-GATEWAY**: Without a Gateway, the gateway is the lowest assignable IPRange address

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Exact form of:* [SWARM-OVL-IPRANGE](#SWARM-OVL-IPRANGE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Within:* [SWARM-CEIL-ALLOCATION](README.md#SWARM-CEIL-ALLOCATION)

*Applies to:* A subnet for which the create request of its overlay network gave an
`IPRange` and no `Gateway`

The `Gateway` that `GET /networks/{id}` on a manager reports for
the subnet is the lowest address in `IPRange`, other than the subnet's
network address when the subnet is an IPv6 subnet or an IPv4 subnet with a prefix
length of 30 or less. For an IPv4 subnet with a prefix length of 31 or 32, the
network address can be the `Gateway`.

*End of expectation SWARM-OVL-IPRANGE-GATEWAY*

<a id="swarm-networking-the-ingress-network"></a>

### The ingress network

This section covers the requests that create or delete an ingress network, the requests
that name an ingress network or that need one, and which nodes list an ingress network
and set it up.

<a id="SWARM-INGRESS-DUPLICATE"></a>

**Expectation (contract) SWARM-INGRESS-DUPLICATE**: A second ingress network is refused

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-API-ERROR-STATUS](../../api/api-common.md#REQ-API-ERROR-STATUS), [REQ-SWARM-INGRESS-LEGACY-FORM](#REQ-SWARM-INGRESS-LEGACY-FORM), [REQ-SWARM-INGRESS-SINGLE](#REQ-SWARM-INGRESS-SINGLE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-INGRESS-LABEL-SECOND](#SWARM-INGRESS-LABEL-SECOND)

*Applies to:* A Swarm with an ingress network

`POST /networks/create` for a network of the `overlay` driver with
`Ingress` set and `Attachable` not set responds with a 4xx
status.

*End of expectation SWARM-INGRESS-DUPLICATE*

<a id="SWARM-INGRESS-LABEL-SECOND"></a>

**Expectation (defect) SWARM-INGRESS-LABEL-SECOND**: A labeled ingress beside a custom one is listed but not allocated

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN) · *Within:* [SWARM-CEIL-ALLOCATION](README.md#SWARM-CEIL-ALLOCATION) · *Narrows:* [SWARM-SCOPED-CREATE-ALLOCATED](#SWARM-SCOPED-CREATE-ALLOCATED) · *Concerns:* [SWARM-INGRESS-DUPLICATE](#SWARM-INGRESS-DUPLICATE) · *Violates:* [REQ-SWARM-INGRESS-SINGLE](#REQ-SWARM-INGRESS-SINGLE), [REQ-SWARM-NETWORK-SCOPE-VISIBLE](#REQ-SWARM-NETWORK-SCOPE-VISIBLE)

*Applies to:* A Swarm whose ingress network was created with `Ingress`
set, under a name other than `ingress`

`POST /networks/create` for a network of the `overlay` driver named
`ingress`, with the label `com.docker.swarm.internal` and without
`Ingress`, responds 201 with an empty `Warning`. `GET /networks` on a manager then lists two networks whose `Ingress` is true.
While the manager that was the leader when the request responded is still the leader
and its daemon does not restart, the new network is not allocated: `GET /networks/{id}` on a manager does not report its `Driver`, also after the
other ingress network is deleted.

*End of expectation SWARM-INGRESS-LABEL-SECOND*

<a id="SWARM-INGRESS-ABSENT-PUBLISH"></a>

**Expectation (contract) SWARM-INGRESS-ABSENT-PUBLISH**: Without an ingress network, ingress-mode ports are refused

*Observed from:* api:mgr · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-API-ERROR-STATUS](../../api/api-common.md#REQ-API-ERROR-STATUS), [REQ-SWARM-INGRESS-REPLACEABLE](#REQ-SWARM-INGRESS-REPLACEABLE) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](#SWARM-HOST-VXLAN)

*Applies to:* A Swarm without an ingress network, and, for the update, a service
that publishes no port in ingress mode

`POST /services/create` and `POST /services/{id}/update` with an
entry of `EndpointSpec.Ports` whose `PublishMode` is
`ingress`, is not set, or is a value that the API reference does not list respond
with a 4xx status, whether or not that entry gives a `PublishedPort`. The
create adds no service, and the update does not change the service.

*End of expectation SWARM-INGRESS-ABSENT-PUBLISH*

<a id="swarm-networking-deliberately-not-asserted"></a>

## Deliberately not asserted

- The existence, names and topology of internal sandboxes, network-namespace paths, and
  generated `veth`, bridge and VXLAN interface names, beyond what an
  expectation states.
- The order in which the daemon allocates subnets from an address pool, addresses within
  a subnet, the published ports that the daemon assigns to a service that does not set
  `PublishedPort`, and VNIs to networks created without
  `com.docker.network.driver.overlay.vxlanid_list`, beyond what an expectation
  states.
- The value of `LocalLBIndex`, an internal firewall mark that `docker network inspect --verbose` shows.
