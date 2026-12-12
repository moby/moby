####################################
 Networking behavior specifications
####################################

Each document here specifies a part of Moby's networking. This document gives the
conventions of the networking specs. The rules for writing the networking specs are in
:doc:`../authoring` and :doc:`authoring`. This document covers these documents:

.. spec-documents::

Each of these documents is a spec of its own. :doc:`../swarm/network/README` gives the
Swarm networking specs.

.. _network-readme-traffic:

*********
 Traffic
*********

Other limits of an expectation about traffic are in :ref:`network-readme-limits`.

A :dfn:`port` is a TCP, UDP or SCTP port. Its number is from 1 to 65535.

A :dfn:`flow` is a TCP connection, an SCTP association or a UDP flow. A :dfn:`UDP flow`
is the UDP datagrams in both directions between one address and port and another address
and port, where each datagram is sent within 5 seconds of the datagram before it,
whichever direction each of the two goes.

:dfn:`Traffic from a sender to a destination` is traffic that the sender starts: a TCP
connection, an SCTP association or a UDP flow that the sender opens. A reply to traffic
that the destination started is part of the traffic from the sender to the destination
only where the expectation says so.

A TCP connection or SCTP association has a :dfn:`gap in delivery` longer than 1 second
when data written to the connection or association has not arrived 1 second after the
data was written, retransmissions included. UDP traffic has such a gap when datagrams of
it sent more than 1 second apart, and every datagram of it sent between them, are all
lost.

Traffic :dfn:`reaches` a destination when the destination receives the traffic within 5
seconds of the send. A response from the destination that arrives within 5 seconds of
the send shows that the traffic reached it. A TCP connection or SCTP association reaches
a destination when it is established within 5 seconds, with the protocol's own
retransmissions. UDP traffic reaches a destination when datagrams of the traffic reach
the destination and the traffic has no gap in delivery longer than 1 second. A :dfn:`new
connection` is a TCP connection or an SCTP association that the sender opens, or the UDP
traffic that the sender sends to an address and port. An expectation that says that
traffic reaches a destination throughout an interval holds when every new connection
that the sender sends to the destination in that interval reaches the destination.

Traffic does not reach a destination when, and only when, the destination does not
receive the traffic within 5 seconds of the send.

A node, a firewall, or a table, chain or rule of a firewall, :dfn:`drops` traffic when
it stops the traffic before the traffic reaches its destination, so that the traffic
does not reach the destination. It does not drop traffic that it passes, also where
something else then stops that traffic. What the sender gets back does not change either
verdict.

A destination other than a published port :dfn:`does not answer` when, and only when,
traffic to it gets a rejection or gets no response within 5 seconds. A :dfn:`rejection`
is a TCP reset or an ICMP unreachable error. The networking specs reserve the word
"rejection" for traffic.

.. limit::

An expectation about the ports at an address is about TCP, UDP and SCTP traffic.
Examples are an expectation that says that traffic reaches a container's published ports
and not its other ports, and one that says that traffic does not reach a container on
any port. Such an expectation states nothing about traffic without ports, such as ICMP.

.. _network-readme-published-ports:

Published ports
===============

A container's :dfn:`published port` is a port of the container for which its
:api-field:`HostConfig.PortBindings` has a binding, whatever the binding's
:api-field:`HostPort`. The :dfn:`target port` of a container's published port is that
port of the container. Where an expectation says that a container's
:api-field:`HostConfig.PortBindings` :dfn:`maps a port` of the container to a host port,
a binding of that port has that host port as its :api-field:`HostPort`, written as one
port number. An empty :api-field:`HostPort`, or a :api-field:`HostPort` that gives a
range of ports, does not map the port to a host port in this sense.

A container :dfn:`uses a host port` while the daemon publishes a port of the container
on that host port. A process of a node uses a host port while it has a socket of the
host's network stack that is bound to that host port, whatever address the socket is
bound to. A process of a container whose network mode is ``host`` is a process of the
node. A host port is a port, so that a container or a process that uses TCP port 8080
does not use UDP port 8080.

