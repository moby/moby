################################
 Bridge networking surface area
################################

.. scope::
    :incomplete:

    the bridge network driver and the daemon's firewall integration.

The mirror of this document, :doc:`../swarm/network/bridge-networking`
(:ref:`readme-mirrors` in :doc:`../README`), covers the cases of the sections of this
document that need a Swarm. :ref:`swarm-networking-swarm-scoped-networks` in
:doc:`../swarm/network/swarm-networking` covers what is specific to Swarm-scoped bridge
networks. :ref:`swarm-network-network-common-default-gateway` in
:doc:`../swarm/network/network-common` and
:ref:`swarm-traffic-egress-the-gateway-network` in :doc:`../swarm/network/swarm-traffic`
cover what is specific to :network:`docker_gwbridge`.

.. _bridge-networking-requirements:

**************
 Requirements
**************

.. req:: Without a host address or port, a port is published on all addresses
    :id: REQ-BR-PUBLISH-DEFAULTS
    :source_kind: docs
    :source: https://docs.docker.com/engine/network/drivers/bridge/#default-host-binding-address, https://docs.docker.com/engine/daemon/ipv6/#create-an-ipv6-network, https://docs.docker.com/reference/cli/docker/container/run/#publish-all

    A mapping without a host address publishes the port on all host addresses, IPv4 and
    IPv6. A mapping without a host port gets a host port that the daemon picks at random
    from the ephemeral range. :program:`docker port` and :program:`docker inspect`
    report that host port.

.. _bridge-networking-rationales:

************
 Rationales
************

.. _bridge-networking-host-requirements:

*******************
 Host requirements
*******************

IPv6 is not a requirement: :ref:`bridge-networking-hosts-without-ipv6` states what holds
on a host without it.

.. _bridge-networking-kernel-facilities:

Kernel facilities
=================

.. hostreq:: Network namespaces, veth pairs and Linux bridges
    :id: BR-HOST-NETNS-VETH-BRIDGE
    :kind: os
    :platforms: linux
    :kernel_options: NET_NS, VETH, BRIDGE

    *Needed when:*

.. needextend:: type == "expectation" and "BR-HOST-NETNS-VETH-BRIDGE" in covered_by and ("linux" in platforms) and "BR-HOST-NETNS-VETH-BRIDGE" not in pins
    :+requires: BR-HOST-NETNS-VETH-BRIDGE

.. _bridge-networking-programs:

Programs
========

.. _bridge-networking-host-configuration:

Host configuration
==================

.. hostreq:: No other firewall table drops forwarded traffic
    :id: BR-HOST-NO-FORWARD-DROP
    :kind: config
    :platforms: linux
    :when: nftables-backend

    *Facility:* Outside the daemon's own nftables tables, no table of the host's
    firewall drops forwarded traffic of a bridge network, whatever the network's subnets
    and the addresses of its endpoints. The forwarded traffic of a bridge network is
    traffic to or from an endpoint on the network that passes the node's forward path.
    Such traffic includes egress, traffic to a published port, traffic between networks,
    and traffic within a network where the netfilter hooks for bridged traffic are
    loaded. The endpoints on :network:`docker_gwbridge` that carry the egress and the
    routing mesh of Swarm tasks are such endpoints. For example, the iptables filter
    table's :ipt-chain:`FORWARD` chain has policy ACCEPT. Policy DROP in that chain does
    not meet the requirement, also where an earlier run of the daemon with the iptables
    backend set it. firewalld's tables are not part of this requirement:
    :ref:`network-readme-firewalld` in :doc:`README` says with which firewalld
    configuration an expectation holds.

    *Needed when:*

    Without the facility, forwarded traffic that such a table drops does not reach its
    destination.

.. needextend:: type == "expectation" and "BR-HOST-NO-FORWARD-DROP" in covered_by and ("linux" in platforms) and "BR-HOST-NO-FORWARD-DROP" not in pins
    :+requires: BR-HOST-NO-FORWARD-DROP

.. _bridge-networking-firewall-anchors-host-integration:

*************************************
 Firewall anchors & host integration
*************************************

This section covers the firewall anchors and the cleanup of the firewall state of
previous generations. This section also covers the firewall backends and firewalld, and
the content of the daemon's firewall rules.

.. not a limit: defines a term

In this section, IPv4 is an :dfn:`enabled IP version` while the daemon option
:daemon-json:`iptables` is true. IPv6 is an enabled IP version while the daemon option
:daemon-json:`ip6tables` is true. Both definitions apply under either firewall backend,
and whether or not :daemon-json:`ipv6` is set.

