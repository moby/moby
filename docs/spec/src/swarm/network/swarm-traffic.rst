###########################
 Swarm networking: traffic
###########################

.. scope::
    :incomplete:

    traffic in a Swarm: what a container observes, reachability between containers,
    service discovery, load balancing, published ports and egress.

A service's published port (:ref:`swarm-network-readme-published-ports` in
:doc:`README`) is :dfn:`chosen` when the request that creates or updates the service
sets its :api-field:`PublishedPort`. A published port in ingress mode is
:dfn:`auto-assigned` when that request does not set its :api-field:`PublishedPort`.

.. _swarm-traffic-requirements:

**************
 Requirements
**************

.. req:: A task of a service without a network is on the node's default network
    :id: REQ-SWARM-NO-NETWORK-DEFAULT-BRIDGE
    :source_kind: issue
    :source: https://github.com/moby/moby/issues/27082: a maintainer's description of the behavior in a feature design
    :violates: PRIN-LEAST-ACCESS

    When a service names no network and publishes no port in ingress mode, its tasks are
    attached to the node's default network. On Linux, that network is the default
    bridge.

.. req:: Non-internal overlays give egress via the node, and internal ones do not
    :id: REQ-SWARM-OVERLAY-EGRESS
    :source_kind: docs
    :source: https://docs.docker.com/reference/cli/docker/network/create/#internal, https://docs.docker.com/engine/swarm/networking/#key-network-concepts, https://docs.docker.com/engine/swarm/networking/#customize-the-docker_gwbridge
    :refines: PRIN-LEAST-ACCESS

    When a container connects to an overlay, Docker also connects the container to a
    bridge network (docker_gwbridge). That bridge network gives the container external
    connectivity through the node, with masquerading. An overlay created as internal
    gives its containers no access to other networks.

.. _swarm-traffic-rationales:

************
 Rationales
************

.. _swarm-traffic-observable-state-inside-a-container:

*************************************
 Observable state inside a container
*************************************

.. _swarm-traffic-east-west-reachability:

************************
 East-west reachability
************************

.. _swarm-traffic-service-discovery:

*******************
 Service discovery
*******************

This section covers how a container in a Swarm finds services, their tasks and other
containers by name: the names that resolve to a service's VIP or to its tasks, service
aliases, how a task's health and a change to a service change the answers, and the names
that the embedded resolver forwards upstream. :ref:`network-readme-names` in
:doc:`../../network/README` and :ref:`swarm-network-readme-names` in :doc:`README` say
when a name resolves, when the embedded resolver has records for a name, and for which
addresses an expectation about a reverse lookup holds.

.. _swarm-traffic-load-balancing-east-west-vip:

********************************
 Load balancing (east-west VIP)
********************************

.. _swarm-traffic-distribution:

Distribution
============

This subsection covers how evenly a service's VIP spreads flows over the service's
running tasks.

.. _swarm-traffic-health-and-drain:

Health and drain
================

.. limit::

Every expectation in this subsection holds for flows through the service's VIP and for
flows that enter through an ingress-mode published port. In these expectations, a task's
process ignores its stop signal and keeps accepting connections until the process is
killed at the end of the stop grace period.

.. _swarm-traffic-published-ports:

*****************
 Published ports
*****************

This section covers a service's published ports in either mode: which ports a service
can publish, the defaults of their protocol and publish mode, what a client reaches
through them, how an update or a removal changes them, and their reach over IPv6 and
from the node and its containers. The :ref:`swarm-traffic-api-value-mode-ingress`
subsection covers what is specific to the routing mesh. The
:ref:`swarm-traffic-api-value-mode-host` subsection covers what is specific to
:api-value:`mode=host`.

.. limit::

For a port that a service publishes in :api-value:`mode=host`, an expectation in this
section that refers to a node's address, or to the node's addresses, without saying
which node, holds at each address of each node that runs a task of the service.

.. _swarm-traffic-hairpin:

Hairpin
=======

.. limit::

In this subsection, the node's addresses are its non-loopback IPv4 addresses.

.. _swarm-traffic-api-value-mode-ingress:

:api-value:`mode=ingress`
=========================

.. _swarm-traffic-port-allocation:

Port allocation
---------------

The :dfn:`auto-assignment range` is the set of published ports that an auto-assigned
port can get.

.. _swarm-traffic-api-value-mode-host:

:api-value:`mode=host`
======================

.. _swarm-traffic-egress-the-gateway-network:

******************************
 Egress & the gateway network
******************************

This section covers a container's egress (:ref:`network-readme-networks-and-interfaces`
in :doc:`../../network/README`) on a node in a Swarm, and the node's gateway network.

.. not a limit: defines a term

In this section, a container has :dfn:`egress to an address` when the packets of the TCP
and UDP traffic that the container sends to that address, to every port, arrive within 5
seconds at the network interface that has that address, as observed on the physical
network. The firewall of the host that has that address, and whether that host answers
the traffic, do not change that verdict. A container :dfn:`has egress` when, wherever an
address is the data-path address of another node of the Swarm whose daemon runs and only
a default route of the container covers the address, the container has egress to the
address.

.. expectation:: A container on a non-internal overlay reaches the physical network
    :id: SWARM-EGRESS-NON-INTERNAL
    :observed_from: task or ctr → underlay
    :depends_on: os-linux, os-windows
    :platforms: linux, windows
    :refines: REQ-SWARM-OVERLAY-EGRESS

    *Applies to:* A container whose networks, other than its node's gateway network and
    the ingress network, are all overlay networks, at least one of which is not
    ``internal``, on a node of a Swarm with another node whose data-path address only a
    default route of the container covers

    The container has egress.

.. expectation:: No traffic of a container on only internal overlays arrives at another node
    :id: SWARM-EGRESS-INTERNAL-ONLY
    :observed_from: task or ctr → underlay
    :depends_on: os-linux
    :platforms: linux
    :refines: REQ-SWARM-OVERLAY-EGRESS

    *Applies to:* A container whose networks are all ``internal`` overlay networks, on a
    node of a Swarm with another node

    No packet of the TCP and UDP traffic that the container sends to an address of the
    other node on the physical network arrives at the network interface that has that
    address, as observed on the physical network. The firewall of the other node does
    not change that verdict.

.. expectation:: A task of a service with no network is on the default bridge only
    :id: SWARM-EGRESS-NO-NETWORK-DEFAULT-BRIDGE
    :observed_from: api:mgr, api:wkr (on the task's node)
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-NO-NETWORK-DEFAULT-BRIDGE

    *Applies to:* A Linux node that runs a task whose :api-field:`Spec` names no
    network, of a service that had no port in ingress mode at any moment since the task
    was created, whether or not the service publishes a port in host mode

    On that node, :api-op:`GET /containers/{id}/json` for the task's container reports
    the default bridge network, :network:`bridge`, and no other network in
    :api-field:`NetworkSettings.Networks`.

.. _swarm-traffic-gateway-network:

Gateway network
===============