A :dfn:`published port answers` when a connection to it reaches a container that the
port is published for. Where the userland proxy relays a connection to a published port,
the connection reaches a container only when the proxy's own connection to the container
reaches the container (:ref:`network-readme-traffic`). For TCP and SCTP, the proxy's
connection reaches the container only when it is established within 5 seconds of the
client's send. A published port answers throughout an interval when traffic to it
reaches, throughout that interval, a container that the port is published for
(:ref:`network-readme-traffic`). An expectation that says that traffic to a published
port reaches a container that the port is published for says that the port answers.

A published port does not answer when, and only when, traffic to the port gets a
rejection or gets no response within 5 seconds (:ref:`network-readme-traffic`), and no
container receives any of that traffic. A TCP or SCTP connection that the userland proxy
accepts gets a response, also where the proxy's own connection does not reach a
container.

.. limit::

An expectation about a published port holds where a process in the container listens on
the port's target port, with the port's protocol, whenever the container runs. Where an
action of the expectation stops the container, the expectation also holds after the
container stops.

An expectation about a port that a container publishes without a host address holds
while no bridge network of the container has a
:drvopt:`com.docker.network.bridge.host_binding_ipv4` other than ``0.0.0.0`` in the
:api-field:`Options` that :api-op:`GET /networks/{id}` reports for the network.

:ref:`network-readme-limits` gives the other limits of an expectation about a published
port.

.. _network-readme-networks:

**********
 Networks
**********

.. _network-readme-networks-and-interfaces:

Networks and interfaces
=======================

A :dfn:`user-defined network` is a network that :api-op:`GET /networks` with the filter
:api-query:`type=custom` lists. A :dfn:`predefined network` is a network that
:api-op:`GET /networks` with the filter :api-query:`type=builtin` lists.

A :dfn:`container's networks` are the networks that :api-op:`GET /containers/{id}/json`
reports for the container in :api-field:`NetworkSettings.Networks`. A container is
:dfn:`attached to a network`, or on the network, while the network is one of the
container's networks.

A container's :dfn:`egress` is the traffic that the container sends by its default route
for the traffic's IP version.

A container's :dfn:`gateway endpoint` for an IP version is its endpoint that gives it
its default route for that IP version, if it has such a route.

A bridge network's :dfn:`gateway mode` for IPv4 is the value of
:drvopt:`com.docker.network.bridge.gateway_mode_ipv4` that :api-op:`GET /networks/{id}`
reports in the network's :api-field:`Options`. Its gateway mode for IPv6 is the value of
:drvopt:`com.docker.network.bridge.gateway_mode_ipv6` there.

A container has :dfn:`external access` when its default route is on a network that is
not ``internal`` and replies to its egress traffic reach the container.

A :dfn:`container's addresses` on a network are the addresses that :api-op:`GET
/containers/{id}/json` reports for that network in :api-field:`NetworkSettings.Networks`
as :api-field:`IPAddress` and as :api-field:`GlobalIPv6Address`. A container's addresses
are its addresses on each of its networks.

A response :dfn:`reports a container's endpoint` on a network when the response's entry
for that network in the container's :api-field:`NetworkSettings.Networks` has a
non-empty :api-field:`EndpointID`.

A :dfn:`container's interface` on a network is the interface that the daemon adds to the
container's network namespace when the daemon attaches the container to that network.

A :dfn:`valid interface name` is a name of 1 to 15 bytes, other than ``.`` and ``..``,
that contains none of these bytes: 0x00, ``/``, ``:``, 0x09 to 0x0D, 0x20 and 0xA0.

.. _network-readme-drivers-and-scopes:

Drivers and scopes
==================

A :dfn:`node-local driver` is :driver:`bridge`, :driver:`host`, :driver:`ipvlan`,
:driver:`macvlan`, or a driver of a managed plugin that reports the scope ``local``.

A :dfn:`Swarm-scoped network` is a network that the Swarm managers keep, and so a Swarm
object (:ref:`readme-terms-and-outcomes` in :doc:`../README`). A Swarm-scoped network of
a node-local driver is one that is created with :api-field:`Scope` set to ``swarm``
(:cli-flag:`--scope swarm`). A network created with :api-field:`ConfigOnly` set is not a
Swarm-scoped network and not a Swarm object, also where its create request sets
:api-field:`Scope` to ``swarm``. No network is Swarm-scoped on a daemon that is not in a
Swarm. :ref:`swarm-network-readme-attachments` in :doc:`../swarm/network/README` defines
"a node's local attachment" to a Swarm-scoped network.

