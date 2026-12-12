<!-- Code generated from src/swarm/network/swarm-lifecycle.rst by "make md". DO NOT EDIT. -->

# Swarm networking: lifecycle

Scope: a Swarm over time and on the wire: encryption, the wire format, restarts,
convergence, churn, exhaustion, failure reporting and the firewall state that
belongs to Swarm and the overlay driver.

This document is not yet complete.

<a id="swarm-lifecycle-requirements"></a>

## Requirements

<a id="swarm-lifecycle-rationales"></a>

## Rationales

<a id="swarm-lifecycle-encryption"></a>

## Encryption

<a id="SWARM-ENC-PEER-STATE-REMOVED"></a>

**Expectation (contract) SWARM-ENC-PEER-STATE-REMOVED**: A node removes its XFRM state for a peer that the network no longer joins

*Observed from:* node · *Depends on:* os-linux · *Platforms:* linux

*Refines:* [PRIN-NO-LEAKS](../../principles.md#PRIN-NO-LEAKS) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IP6TABLES-COMMAND](swarm-networking.md#SWARM-HOST-IP6TABLES-COMMAND), [SWARM-HOST-IP6TABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IP6TABLES-LEGACY-KERNEL), [SWARM-HOST-IP6TABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IP6TABLES-NFT-KERNEL), [SWARM-HOST-IPTABLES-COMMAND](swarm-networking.md#SWARM-HOST-IPTABLES-COMMAND), [SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN), [SWARM-HOST-XFRM](swarm-networking.md#SWARM-HOST-XFRM) · *Within:* [SWARM-CEIL-REASSIGNMENT](README.md#SWARM-CEIL-REASSIGNMENT), [SWARM-CEIL-REJOIN](README.md#SWARM-CEIL-REJOIN)

*Applies to:* Two Linux nodes A and B, and an encrypted overlay network to which
each of them has a local attachment from a task or a running standalone container
([Attachments](README.md#swarm-network-readme-attachments) in [Swarm networking behavior specifications](README.md)), where the Swarm's
ingress network, if the Swarm has one, is not encrypted, and where, from the
[*reassignment ceiling (300 s)*](README.md#SWARM-CEIL-REASSIGNMENT) before the
event of the case until the last observation of the expectation, no other encrypted
overlay network is a network to which A has a local attachment from a task or a
running standalone container at some moment and B has such a local attachment at
some moment

After each of these events, A has no XFRM state whose source or destination is B's
data-path address, and no XFRM policy whose source or destination is B's data-path
address:

- the end of the last task or standalone container that gives B a local attachment
  to the network, by a request that deletes, stops or disconnects it, by the exit of
  its process, or by a change of the task's desired state away from `running`,
  where neither `POST /swarm/leave` on B nor a stop, a kill or a start of
  B's daemon causes that end, and where, for a task, B emits the `die`
  event of the task's container, within the [*reassignment ceiling
  (300 s)*](README.md#SWARM-CEIL-REASSIGNMENT), timed from the `die` event
  of that standalone container or of the container of that task, or, for a request
  that disconnects a running container, from when that request responds
- a `DELETE /networks/{id}` for the network that succeeds, within the
  [*reassignment ceiling (300 s)*](README.md#SWARM-CEIL-REASSIGNMENT) after
  the request responds
- `POST /swarm/leave` on B that succeeds, within the [*node leave and rejoin
  ceiling (120 s)*](README.md#SWARM-CEIL-REJOIN) after the request responds
- `POST /swarm/leave` on A that succeeds, within the [*node leave and rejoin
  ceiling (120 s)*](README.md#SWARM-CEIL-REJOIN) after the request responds

*End of expectation SWARM-ENC-PEER-STATE-REMOVED*

<a id="SWARM-ENC-NO-XFRM-CTR-START"></a>

**Expectation (contract) SWARM-ENC-NO-XFRM-CTR-START**: Without XFRM netlink, a container on an encrypted network does not start

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux

*Refines:* [REQ-SWARM-ATTACH-FAILURE-START](swarm-networking.md#REQ-SWARM-ATTACH-FAILURE-START) · *Exact form:* [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](#SWARM-ENC-NO-XFRM-CTR-START-HTTP500) · *Pins:* [SWARM-HOST-XFRM](swarm-networking.md#SWARM-HOST-XFRM) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT](#SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT), [SWARM-ENC-NO-XFRM-CTR-START-HTTP500](#SWARM-ENC-NO-XFRM-CTR-START-HTTP500)

*Applies to:* A Linux host that lacks the XFRM user netlink interface (kernel option
`XFRM_USER`)

On that host, `POST /containers/{id}/start` for a created or stopped
container on an attachable encrypted overlay network responds with a 4xx or 5xx
status.

*End of expectation SWARM-ENC-NO-XFRM-CTR-START*

<a id="SWARM-ENC-NO-XFRM-CTR-START-HTTP500"></a>

**Expectation (defect) SWARM-ENC-NO-XFRM-CTR-START-HTTP500**: Without XFRM netlink, a container start responds 500 after 20 seconds

*Observed from:* api:active · *Depends on:* none · *Platforms:* linux

*Exact form of:* [SWARM-ENC-NO-XFRM-CTR-START](#SWARM-ENC-NO-XFRM-CTR-START) · *Pins:* [SWARM-HOST-XFRM](swarm-networking.md#SWARM-HOST-XFRM) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](swarm-networking.md#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)), A start of a container naming the Swarm network by ID responds 500 ([SWARM-SCOPED-NAME-COLLISION-START-BY-ID](swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)) · *Concerns:* [SWARM-ENC-NO-XFRM-CTR-START](#SWARM-ENC-NO-XFRM-CTR-START) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE)

*Applies to:* A Linux host that lacks the XFRM user netlink interface (kernel option
`XFRM_USER`)

On that host, `POST /containers/{id}/start` for a created or stopped
container on an attachable encrypted overlay network responds 500 after 20 seconds,
with `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`.

*End of expectation SWARM-ENC-NO-XFRM-CTR-START-HTTP500*

<a id="SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT"></a>

**Expectation (defect) SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT**: Without XFRM netlink, a connect to an encrypted network times out

*Observed from:* api:mgr, api:wkr, log · *Depends on:* none · *Platforms:* linux

*Pins:* [SWARM-HOST-XFRM](swarm-networking.md#SWARM-HOST-XFRM) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](swarm-networking.md#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)), A connect by the Swarm network's full ID beside a same-named local network responds 500 ([SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500](swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500)), A start of a container naming the Swarm network by ID responds 500 ([SWARM-SCOPED-NAME-COLLISION-START-BY-ID](swarm-networking.md#SWARM-SCOPED-NAME-COLLISION-START-BY-ID)) · *Concerns:* [SWARM-ENC-NO-XFRM-CTR-START](#SWARM-ENC-NO-XFRM-CTR-START) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE)

*Applies to:* A Linux host that lacks the XFRM user netlink interface (kernel option
`XFRM_USER`) and whose availability is `active`, and an allocated,
attachable encrypted overlay network that was not created with
`ConfigFrom`

On that host, `POST /networks/{id}/connect` to the network for a running
container, where each address that the connect requests, if it requests any, is
available on the network, responds 500 after 20 seconds with `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`. For that connect, and for `POST /containers/{id}/start` on that host for a standalone container on the network whose
static addresses on the network, if it has any, are available on the network, all of
these hold:

- From when the host rejects the request's attachment task until the task is
  deleted, `GET /tasks` with the `runtime=attachment` filter
  lists the task as rejected, with a `Status.Err` that contains
  `cannot join secure network: required modules to install IPSEC rules are missing on host`.
- The attachment task is deleted before the request responds.
- After the request is sent, the host's daemon log has an entry at the error level
  that contains `cannot join secure network: required modules to install IPSEC rules are missing on host`.

*End of expectation SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT*

<a id="swarm-lifecycle-wire-format-interop"></a>

## Wire format & interop

This section groups the expectations by the kind of overlay network that they apply to.

Two nodes of a Swarm *interact* in an expectation when the statement of that
expectation is about any of these:

- traffic that one of the two nodes sends to the other
- encryption keys or security associations that one of the two nodes keeps for traffic
  to the other
- a lookup, by a container on one of the two nodes, of a name whose workload is on the
  other

<a id="swarm-lifecycle-all-overlay-networks"></a>

### All overlay networks

<a id="swarm-lifecycle-cleartext-overlay-networks"></a>

### Cleartext overlay networks

<a id="swarm-lifecycle-encrypted-overlay-networks"></a>

### Encrypted overlay networks

<a id="swarm-lifecycle-failure-lifecycle"></a>

## Failure & lifecycle

This section covers restarts and what a killed daemon left, convergence, churn, scale
and exhaustion, a switch of the firewall backend, failure reporting, and node
partitions.

In an expectation about a node partition, an end of the traffic on the side without the
managers' quorum is a standalone container.

<a id="swarm-lifecycle-restart-and-reclamation"></a>

### Restart and reclamation

This section covers restarts of a node's daemon and what a killed daemon left.
[Daemon restarts](../../README.md#readme-daemon-restarts) in [Behavior specifications](../../README.md) says which objects a killed daemon
left. [Objects across a restart](../../network/README.md#network-readme-objects-across-a-restart) in [Networking behavior specifications](../../network/README.md) and
[Objects across a restart](README.md#swarm-network-readme-objects-across-a-restart) in [Swarm networking behavior specifications](README.md) say what tells a
namespace, an HNS network and a device in the namespace of an overlay network apart.

[Firewall-backend transition](#swarm-lifecycle-firewall-backend-transition) covers a restart that changes the
node's firewall backend.

<a id="swarm-lifecycle-convergence"></a>

### Convergence

This subsection covers how the overlay data path converges after a change: an address
that moves to another endpoint, a task that a task on another node replaces, a node
partition and its end, a node that leaves or rejoins the Swarm, and a rolling update.

During a node partition, consider each network to which nodes of both sides have a local
attachment. A side has *declared the other side's nodes failed* from the moment
when, for every such network, no node of that side lists any node of the other side in
`Peers` in `GET /networks/{id}`.

<a id="swarm-lifecycle-churn"></a>

### Churn

<a id="SWARM-CHURN-DELETE-CTR-START-REFUSED"></a>

**Expectation (contract) SWARM-CHURN-DELETE-CTR-START-REFUSED**: When a racing delete succeeds, the container start responds 4xx or 5xx

*Observed from:* api:mgr, api:active · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [REQ-SWARM-ATTACH-FAILURE-START](swarm-networking.md#REQ-SWARM-ATTACH-FAILURE-START) · *Exact form:* [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500)

*Applies to:* A created or stopped standalone container on a Swarm-scoped attachable
network

`DELETE /networks/{id}` on a manager for that network races `POST /containers/{id}/start` for the container. When the delete responds 204, the start
responds with a 4xx or 5xx status.

*End of expectation SWARM-CHURN-DELETE-CTR-START-REFUSED*

<a id="SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500"></a>

**Expectation (defect) SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500**: When a racing delete succeeds, the container start responds 500

*Observed from:* api:mgr, api:active · *Depends on:* none · *Platforms:* linux, windows

*Exact form of:* [SWARM-CHURN-DELETE-CTR-START-REFUSED](#SWARM-CHURN-DELETE-CTR-START-REFUSED) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](swarm-networking.md#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)) · *Concerns:* [SWARM-CHURN-DELETE-CTR-START-REFUSED](#SWARM-CHURN-DELETE-CTR-START-REFUSED) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE), [REQ-API-ERROR-STATUS](../../api/api-common.md#REQ-API-ERROR-STATUS)

*Applies to:* A created or stopped standalone container on a Swarm-scoped attachable
network

`DELETE /networks/{id}` on a manager for that network races `POST /containers/{id}/start` for the container. When the delete responds 204, the start
gives one of these two responses:

- 500 at once, with a message that contains `network <ref> not found`
- 500 after 20 seconds, with `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`

In the response that contains `network <ref> not found`, `<ref>` comes
from the entry for the network in the `NetworkSettings.Networks` that
`GET /containers/{id}/json` reports for the container just before the start
is sent. `<ref>` is that entry's `NetworkID` where it is non-empty, and
the entry's key otherwise.

*End of expectation SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500*

<a id="swarm-lifecycle-scale-and-exhaustion"></a>

### Scale and exhaustion

<a id="SWARM-SCALE-UNALLOCATABLE-CTR-START"></a>

**Expectation (contract) SWARM-SCALE-UNALLOCATABLE-CTR-START**: A container start on an unallocatable network is refused

*Observed from:* api:mgr, api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Refines:* [REQ-SWARM-ATTACH-FAILURE-START](swarm-networking.md#REQ-SWARM-ATTACH-FAILURE-START) · *Exact form:* [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN) · *Concerned by:* [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](swarm-networking.md#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500)

*Applies to:* An attachable overlay network that cannot be allocated from when the
start is sent until it responds, and a created or stopped container on that network,
on any node

`POST /containers/{id}/start` for the container responds with a 4xx or 5xx
status.

*End of expectation SWARM-SCALE-UNALLOCATABLE-CTR-START*

<a id="SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500"></a>

**Expectation (defect) SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500**: A container start on an unallocatable network responds 500 after 20 s

*Observed from:* api:mgr, api:wkr · *Depends on:* none · *Platforms:* linux, windows

*Exact form of:* [SWARM-SCALE-UNALLOCATABLE-CTR-START](#SWARM-SCALE-UNALLOCATABLE-CTR-START) · *Requires:* [BR-HOST-NO-FORWARD-DROP](../../network/bridge-networking.md#BR-HOST-NO-FORWARD-DROP), [NET-HOST-FIREWALL-PASSES-TRAFFIC](../../network/network-common.md#NET-HOST-FIREWALL-PASSES-TRAFFIC), [NET-HOST-NETNS](../../network/network-common.md#NET-HOST-NETNS), [SWARM-HOST-BR-NETFILTER](swarm-networking.md#SWARM-HOST-BR-NETFILTER), [SWARM-HOST-FIREWALL-CLUSTER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-CLUSTER-PORTS), [SWARM-HOST-FIREWALL-MANAGER-PORTS](swarm-networking.md#SWARM-HOST-FIREWALL-MANAGER-PORTS), [SWARM-HOST-HNS-OVERLAY](swarm-networking.md#SWARM-HOST-HNS-OVERLAY), [SWARM-HOST-IPTABLES-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-KERNEL), [SWARM-HOST-IPTABLES-LEGACY-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-LEGACY-KERNEL), [SWARM-HOST-IPTABLES-NFT-KERNEL](swarm-networking.md#SWARM-HOST-IPTABLES-NFT-KERNEL), [SWARM-HOST-NETNS-VETH-BRIDGE](swarm-networking.md#SWARM-HOST-NETNS-VETH-BRIDGE), [SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND](swarm-networking.md#SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND), [SWARM-HOST-NFTABLES-ROUTE-CHAINS](swarm-networking.md#SWARM-HOST-NFTABLES-ROUTE-CHAINS), [SWARM-HOST-VXLAN](swarm-networking.md#SWARM-HOST-VXLAN) · *Does not cover:* After an attachment times out, the next start or connect responds 404 at once ([SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT](swarm-networking.md#SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT)) · *Concerns:* [SWARM-SCALE-UNALLOCATABLE-CTR-START](#SWARM-SCALE-UNALLOCATABLE-CTR-START) · *Violates:* [PRIN-ERRORS-ACTIONABLE](../../principles.md#PRIN-ERRORS-ACTIONABLE), [REQ-API-ERROR-STATUS](../../api/api-common.md#REQ-API-ERROR-STATUS)

*Applies to:* An attachable overlay network that cannot be allocated from when the
start is sent until it responds, and a created or stopped container on that network,
on any node

`POST /containers/{id}/start` for the container responds 500 after 20
seconds with `attaching to network failed, make sure your network options are correct and check manager logs: context deadline exceeded`.

*End of expectation SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500*

<a id="swarm-lifecycle-firewall-backend-transition"></a>

### Firewall-backend transition

A *rolling backend switch* changes one node at a time, from either backend to the
other. For each node, the steps are these, in this order:

1. Drain the node.
2. Restart the node's daemon gracefully with the other backend once none of the node's
   tasks is running.
3. Set the node's availability to `active` again.

A node is *being switched* from the request that drains it until both of these
hold:

- The node's availability is `active` again.
- The [*node leave and rejoin ceiling (120 s)*](README.md#SWARM-CEIL-REJOIN) has passed
  from the start that it gives for the node's restart.

<a id="swarm-lifecycle-failure-reporting"></a>

### Failure reporting

This subsection covers how a node reports a node-local failure in the daemon log: the
level and the messages of each entry, and an entry for each new task that meets the
failure again.

<a id="swarm-lifecycle-firewall-anchors-host-integration"></a>

## Firewall anchors & host integration

This section covers the firewall state that belongs to Swarm and the overlay driver.

<a id="swarm-lifecycle-nftables"></a>

### nftables

<a id="swarm-lifecycle-iptables"></a>

### iptables

<a id="swarm-lifecycle-cross-generation-cleanup"></a>

### Cross-generation cleanup

[Firewall backends](../../network/README.md#network-readme-firewall-backends) in [Networking behavior specifications](../../network/README.md) defines a
generation and a previous generation. [Cross-generation cleanup](../../network/bridge-networking.md#bridge-networking-cross-generation-cleanup)
in [Bridge networking surface area](../../network/bridge-networking.md) gives the daemon-wide expectations. The
expectations here cover state that belongs to Swarm and the overlay driver.
