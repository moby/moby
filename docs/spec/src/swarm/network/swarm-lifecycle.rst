#############################
 Swarm networking: lifecycle
#############################

.. scope::
    :incomplete:

    a Swarm over time and on the wire: encryption, the wire format, restarts,
    convergence, churn, exhaustion, failure reporting and the firewall state that
    belongs to Swarm and the overlay driver.

.. _swarm-lifecycle-requirements:

**************
 Requirements
**************

.. _swarm-lifecycle-rationales:

************
 Rationales
************

.. _swarm-lifecycle-encryption:

************
 Encryption
************

.. expectation:: A node removes its XFRM state for a peer that the network no longer joins
    :id: SWARM-ENC-PEER-STATE-REMOVED
    :observed_from: node
    :depends_on: os-linux
    :platforms: linux
    :refines: PRIN-NO-LEAKS
    :requires: SWARM-HOST-XFRM, SWARM-HOST-IPTABLES-COMMAND, SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL, SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL, SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL
    :within: SWARM-CEIL-REASSIGNMENT, SWARM-CEIL-REJOIN

    *Applies to:* Two Linux nodes A and B, and an encrypted overlay network to which
    each of them has a local attachment from a task or a running standalone container
    (:ref:`swarm-network-readme-attachments` in :doc:`README`), where the Swarm's
    ingress network, if the Swarm has one, is not encrypted, and where, from the
    :need:`[[title|lower]] ceiling ([[seconds]] s) <SWARM-CEIL-REASSIGNMENT>` before the
    event of the case until the last observation of the expectation, no other encrypted
    overlay network is a network to which A has a local attachment from a task or a
    running standalone container at some moment and B has such a local attachment at
    some moment

    After each of these events, A has no XFRM state whose source or destination is B's
    data-path address, and no XFRM policy whose source or destination is B's data-path
    address:

    - the end of the last task or standalone container that gives B a local attachment
      to the network, by a request that deletes, stops or disconnects it, by the exit of
      its process, or by a change of the task's desired state away from ``running``,
      where neither :api-op:`POST /swarm/leave` on B nor a stop, a kill or a start of
      B's daemon causes that end, and where, for a task, B emits the :api-event:`die`
      event of the task's container, within the :need:`[[title|lower]] ceiling
      ([[seconds]] s) <SWARM-CEIL-REASSIGNMENT>`, timed from the :api-event:`die` event
      of that standalone container or of the container of that task, or, for a request
      that disconnects a running container, from when that request responds
    - a :api-op:`DELETE /networks/{id}` for the network that succeeds, within the
      :need:`[[title|lower]] ceiling ([[seconds]] s) <SWARM-CEIL-REASSIGNMENT>` after
      the request responds
    - :api-op:`POST /swarm/leave` on B that succeeds, within the :need:`[[title|lower]]
      ceiling ([[seconds]] s) <SWARM-CEIL-REJOIN>` after the request responds
    - :api-op:`POST /swarm/leave` on A that succeeds, within the :need:`[[title|lower]]
      ceiling ([[seconds]] s) <SWARM-CEIL-REJOIN>` after the request responds

.. expectation:: Without XFRM netlink, a container on an encrypted network does not start
    :id: SWARM-ENC-NO-XFRM-CTR-START
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-ATTACH-FAILURE-START
    :pins: SWARM-HOST-XFRM

    *Applies to:* A Linux host that lacks the XFRM user netlink interface (kernel option
    :kconfig:`XFRM_USER`)

    On that host, :api-op:`POST /containers/{id}/start` for a created or stopped
    container on an attachable encrypted overlay network responds with a 4xx or 5xx
    status.

.. expectation:: Without XFRM netlink, a container start responds 500 after 20 seconds
    :id: SWARM-ENC-NO-XFRM-CTR-START-HTTP500
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :exact_form_of: SWARM-ENC-NO-XFRM-CTR-START
    :pins: SWARM-HOST-XFRM
    :concerns: SWARM-ENC-NO-XFRM-CTR-START
    :violates: PRIN-ERRORS-ACTIONABLE

    *Applies to:* A Linux host that lacks the XFRM user netlink interface (kernel option
    :kconfig:`XFRM_USER`)

    On that host, :api-op:`POST /containers/{id}/start` for a created or stopped
    container on an attachable encrypted overlay network responds 500 after 20 seconds,
    with :api-error:`attaching to network failed, make sure your network options are
    correct and check manager logs: context deadline exceeded`.

.. expectation:: Without XFRM netlink, a connect to an encrypted network times out
    :id: SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT
    :observed_from: api:mgr, api:wkr, log
    :depends_on: none
    :platforms: linux
    :pins: SWARM-HOST-XFRM
    :concerns: SWARM-ENC-NO-XFRM-CTR-START
    :violates: PRIN-ERRORS-ACTIONABLE

    *Applies to:* A Linux host that lacks the XFRM user netlink interface (kernel option
    :kconfig:`XFRM_USER`) and whose availability is ``active``, and an allocated,
    attachable encrypted overlay network that was not created with
    :api-field:`ConfigFrom`

    On that host, :api-op:`POST /networks/{id}/connect` to the network for a running
    container, where each address that the connect requests, if it requests any, is
    available on the network, responds 500 after 20 seconds with :api-error:`attaching
    to network failed, make sure your network options are correct and check manager
    logs: context deadline exceeded`. For that connect, and for :api-op:`POST
    /containers/{id}/start` on that host for a standalone container on the network whose
    static addresses on the network, if it has any, are available on the network, all of
    these hold:

    - From when the host rejects the request's attachment task until the task is
      deleted, :api-op:`GET /tasks` with the :api-query:`runtime=attachment` filter
      lists the task as rejected, with a :api-field:`Status.Err` that contains
      :api-error:`cannot join secure network: required modules to install IPSEC rules
      are missing on host`.
    - The attachment task is deleted before the request responds.
    - After the request is sent, the host's daemon log has an entry at the error level
      that contains :api-error:`cannot join secure network: required modules to install
      IPSEC rules are missing on host`.

.. _swarm-lifecycle-wire-format-interop:

***********************
 Wire format & interop
***********************

This section groups the expectations by the kind of overlay network that they apply to.

Two nodes of a Swarm :dfn:`interact` in an expectation when the statement of that
expectation is about any of these:

- traffic that one of the two nodes sends to the other
- encryption keys or security associations that one of the two nodes keeps for traffic
  to the other
- a lookup, by a container on one of the two nodes, of a name whose workload is on the
  other

.. _swarm-lifecycle-all-overlay-networks:

All overlay networks
====================

.. _swarm-lifecycle-cleartext-overlay-networks:

Cleartext overlay networks
==========================

.. _swarm-lifecycle-encrypted-overlay-networks:

Encrypted overlay networks
==========================

.. _swarm-lifecycle-failure-lifecycle:

*********************
 Failure & lifecycle
*********************

This section covers restarts and what a killed daemon left, convergence, churn, scale
and exhaustion, a switch of the firewall backend, failure reporting, and node
partitions.

.. limit::

In an expectation about a node partition, an end of the traffic on the side without the
managers' quorum is a standalone container.

.. _swarm-lifecycle-restart-and-reclamation:

Restart and reclamation
=======================

This section covers restarts of a node's daemon and what a killed daemon left.
:ref:`readme-daemon-restarts` in :doc:`../../README` says which objects a killed daemon
left. :ref:`network-readme-objects-across-a-restart` in :doc:`../../network/README` and
:ref:`swarm-network-readme-objects-across-a-restart` in :doc:`README` say what tells a
namespace, an HNS network and a device in the namespace of an overlay network apart.

:ref:`swarm-lifecycle-firewall-backend-transition` covers a restart that changes the
node's firewall backend.

.. _swarm-lifecycle-convergence:

Convergence
===========

This subsection covers how the overlay data path converges after a change: an address
that moves to another endpoint, a task that a task on another node replaces, a node
partition and its end, a node that leaves or rejoins the Swarm, and a rolling update.

During a node partition, consider each network to which nodes of both sides have a local
attachment. A side has :dfn:`declared the other side's nodes failed` from the moment
when, for every such network, no node of that side lists any node of the other side in
:api-field:`Peers` in :api-op:`GET /networks/{id}`.