The :driver:`host` driver has the predefined network :network:`host` on each node.

.. limit::

A requirement or an expectation about the networks of a driver, or about a request to
create one, covers neither of these:

- a network created with :api-field:`ConfigOnly` set
- a request for another network of the host driver

.. _network-readme-objects-across-a-restart:

Objects across a restart
========================

Across a restart of the daemon (:ref:`readme-daemon-restarts` in :doc:`../README`), the
inode of a network namespace's namespace file tells that namespace apart from every
other namespace. The ID of an HNS network tells that HNS network apart from every other
HNS network. A network namespace that the daemon created :dfn:`remains` while, and only
while, a mount of it remains in the mount namespace that the daemon runs in.

The daemon :dfn:`restores` a network, an endpoint or a port binding when the daemon sets
up that object again during its start, before its API responds. That includes an object
that the daemon removes later in the same start, such as an endpoint and the port
bindings of a container that the daemon stops at its start.

.. _network-readme-names:

*******
 Names
*******

Other limits of an expectation about a name are in :ref:`network-readme-limits`.

.. _network-readme-names-and-records:

Names and records
=================

The :dfn:`embedded resolver` is the DNS server that the daemon runs for a container. The
:dfn:`querying container` is the container that sends a DNS query to the embedded
resolver.

On a Windows node, a container sends a query to the embedded resolver when it sends the
query to the gateway address of a subnet of one of its :driver:`nat` networks that was
created without :drvopt:`com.docker.network.windowsshim.disable_gatewaydns` set to true.

A name :dfn:`resolves` to an address when the embedded resolver answers a DNS query for
the name with that address.

In :dns-name:`<name>.<network>`, ``<name>`` stands for a name and ``<network>`` for the
name of a network. Both are placeholders, not literal text.

The embedded resolver :dfn:`has records` for a name on a network when an endpoint on
that network has that name. An :dfn:`endpoint's names` are its container's name, short
ID and hostname, and its network aliases. On a Linux node, the names of an endpoint on
the default bridge are instead the names, if any, that
:api-field:`NetworkSettings.Networks.bridge.DNSNames` lists for its container. An
endpoint also has every name that differs from one of the endpoint's other names only in
the case of its letters.

.. limit::

An expectation about a reverse lookup holds for an address that, on the querying
container's networks, only one endpoint has.

An expectation about a name holds for a name that is not a :api-field:`Links` alias of
the querying container. For a :dns-name:`<name>.<network>` query, such an expectation
holds where ``<name>`` is not a :api-field:`Links` alias of the querying container.

An expectation about a name holds where the endpoints on the querying container's
networks that have that name, if any, are all on one network. Where the expectation
names endpoints that have the name, it holds where no other endpoint on the querying
container's networks has that name.

.. _network-readme-nameservers-and-dns-options:

Nameservers and DNS options
===========================

A container's :dfn:`upstream nameservers` are the nameservers, other than the embedded
resolver itself, that the embedded resolver forwards the container's queries to.

The :dfn:`host's` :file:`resolv.conf` is :file:`/etc/resolv.conf`, also on a host that
runs systemd-resolved. An expectation that takes nameservers, search domains or options
from the host's :file:`resolv.conf` takes them from that file as the file is when the
daemon last wrote the container's :file:`/etc/resolv.conf`.

A container's :dfn:`DNS options` are the options that the container was created with. If
the container was created without DNS options, its DNS options are the daemon's
:daemon-json:`dns-opts`. The :dfn:`options in effect` are the container's DNS options
when the container has any. Otherwise, they are the options in the host's
:file:`resolv.conf`.

.. _network-readme-settings-and-scope:

********************
 Settings and scope
********************

.. _network-readme-settings:

Settings
========