The anchors of this spec are the :ipt-chain:`DOCKER-USER` iptables chain, and the hooks
and priorities of the bridge driver's nftables base chains. In :ipt-chain:`DOCKER-USER`,
an operator filters forwarded container traffic before the daemon's own rules. By the
hooks and priorities, an operator orders a base chain of its own before or after the
daemon's base chain on the same hook.

.. _bridge-networking-base-chain-priorities:

Base-chain priorities
=====================

.. _bridge-networking-ipt-chain-docker-user:

:ipt-chain:`DOCKER-USER`
========================

.. limit::

The expectations in this section hold under the iptables backend.

.. _bridge-networking-cross-generation-cleanup:

Cross-generation cleanup
========================

.. limit::

The expectations in this section hold for each enabled IP version.

In this section, the :dfn:`built-in chains` are the chains that iptables itself provides
in each table. Examples are the filter table's :ipt-chain:`FORWARD` chain and the nat
table's :ipt-chain:`PREROUTING` chain.

In this section, the :dfn:`firewall rules for a port binding` of a daemon are all the
rules that the daemon adds to publish the port of that binding. They include the rules
that name the binding's host port, and the rules that name only the container's address
and port, such as a rule that accepts the forwarded traffic to the container's port.

.. expectation:: A port binding of a container that the daemon stops at its start is removed
    :id: BR-CLEAN-STOPPED-AT-START
    :observed_from: node, client
    :depends_on: os-linux
    :platforms: linux
    :refines: PRIN-NO-LEAKS

    *Applies to:* A daemon with the iptables backend, and a running container C on a
    bridge network, whose restart policy is ``no`` and whose
    :api-field:`HostConfig.PortBindings` maps a port of C, on which a process of C
    listens, to a host port P, where no other container uses P, and no process of the
    node uses P other than the daemon and its userland proxy where they publish P for C

    The daemon is killed with :signal:`SIGKILL`, or is stopped while its
    :daemon-json:`live-restore` is true. The daemon then starts again with
    :daemon-json:`live-restore` false and :daemon-json:`userland-proxy` true. The
    previous daemon has any :daemon-json:`userland-proxy`, and, for a kill, any
    :daemon-json:`live-restore`. From when the daemon's API responds until a request
    that starts a container, C included, or that connects a container to a network,
    publishes P for that container with the protocol of C's port binding, all of these
    hold:

    - P does not answer, with the protocol of C's port binding, at any address of the
      node.
    - No process of the userland proxy that the previous daemon started for C runs.
    - No firewall rule for the port binding of C to P, of the previous daemon or of the
      daemon, exists on the node.

    The three conditions of that list hold whatever
    :drvopt:`com.docker.network.bridge.host_binding_ipv4` and gateway modes C's bridge
    networks have.

.. expectation:: Without the network's state, no port binding of an earlier daemon is kept
    :id: BR-CLEAN-STATE-LOST
    :observed_from: api, node
    :depends_on: os-linux
    :platforms: linux
    :refines: PRIN-NO-LEAKS

    *Applies to:* A daemon with :daemon-json:`live-restore` true,
    :daemon-json:`userland-proxy` true and the iptables backend, and a running container
    on a user-defined bridge network, whose :api-field:`HostConfig.PortBindings` maps a
    port of the container to a host port P

    The daemon is killed with :signal:`SIGKILL`, :file:`network/files/local-kv.db` in
    its data root is deleted, and the daemon starts again. No process of the userland
    proxy that a daemon on the node started for the container before the kill then runs,
    also while the container has no network that is not ``internal``. While :api-op:`GET
    /containers/{id}/json` reports no binding for the container in
    :api-field:`NetworkSettings.Ports`, no firewall rule for the port binding, of a
    daemon on the node, exists, also while the container has no network that is not
    ``internal``.

.. _bridge-networking-firewall-backend-and-firewalld:

Firewall backend and firewalld
==============================

.. _bridge-networking-rule-content:

Rule content
============

.. _bridge-networking-network-and-endpoint-options:

******************************
 Network and endpoint options
******************************

.. _bridge-networking-data-path:

***********
 Data path
***********

.. _bridge-networking-isolation:

Isolation
=========

.. limit::

In this subsection, an expectation about reaching a container's published ports at the
container's own address on a network whose gateway mode for that address's family is
``nat`` or not set holds for a container whose default route for that IP version is
through that network.

In this subsection, a container's addresses on a network
(:ref:`network-readme-networks-and-interfaces` in :doc:`README`) also include the IPv6
link-local addresses of the container's interface on the network, both the kernel's and
those in :api-field:`IPAMConfig.LinkLocalIPs`, reached with that interface as the zone.