.. _swarm-lifecycle-churn:

Churn
=====

.. expectation:: When a racing delete succeeds, the container start responds 4xx or 5xx
    :id: SWARM-CHURN-DELETE-CTR-START-REFUSED
    :observed_from: api:mgr, api:active
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-SWARM-ATTACH-FAILURE-START

    *Applies to:* A created or stopped standalone container on a Swarm-scoped attachable
    network

    :api-op:`DELETE /networks/{id}` on a manager for that network races :api-op:`POST
    /containers/{id}/start` for the container. When the delete responds 204, the start
    responds with a 4xx or 5xx status.

.. expectation:: When a racing delete succeeds, the container start responds 500
    :id: SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500
    :observed_from: api:mgr, api:active
    :depends_on: none
    :platforms: linux, windows
    :exact_form_of: SWARM-CHURN-DELETE-CTR-START-REFUSED
    :concerns: SWARM-CHURN-DELETE-CTR-START-REFUSED
    :violates: PRIN-ERRORS-ACTIONABLE, REQ-API-ERROR-STATUS

    *Applies to:* A created or stopped standalone container on a Swarm-scoped attachable
    network

    :api-op:`DELETE /networks/{id}` on a manager for that network races :api-op:`POST
    /containers/{id}/start` for the container. When the delete responds 204, the start
    gives one of these two responses:

    - 500 at once, with a message that contains :api-error:`network <ref> not found`
    - 500 after 20 seconds, with :api-error:`attaching to network failed, make sure your
      network options are correct and check manager logs: context deadline exceeded`

    In the response that contains :api-error:`network <ref> not found`, ``<ref>`` comes
    from the entry for the network in the :api-field:`NetworkSettings.Networks` that
    :api-op:`GET /containers/{id}/json` reports for the container just before the start
    is sent. ``<ref>`` is that entry's :api-field:`NetworkID` where it is non-empty, and
    the entry's key otherwise.