The implementation settings of the networking specs, besides those of
:ref:`readme-daemon-settings` in :doc:`../README`, are these:

.. vocabulary:: implementation_settings
    :subsystem: network

The behavior settings of the networking specs, besides those of
:ref:`readme-daemon-settings` in :doc:`../README`, are these:

.. vocabulary:: behavior_settings
    :subsystem: network

The optional host service of the networking specs (:ref:`readme-baseline` in
:doc:`../README`) is firewalld.

.. _network-readme-firewall-backends:

Firewall backends
-----------------

The :dfn:`iptables backend` means that the daemon's :daemon-json:`firewall-backend` is
``iptables``, the default. The :dfn:`nftables backend` means that the daemon's
:daemon-json:`firewall-backend` is ``nftables``.

A :dfn:`generation` is the firewall state that one release creates under one firewall
backend. A :dfn:`previous generation` is a generation that a daemon left on the node
before the current start of the daemon. The expectations of a section with the title
"Cross-generation cleanup" are about state that the previous daemon of a start left on
the node (:ref:`readme-releases` in :doc:`../README`).

.. _network-readme-firewalld:

firewalld
---------

In the :dfn:`firewalld configuration of an expectation`, firewalld's default zone
applies to the node's interfaces. Otherwise, firewalld's configuration is the one that
:ref:`readme-baseline` in :doc:`../README` gives an optional host service.

.. limit::

Where an expectation holds on a node where firewalld runs, the expectation holds there
with the firewalld configuration of the expectation and the firewalld configuration that
the daemon programs. :ref:`network-readme-firewalld-events` says which firewalld
reloads, starts and stops an expectation covers, and how an expectation about such an
event is timed.

.. _network-readme-limits:

Limits
======

This document states these limits (:ref:`readme-limits` in :doc:`../README`):

- An expectation about a published port, or about traffic between a container and an
  address outside the container's networks, holds where each container that the port is
  published for, and each container that is the sender or the destination of the
  traffic, is on at least one network that is not ``internal`` when the traffic is sent.
  The :network:`none` and :network:`host` networks are not ``internal``.
- An expectation about a query that the embedded resolver (:ref:`network-readme-names`)
  forwards upstream, to a nameserver outside the networks of the container that sends
  the query, holds for a container that has external access
  (:ref:`network-readme-networks-and-interfaces`).
- An expectation about the addresses that a network allocates, or about its
  :api-field:`Status.IPAM`, holds for a network that uses the default IPAM driver.
- While a container runs and has a network that is not ``internal``, an expectation
  about reaching a port that the daemon publishes for the container on a bridge network,
  at an address of the node (:ref:`network-readme-the-nodes-addresses`), holds where the
  bridge network's gateway mode for the family of that address is not ``routed``.
- An expectation that says that a published port answers holds at an address of the node
  only where the container has an address of the family of that address on the network
  of its gateway endpoint for that family
  (:ref:`network-readme-networks-and-interfaces`). For a container that has an endpoint
  on a bridge network, the expectation holds at that address only where that gateway
  endpoint is on a bridge network. In this limit, for a container that has no gateway
  endpoint for IPv6, its gateway endpoint for IPv4 takes the place of its gateway
  endpoint for IPv6.
- An expectation about a published port, or about traffic between two containers, also
  holds with :daemon-json:`userland-proxy` false, other than at an IPv6 link-local
  address of the node for an expectation that says that a published port answers
  (:ref:`bridge-networking-port-publishing` in :doc:`bridge-networking`). An example is
  an expectation about hairpin traffic to a published port. An expectation about the
  source address that a container observes does not cover an IPv6 link-local address of
  the node.
- An expectation about egress from a container on a network of a node-local driver, or
  from the containers of such a network, holds for a container whose default route for
  that traffic's IP version is through that network.
- An expectation about traffic that reaches a container on a bridge network at the
  container's IPv4 address, or that leaves the container through the network's IPv4
  gateway address, holds where the network does not have
  :drvopt:`com.docker.network.bridge.inhibit_ipv4`. That traffic includes the
  container's IPv4 egress and traffic to a published port at an IPv4 address of the
  node. It also includes traffic to a published port at an IPv6 address of the node,
  when the userland proxy relays that traffic to the container's IPv4 address.