In this subsection, a :dfn:`network without ICC` is a bridge network whose
:drvopt:`com.docker.network.bridge.enable_icc` is ``false``. The default bridge network
of a daemon with :daemon-json:`icc` false is a network without ICC. A :dfn:`network with
ICC` is a bridge network that is not a network without ICC.

.. _bridge-networking-port-publishing:

Port publishing
===============

.. expectation:: With the userland proxy, a port of an IPv4-only container answers at the node's IPv6 addresses
    :id: BR-PUB-PROXY-V6-TO-IPV4-CTR
    :observed_from: api, client
    :depends_on: os-linux
    :platforms: linux
    :refines: REQ-BR-PUBLISH-DEFAULTS

    *Applies to:* A daemon with :daemon-json:`userland-proxy` true on a node that has an
    IPv6 address, and a running container on a bridge network whose gateway mode for
    IPv4 is not ``routed`` and whose gateway mode for IPv6 is not ``routed``. The
    container's :api-field:`HostConfig.PortBindings` maps a port of the container, on
    which a process of the container listens, to a host port without a host address. The
    container's endpoint on that network has no IPv6 address and is the container's
    gateway endpoint for IPv4. The container has no gateway endpoint for IPv6.

    :api-op:`GET /containers/{id}/json` reports, for the port in
    :api-field:`NetworkSettings.Ports`, a binding whose :api-field:`HostIp` is
    ``0.0.0.0`` and a binding whose :api-field:`HostIp` is ``::``, with the same
    :api-field:`HostPort`. The port answers at that host port at each IPv6 address of
    the node.

.. expectation:: An internal-only container starts and its published ports do not answer
    :id: BR-PUB-INTERNAL-ONLY-START
    :observed_from: api, client
    :depends_on: os-linux
    :platforms: linux
    :refines: PRIN-FAITHFUL

    *Applies to:* A created or stopped container for which :api-op:`GET
    /containers/{id}/json` reports only ``internal`` bridge networks in
    :api-field:`NetworkSettings.Networks`, and whose
    :api-field:`HostConfig.PortBindings` maps a port of the container, on which the
    container's command listens once the container runs, to a host port P that no other
    container and no process of the node uses

    :api-op:`POST /containers/{id}/start` for the container responds 204. P then does
    not answer at any address of the node.

.. expectation:: A connect to a non-internal network makes the published ports answer
    :id: BR-PUB-INTERNAL-ONLY-CONNECT
    :observed_from: api, client
    :depends_on: os-linux
    :platforms: linux
    :refines: REQ-BR-PUBLISH-DEFAULTS, PRIN-FAITHFUL

    *Applies to:* A bridge network N that is not ``internal``, and a running container
    whose networks are only ``internal`` bridge networks and whose
    :api-field:`HostConfig.PortBindings` maps a port of the container, on which a
    process of the container listens, without a host address, with one host port P as
    its :api-field:`HostPort`. No other container uses P. No process of the node uses P,
    other than the daemon and its userland proxy where they publish P for the container.

    :api-op:`POST /networks/{id}/connect` to N, for the container, responds 200. P then
    answers at any address of the node.

.. expectation:: A disconnect that leaves only internal networks stops the ports answering
    :id: BR-PUB-INTERNAL-ONLY-DISCONNECT
    :observed_from: api, client
    :depends_on: os-linux
    :platforms: linux
    :refines: PRIN-FAITHFUL

    *Applies to:* A bridge network N that is not ``internal``, and a running container
    whose networks are N and one or more ``internal`` bridge networks and whose
    :api-field:`HostConfig.PortBindings` maps a port of the container, on which a
    process of the container listens, to a host port P. No other container uses P. No
    process of the node uses P, other than the daemon and its userland proxy where they
    publish P for the container.

    :api-op:`POST /networks/{id}/disconnect` from N, for the container, responds 200.
    The container's networks are then only ``internal`` bridge networks, and P does not
    answer at any address of the node while the container's networks are only
    ``internal`` bridge networks.

.. _bridge-networking-egress:

Egress
======

.. _bridge-networking-gateway-modes:

Gateway modes
=============

.. _bridge-networking-default-gateway:

Default gateway
===============

This subsection covers what is specific to the bridge driver about which endpoint gives
a container its default route, which :ref:`network-common-default-gateway` in
:doc:`network-common` covers for every network driver.

.. _bridge-networking-hosts-without-ipv6:

Hosts without IPv6
==================

.. _bridge-networking-deliberately-not-asserted:

***************************
 Deliberately not asserted
***************************

- Whether an operator's :ipt-chain:`DOCKER-USER` rules survive a firewalld reload.