.. _swarm-lifecycle-scale-and-exhaustion:

Scale and exhaustion
====================

.. expectation:: A container start on an unallocatable network is refused
    :id: SWARM-SCALE-UNALLOCATABLE-CTR-START
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-SWARM-ATTACH-FAILURE-START

    *Applies to:* An attachable overlay network that cannot be allocated from when the
    start is sent until it responds, and a created or stopped container on that network,
    on any node

    :api-op:`POST /containers/{id}/start` for the container responds with a 4xx or 5xx
    status.

.. expectation:: A container start on an unallocatable network responds 500 after 20 s
    :id: SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux, windows
    :exact_form_of: SWARM-SCALE-UNALLOCATABLE-CTR-START
    :concerns: SWARM-SCALE-UNALLOCATABLE-CTR-START
    :violates: PRIN-ERRORS-ACTIONABLE, REQ-API-ERROR-STATUS

    *Applies to:* An attachable overlay network that cannot be allocated from when the
    start is sent until it responds, and a created or stopped container on that network,
    on any node

    :api-op:`POST /containers/{id}/start` for the container responds 500 after 20
    seconds with :api-error:`attaching to network failed, make sure your network options
    are correct and check manager logs: context deadline exceeded`.

.. _swarm-lifecycle-firewall-backend-transition:

Firewall-backend transition
===========================

A :dfn:`rolling backend switch` changes one node at a time, from either backend to the
other. For each node, the steps are these, in this order:

1. Drain the node.
2. Restart the node's daemon gracefully with the other backend once none of the node's
   tasks is running.
3. Set the node's availability to ``active`` again.

A node is :dfn:`being switched` from the request that drains it until both of these
hold:

- The node's availability is ``active`` again.
- The :need:`[[title|lower]] ceiling ([[seconds]] s) <SWARM-CEIL-REJOIN>` has passed
  from the start that it gives for the node's restart.

.. _swarm-lifecycle-failure-reporting:

Failure reporting
=================

This subsection covers how a node reports a node-local failure in the daemon log: the
level and the messages of each entry, and an entry for each new task that meets the
failure again.

.. _swarm-lifecycle-firewall-anchors-host-integration:

*************************************
 Firewall anchors & host integration
*************************************

This section covers the firewall state that belongs to Swarm and the overlay driver.

.. _swarm-lifecycle-nftables:

nftables
========

.. _swarm-lifecycle-iptables:

iptables
========

.. _swarm-lifecycle-cross-generation-cleanup:

Cross-generation cleanup
========================

:ref:`network-readme-firewall-backends` in :doc:`../../network/README` defines a
generation and a previous generation. :ref:`bridge-networking-cross-generation-cleanup`
in :doc:`../../network/bridge-networking` gives the daemon-wide expectations. The
expectations here cover state that belongs to Swarm and the overlay driver.