- An expectation about a :api-op:`POST /networks/{id}/connect` request or a :cli:`docker
  network connect` command for a running container holds for a container whose
  :api-field:`HostConfig.NetworkMode` is none of ``host``, ``none`` and
  ``container:<name>``.
- An expectation covers only a container whose process does not exit between the
  earliest of the first action of the expectation, its first observation and a stop or a
  kill of the daemon that its *Applies to* paragraph states, and the last observation of
  the expectation, other than by an exit that the expectation states, that an action of
  the expectation causes, or that brings the container into a state in which the
  statement of the expectation sends a request, such as a start sent while the container
  is stopped. An action causes an exit where, because of the action, the daemon ends the
  process or sends the process a signal. A start of the container does not cause the
  exit of the process that it starts. Examples of an action that causes an exit are a
  request that stops the container, and a start of the daemon at which the daemon stops
  the container. An example of a container that such an expectation does not cover is a
  container whose command is ``true``.

The networking specs do not cover a daemon in rootless mode yet.

On a node that is a system container (:ref:`readme-baseline` in :doc:`../README`), an
expectation about traffic between the node and another node or host holds only where all
of these hold:

- Each node and host that the traffic involves has an interface that is a port of one
  Linux bridge, which is the physical network between them.
- The firewall of the host that runs the system container does not filter the traffic on
  that bridge.

.. limits::

.. _network-readme-timing:

********
 Timing
********

The timing of the effects in a Swarm is in :doc:`../swarm/README` and
:doc:`../swarm/network/README`.

.. _network-readme-firewalld-events:

firewalld events
================

.. limit::

A :dfn:`firewalld event` is a firewalld reload, firewalld starting or firewalld stopping
while the daemon runs. A firewalld event is a change whose effect holds within 30
seconds of the event. An expectation about that effect is read as an expectation that
links a 30-second ceiling timed from the event. For such an expectation, a change to
firewalld is also a later change that ends the interval in which its statement holds.
Such an expectation covers a firewalld that removes the iptables rules and chains that
the daemon created on that event, and one that keeps them. An expectation that names
none of these events does not cover them.

.. _network-readme-observed-from:

***************
 Observed from
***************

The networking specs use these vantage points, besides those of
:ref:`readme-vantage-points` in :doc:`../README`:

.. vocabulary:: observed_from
    :subsystem: network

In the networking specs, ``node`` observes from the node's host network namespace.

.. _network-readme-the-sender:

The sender
==========

In an expectation observed from ``ctr``, the :dfn:`sender` is the container that sends.
From ``node``, the sender is a process in the node's host network namespace. Otherwise,
the sender is the ``client``.

.. _network-readme-the-nodes-addresses:

The node's addresses
====================

.. limit::

Where an expectation refers to the :dfn:`node's address`, or to any address of the node,
it holds at each address that is assigned to an interface in the node's host network
namespace and that the sender can reach. A client can reach the node's addresses on the
networks that the client shares with the node. A client can also reach an address of the
node that the expectation gives the client a route to. A route that the expectation does
not name is not part of its setup. From a container, the node's addresses include the
gateway addresses of every bridge network of the node, whether or not the sending
container is attached to that network. From a container, the node's addresses do not
include a loopback address, which is the container's own. For a port published on a host
address, the node's address is that address. :ref:`network-readme-limits` gives the
limits of an expectation about a published port at an address of the node.

.. _network-readme-host-requirements:

*******************
 Host requirements
*******************

The settings that the host requirements of the networking specs use are these:

.. vocabulary:: when
    :subsystem: network

.. hostreq-coverage::

    :ref:`swarm-network-readme-host-requirements` in :doc:`../swarm/network/README`
    names the Swarm networking requirements that also cover these specs.

The tags of the host requirements of the networking specs
(:ref:`readme-host-requirements` in :doc:`../README`) are these:

.. vocabulary:: hostreq_tags
    :subsystem: network

.. toctree::
    :maxdepth: 2

    network-common
    bridge-networking
    ipvlan-networking
    container-dns
    authoring
