##########################################
 Swarm networking behavior specifications
##########################################

Each document here specifies a part of the networking of a node in a Swarm. The Swarm
networking specs extend the networking specs of :doc:`../../network/README` to a node in
a Swarm, by the carry-over rule of :doc:`../README`. In this document, the networking
specs are the specs that :doc:`../../network/README` covers, and not the Swarm
networking specs. This document gives the conventions that only the Swarm networking
specs use. This document covers these documents:

.. spec-documents::

These documents are one spec (:ref:`swarm-network-readme-ids`). The Swarm networking
documents that mirror no document (:ref:`readme-mirrors` in :doc:`../../README`) are
these:

.. _swarm-network-readme-documents-that-mirror-none:

.. documents-mirroring-none::

.. _swarm-network-readme-swarm-scoped-networks:

***********************
 Swarm-scoped networks
***********************

.. _swarm-network-readme-drivers-overlay-and-ingress-networks:

Drivers, overlay and ingress networks
=====================================

A :dfn:`multi-host driver` is :driver:`overlay`, or a driver of a managed plugin that
reports the scope ``global`` in its capabilities.

The driver of a Swarm-scoped network (:ref:`network-readme-drivers-and-scopes` in
:doc:`../../network/README`) is a multi-host driver or a node-local driver.

A Swarm-scoped network created with :api-field:`Ingress` set is an :dfn:`ingress
network`. The network that :api-op:`POST /swarm/init` creates is a network created with
:api-field:`Ingress` set. A Swarm-scoped network named :network:`ingress` with the label
``com.docker.swarm.internal`` in :api-field:`Labels` is also an ingress network,
whatever its driver and the label's value, and also where another ingress network
existed when it was created (:need:`SWARM-INGRESS-LABEL-SECOND`).

An ingress network exists from when :api-op:`GET /networks` on a manager first lists it,
after :api-op:`POST /swarm/init` or the :api-op:`POST /networks/create` that creates the
network. The ingress network exists until the response to the :api-op:`DELETE
/networks/{id}` that deletes the network. :dfn:`The ingress network` is the ingress
network that exists in the Swarm. A Swarm is :dfn:`without an ingress network` while no
ingress network exists.

In the Swarm networking specs, an :dfn:`overlay network` is a network of the
:driver:`overlay` driver other than the ingress network.

A network is :dfn:`encrypted` when, and only when, it is a network of the
:driver:`overlay` driver and the :api-field:`Options` of the request that creates the
network have the key :drvopt:`encrypted`, whatever the value of that key. An
:dfn:`encrypted overlay network` is an overlay network that is encrypted. A
:dfn:`cleartext overlay network` is an overlay network that is not encrypted.

The entries of the :drvopt:`com.docker.network.driver.overlay.vxlanid_list` of a network
of the :driver:`overlay` driver are the parts of the option's value that its commas
separate. An empty value has one entry, which is empty. The first entry gives the
network's first IPv4 subnet its VNI, the second entry its second IPv4 subnet, and so on,
in the order of the IPv4 subnets in the :api-field:`IPAM.Config` of the request that
creates the network. A network created without an IPv4 subnet in
:api-field:`IPAM.Config` has one IPv4 subnet. An entry after the entry of the network's
last IPv4 subnet gives no subnet a VNI.

.. _swarm-network-readme-allocation:

Allocation
==========

A Swarm-scoped network is :dfn:`allocated` once :api-op:`GET /networks/{id}` on any
manager reports the network's :api-field:`Driver`. From that moment, the network is
allocated for an expectation about any manager. A Swarm-scoped network :dfn:`cannot be
allocated` while, and only while, it is a network of the :driver:`overlay` driver that
is not allocated and any of these holds:

- A VNI that the network's :drvopt:`com.docker.network.driver.overlay.vxlanid_list`
  gives to a subnet of the network is the VNI of another subnet of the network, or of an
  allocated network of the :driver:`overlay` driver other than the network.
- The network is created without a subnet and uses the default IPAM driver, and each
  subnet that has the Swarm's :api-field:`SubnetSize` as its length and that is inside a
  prefix of the Swarm's :api-field:`DefaultAddrPool` overlaps a subnet of another
  allocated network of the :driver:`overlay` driver that uses the default IPAM driver.
  That other network's subnet can be one that its create request gave.
- The network's requested subnet overlaps a subnet of another allocated network of the
  :driver:`overlay` driver, where both networks use the default IPAM driver.
- The request that creates the network gives an IPv6 subnet in :api-field:`IPAM.Config`,
  and the network uses the default IPAM driver. A network created with
  :api-field:`EnableIPv6` set and without an IPv6 subnet in :api-field:`IPAM.Config`
  does not meet this condition.
- The network uses the default IPAM driver, and two subnets that the request that
  creates the network gives in :api-field:`IPAM.Config` overlap.
- The network uses the default IPAM driver, and the request that creates the network
  gives, as the :api-field:`Gateway` of a subnet whose prefix length is 30 or less, the
  first or the last address of that subnet.
- The network's :drvopt:`com.docker.network.driver.overlay.vxlanid_list` has an entry
  that is not a string of one or more of the digits 0 to 9 with a value below
  4294967296, or gives a subnet of the network a VNI of 16777216 or more.

An example of a network that cannot be allocated and then can be is a network whose
requested subnet overlaps the subnet of another network that a :api-op:`DELETE
/networks/{id}` request then deletes.

.. _swarm-network-readme-networks-of-node-local-drivers:

Networks of node-local drivers
==============================

.. not a limit: widens the networking expectations to a Swarm-scoped network

The expectations of the networking specs that hold for a network of a node-local driver,
whether or not they name the driver, also hold for a Swarm-scoped network of that
driver. In such an expectation, a node has a Swarm-scoped network while :api-op:`GET
/networks` on the node lists the network.

.. limit::

An expectation of the networking specs about a network of a node-local driver has these
limits for a Swarm-scoped network of that driver:

- The node in an expectation is the node of the container that the expectation names.
- An expectation about two containers on the network holds for containers on the same
  node.

The :dfn:`configuration of a Swarm-scoped network` of a node-local driver on a node is
its options, its :api-field:`EnableIPv4` and :api-field:`EnableIPv6` settings and its
IPAM configuration on that node. For a network created with :api-field:`ConfigFrom`, it
is that of the config-only network that :api-field:`ConfigFrom` names on that node
(:need:`SWARM-SCOPED-CONFIG-FROM-WORKER`). For a network created without
:api-field:`ConfigFrom`, it is no options, :api-field:`EnableIPv4` true,
:api-field:`EnableIPv6` true where its create request sets :api-field:`EnableIPv6` to
``true``, and false otherwise, the default IPAM driver and no subnet.

.. not a limit: a definition

In an expectation of the networking specs that holds for a Swarm-scoped network of a
node-local driver, the network's options, its :api-field:`EnableIPv4` and
:api-field:`EnableIPv6` settings and its IPAM configuration on a node are those of the
configuration of the Swarm-scoped network on that node.

An expectation that names the configuration of a Swarm-scoped network, and an
expectation of the networking specs about a Swarm-scoped network of a node-local driver,
cover a network of a node-local driver created without :api-field:`ConfigFrom` only
where its create request gives no options, no :api-field:`IPAM.Options` and no
:api-field:`IPAM.Config`, gives no :api-field:`IPAM.Driver` other than ``default``, and
does not give :api-field:`EnableIPv4` as ``false``.

.. _swarm-network-readme-predefined-networks-and-names:

Predefined networks and names
=============================

The :dfn:`Swarm's predefined networks` are the two Swarm-scoped networks named
:network:`bridge` and :network:`host` that a manager has, whose :api-field:`Labels`
include ``com.docker.swarm.predefined``. The term "predefined network" does not include
them. In a Swarm, the :driver:`host` driver also has the Swarm's predefined
:network:`host` network.

A request that names :network:`bridge` or :network:`host`, by name or as
:api-field:`HostConfig.NetworkMode`, names the node's predefined network and not a Swarm
object, unless the request is :api-op:`GET /networks/{id}` with the query
:api-query:`scope=swarm`, or names the network among the networks of a service's task
template in :api-op:`POST /services/create` or :api-op:`POST /services/{id}/update`.

.. _swarm-network-readme-terms-of-a-swarm:

******************
 Terms of a Swarm
******************

The terms of every Swarm spec are in :ref:`swarm-readme-terms-of-a-swarm` in
:doc:`../README`.

.. _swarm-network-readme-attachments:

Attachments
===========

A node has a :dfn:`local attachment` to a network from when a running standalone
container of the node is on the network. A node also has a local attachment to each
network of a task of the node, from when :api-op:`GET /tasks` first reports the task's
:api-field:`Status.State` as ``ready``, ``starting`` or ``running``. The local
attachment lasts while that container runs or while the task is in one of those states,
and after that until the node's daemon deletes its own copy of the network. A manager
deletes its own copy too, although :api-op:`GET /networks` on the manager still lists
the network. Every local attachment of a node also ends when the node's daemon stops or
is killed. Each node of a Swarm also has a local attachment to an ingress network
created with :api-field:`Ingress` set, until the network is deleted. No node has a local
attachment to the Swarm's predefined networks
(:ref:`swarm-network-readme-swarm-scoped-networks`).

:ref:`swarm-network-readme-local-attachments-to-an-ingress-network` gives when a node's
local attachment to an ingress network starts.

For a Swarm-scoped network, the interval in which :need:`PRIN-NODE-LOCAL` lets the
network use a node-local object on a node starts with the node's local attachment to the
network. It ends when the local attachment has ended and the node's daemon has removed
what it set up for the network. After the daemon stops or is killed, the restarted
daemon removes it. A node itself uses an ingress network, for the routing of
ingress-mode ports, during its local attachment to the network.

A service :dfn:`requests an endpoint option` on a network when the
:api-field:`DriverOpts` of the network's entry in the :api-field:`Networks` of the
service's :api-field:`TaskTemplate` give the option. The options of the endpoint of the
container of a service's task on a network, such as
:drvopt:`com.docker.network.endpoint.ifname`, are the :api-field:`DriverOpts` of that
network's entry in the :api-field:`Networks` of the task's :api-field:`Spec`, as
:api-op:`GET /tasks` reports them.

A container :dfn:`names a network` by the :api-field:`NetworkID` of its endpoint
settings for the network where that :api-field:`NetworkID` is not empty and the key of
those endpoint settings is none of ``default``, the name of a predefined network of the
node, and ``container:<name>``. Otherwise, the container names the network by the key of
those endpoint settings.

.. _swarm-network-readme-endpoints-and-addresses:

Endpoints and addresses
=======================

A node's :dfn:`load-balancer endpoint` on an overlay network or an ingress network is
the endpoint that the node's daemon creates on the network for the network's load
balancing, outside every container.

A VIP :dfn:`load-balances` across a set of tasks when every task in the set receives at
least one of the flows to the VIP.

The addresses that a start of a container requests on a network are those that the
:api-field:`IPAMConfig.IPv4Address` and the :api-field:`IPAMConfig.IPv6Address` of the
container's entry for the network in :api-field:`NetworkSettings.Networks` give. The
addresses that a connect requests are those that the
:api-field:`EndpointConfig.IPAMConfig.IPv4Address` and the
:api-field:`EndpointConfig.IPAMConfig.IPv6Address` of its request give. A container's
:dfn:`static addresses` on a network are the addresses that a start of the container
requests on the network.

An address is :dfn:`in use` on a network while a running container, on any node, has
that address on the network. An address is also in use on a network while :api-op:`GET
/tasks` on a manager lists a task that has that address on the network and whose
:api-field:`Status.State` is ``new``, ``allocated``, ``pending``, ``assigned``,
``accepted``, ``preparing``, ``ready``, ``starting`` or ``running``. That task can be a
task of a service or an attachment task, also an attachment task of an earlier start or
connect of the container that requests the address. The address is in use whatever the
state of the task's container, and whether or not that container has reported healthy.
Whether an address that a start or a connect requests is in use or available is decided
without the attachment task of that start or connect, and without the endpoint that that
start or connect gives the container. An address is :dfn:`available on a network` when
the address is inside the network's subnets, is not in use on the network, and is none
of these addresses:

- the gateway address of one of the network's subnets
- the network address of one of the network's subnets
- the broadcast address of one of the network's subnets
- the virtual IP address of a service on the network
- the address of a node's load-balancer endpoint on the network

.. _swarm-network-readme-names:

Names
=====

.. _swarm-network-readme-names-and-records:

Names and records
-----------------

In the rules of :ref:`network-readme-names-and-records` in :doc:`../../network/README`,
these also hold:

- On an overlay network, the endpoint of a service's task counts as an endpoint only
  while the task is a running task (:ref:`swarm-readme-terms-of-a-swarm` in
  :doc:`../README`).
- A service's network aliases are not network aliases of its tasks' endpoints.
- An endpoint on an ingress network, and a container's endpoint on the node's gateway
  network (:need:`SWARM-NETGW-GWBRIDGE-ENDPOINT`), have no names.
- On a Windows node, a container also sends a query to the embedded resolver when it
  sends the query to the gateway address of a subnet of one of its networks of the
  :driver:`overlay` driver.

:dns-name:`<service>` is the name of a service. ``<alias>`` is one of the service's
network aliases. Where an expectation says that a name resolves to the addresses of
tasks, those addresses are the tasks' addresses on one of the overlay networks that the
querying container shares with the service. That overlay network is not the ingress
network. Those addresses are all on the same network.

.. limit::

An expectation that says that a name resolves, of a Swarm networking document that
mirrors no document (:ref:`listed in the introduction
<swarm-network-readme-documents-that-mirror-none>`), is about A queries for the name.

An expectation about a name holds where no service on the querying container's networks,
other than those that the expectation names, has that name (:ref:`network-readme-names`
in :doc:`../../network/README`).

.. _swarm-network-readme-nameservers-and-dns-options:

Nameservers and DNS options
---------------------------

For the container of a service's task, the :cli-flag:`--dns` nameservers, the search
domains and the DNS options that the container was created with are the
:api-field:`Nameservers`, :api-field:`Search` and :api-field:`Options` of the
:api-field:`DNSConfig` in the service's container spec. Where the container spec has no
:api-field:`DNSConfig`, or its :api-field:`DNSConfig` gives no value in one of those
three fields, the task's container was created without the nameservers, search domains
or DNS options of that field.

.. _swarm-network-readme-data-path:

Data path
=========

A node's :dfn:`gateway network` is the bridge network through which containers on the
node's non-internal overlays reach the physical network.

The :dfn:`inner MTU` of a container's interface on an overlay network or on an ingress
network is the MTU of that interface. ``base`` of an overlay network or of an ingress
network is the value of the network's :drvopt:`com.docker.network.driver.mtu` option, or
1500 when the option is 0 or not set.

The :dfn:`data-path port` is the :api-field:`DataPathPort` that :api-op:`GET /info` on a
manager reports in :api-field:`Swarm.Cluster`.

A node's :dfn:`data-path address` comes from the last :api-op:`POST /swarm/init` or
:api-op:`POST /swarm/join` request that succeeded on the node. Where that request gives
an IP address as its :api-field:`DataPathAddr`, the data-path address is that IP
address. Where that request gives the name of a network interface as its
:api-field:`DataPathAddr`, the data-path address is the IPv4 address that the interface
has when the request is made, or its IPv6 address where the interface then has no IPv4
address. Where that request gives no :api-field:`DataPathAddr`, the data-path address is
the address that :api-op:`GET /info` on the node reports as :api-field:`Swarm.NodeAddr`
after that request responds, while the node is in the Swarm that the request inits or
joins. A node keeps that data-path address after it leaves the Swarm, until another
:api-op:`POST /swarm/init` or :api-op:`POST /swarm/join` request succeeds on the node.

.. _swarm-network-readme-published-ports:

Published ports
===============

A :dfn:`service's published port` is a port number and a protocol, as the
:api-field:`PublishedPort` and :api-field:`Protocol` of an entry in the service's
:api-field:`EndpointSpec.Ports` give them. The target port of a service's published port
is the :api-field:`TargetPort` of that entry. A request gives a service a
:dfn:`published port in ingress mode` when the port's :api-field:`PublishMode` is
``ingress``, is not set, or is a value that the API reference does not list. The rules
that :ref:`network-readme-published-ports` in :doc:`../../network/README` gives for a
published port also hold for a service's published port, where the containers that the
port is published for are the containers of the service's tasks. For the definition of a
host port that a process uses (:ref:`network-readme-published-ports` in
:doc:`../../network/README`), a process of each node in the Swarm uses a host port while
:api-op:`GET /services` reports that host port as the :api-field:`PublishedPort` of a
published port in ingress mode of a service.

.. _swarm-network-readme-node-local-failures:

Node-local failures
===================

:dfn:`Cluster-scoped configuration` is what a node programs for the Swarm outside the
network namespace of any one task or container. Examples are encryption parameters for a
peer, a load-balancer backend, the firewall rules that publish an ingress port, and an
FDB entry. A task's ingress rules in its own network namespace are not cluster-scoped
configuration.

A :dfn:`node-local failure` is a failure of one node to program cluster-scoped
configuration. Examples are a failure to program a load-balancer service or backend, to
publish or unpublish an ingress port, to program an overlay peer, and to program an
IPsec security association or policy for a peer.

Each of these is a failure to program the load-balancer service:

- a failure to add or remove a VIP alias on a load-balancer endpoint, or to find that
  endpoint's interface
- under the iptables backend, a failure to add the service's firewall-mark rule
- under the nftables backend, a failure to apply a :drvopt:`dsr` network's
  direct-routing table

Under the nftables backend, a failure to apply the nat table when a load-balancer
backend is added is a failure to program that load-balancer backend.

.. _swarm-network-readme-objects-across-a-restart:

Objects across a restart
========================

Across a restart of the daemon (:ref:`readme-daemon-restarts` in :doc:`../../README`), a
bridge or VXLAN device in the namespace of an overlay network is told apart by the
namespace that holds it (:ref:`network-readme-objects-across-a-restart` in
:doc:`../../network/README`).

.. _swarm-network-readme-observed-from:

***************
 Observed from
***************

In an expectation observed from ``task``, the sender is the container of the task that
sends (:ref:`network-readme-the-sender` in :doc:`../../network/README`). From the
container of a task, the node's addresses are those from a container
(:ref:`network-readme-the-nodes-addresses` in :doc:`../../network/README`).

.. limit::

In a Swarm networking document that mirrors no document (:ref:`listed in the
introduction <swarm-network-readme-documents-that-mirror-none>`), a ``ctr`` is a
standalone container attached to an ``attachable`` overlay.

.. _swarm-network-readme-settings:

**********
 Settings
**********

The behavior settings of the Swarm networking specs (:ref:`readme-daemon-settings` in
:doc:`../../README`), besides those of :ref:`network-readme-settings` in
:doc:`../../network/README` and those of :ref:`swarm-readme-daemon-settings` in
:doc:`../README`, are these:

.. vocabulary:: behavior_settings
    :subsystem: swarm/network

The cluster settings of the Swarm networking specs (:ref:`swarm-readme-cluster-settings`
in :doc:`../README`), besides those that :doc:`../README` lists, are these:

.. vocabulary:: cluster_settings
    :subsystem: swarm/network

.. _swarm-network-readme-firewalld-in-a-swarm:

firewalld in a Swarm
====================

.. limit::

On a node in a Swarm, the firewalld configuration of an expectation
(:ref:`network-readme-firewalld` in :doc:`../../network/README`) also includes
configuration that a firewalld reload keeps and that opens the traffic that
:need:`SWARM-HOST-FIREWALL-MANAGER-PORTS`, :need:`SWARM-HOST-FIREWALL-CLUSTER-PORTS` or
:need:`SWARM-HOST-FIREWALL-ESP` names, for an expectation that needs that requirement
(:ref:`readme-host-requirements` in :doc:`../../README`).

.. _swarm-network-readme-limits-in-a-swarm:

*******************
 Limits in a Swarm
*******************

.. limits::

.. _swarm-network-readme-standalone-containers-and-connects:

Standalone containers and connects
==================================

An expectation of the networking specs about a standalone container on a Swarm-scoped
network, or about a :api-op:`POST /networks/{id}/connect` request or a :cli:`docker
network connect` command that names a standalone container and such a network, whatever
its outcome, holds only where an expectation of
:ref:`swarm-networking-swarm-scoped-networks` in :doc:`swarm-networking` states that the
container attaches to the network. For this limit, the rule of :ref:`readme-refusals` in
:doc:`../../README` takes no request out of the scope of an expectation of that section.

An expectation of a Swarm networking document that mirrors no document (:ref:`listed in
the introduction <swarm-network-readme-documents-that-mirror-none>`) about a
:api-op:`POST /containers/{id}/start` or a :api-op:`POST /networks/{id}/connect`
request, or about a :cli:`docker` command that sends such a request, covers only a
request for a standalone container. Such an expectation does not cover a request for the
container of a service's task, whether that container is created, stopped or running. An
expectation of the networking specs about :api-op:`POST /networks/{id}/connect` for the
container of a service's task covers only a connect to a network that is not
Swarm-scoped.

Take a :api-op:`POST /containers/{id}/start` for a standalone container on a
Swarm-scoped network, or a :api-op:`POST /networks/{id}/connect` of a standalone
container to such a network, that is sent after another such request on the same node
for the same network is sent and before that other request responds. An expectation
states nothing about how long after it is sent that request responds, or its attachment
task enters a state or stops being listed
(:ref:`swarm-network-readme-attachment-tasks`). The other statements of an expectation
about that request and its attachment task hold. This also holds for a :cli:`docker`
command that sends such a request.

An expectation about a standalone container on a Swarm-scoped network, or about a
connect to such a network, covers only a container or a connect request that names the
network by its full ID or its name (:ref:`swarm-network-readme-attachments`). Where a
container's endpoint settings for the network are keyed by the network's name and have
an empty :api-field:`NetworkID`, or a connect request names the network by its name, the
expectation covers that container or that request only where no network that is not
Swarm-scoped has that name on the container's node.

An expectation of a Swarm networking document that mirrors no document (:ref:`listed in
the introduction <swarm-network-readme-documents-that-mirror-none>`) about traffic
between two containers holds where each of the two is a service task or a ``ctr``
(:ref:`swarm-network-readme-observed-from`).

.. _swarm-network-readme-addresses-and-the-data-path:

Addresses and the data path
===========================

An expectation holds only in a Swarm whose nodes all have data-path addresses of one IP
version, and where the route of each node whose daemon runs, for its VXLAN traffic to
the other nodes, selects the node's data-path address as the source address. An
expectation about traffic that a network of the :driver:`overlay` driver carries in
VXLAN packets between a Linux node and a Windows node holds only when the data-path
addresses of those two nodes are IPv4. The egress of a container on one of those two
nodes to an address of the other node is not such traffic.

An expectation about a :api-op:`POST /swarm/init` or :api-op:`POST /swarm/join` request
that gives the name of a network interface, with or without a port, in a field such as
:api-field:`AdvertiseAddr`, :api-field:`ListenAddr` or :api-field:`DataPathAddr`, holds
only for an interface that has at most one IPv4 address and at most one IPv6 address
when the request is made. Both counts include link-local addresses.

An expectation about an overlay network that uses an IPAM driver other than the default
IPAM driver holds where that IPAM driver allocates the network's subnets and addresses
for the leader.

.. _swarm-network-readme-ingress-gateway-networks-and-vips:

Ingress, gateway networks and VIPs
==================================

An expectation about a published port in ingress mode holds in a Swarm where an ingress
network exists and is allocated (:ref:`swarm-network-readme-allocation`).

An expectation that involves the ingress network
(:ref:`swarm-network-readme-drivers-overlay-and-ingress-networks`) holds for an ingress
network that is not ``internal`` and whose options do not have the key :drvopt:`dsr`,
whatever the value of that key. Such an expectation holds while only one ingress network
exists.

An expectation that involves a node's gateway network holds for a gateway network that
the daemon created (:ref:`swarm-traffic-egress-the-gateway-network` in
:doc:`swarm-traffic`). Such an expectation also holds for a gateway network that the
operator created with the daemon's gateway options, without :api-field:`EnableIPv6`, and
with no other option than a subnet and a gateway. The :dfn:`daemon's gateway options`
are all of these:

- :drvopt:`com.docker.network.bridge.name` set to :network:`docker_gwbridge`.
- :drvopt:`com.docker.network.bridge.enable_icc` set to ``false``.
- :drvopt:`com.docker.network.bridge.enable_ip_masquerade` set to ``true``.

On an overlay network with more than one subnet, an expectation about traffic to a VIP
holds for the VIP and a backend task only when both are in the subnet of the
load-balancer endpoint of the client's node on that network.

.. _swarm-network-readme-the-swarms-host-network:

The Swarm's host network
========================

For a task whose :api-field:`Spec` names the Swarm's predefined :network:`host` network
together with another network, the Swarm networking specs state only what
:need:`SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED` states. The same holds for a task
whose :api-field:`Spec` names the Swarm's predefined :network:`host` network, of a
service that had a port in ingress mode at some moment since the task was created.

.. _swarm-network-readme-timing:

********
 Timing
********

.. _swarm-network-readme-convergence-ceilings:

Convergence ceilings
====================

The ceilings of the Swarm networking specs are the items of this section
(:ref:`swarm-readme-convergence-ceilings` in :doc:`../README`).

For an expectation whose verdict is read from traffic, and that links the reassignment
ceiling, that ceiling is timed from the latest of these moments:

- each start that the expectation or :ref:`swarm-network-readme-convergence-ceilings`
  gives for a change that the expectation is about
- the latest moment at which a task that the traffic involves becomes a running task
  (:ref:`swarm-readme-terms-of-a-swarm` in :doc:`../README`), or at which a request
  responds that starts a standalone container that the traffic involves, or that
  connects that container, while it runs, to a network

.. ceiling:: Reassignment
    :id: SWARM-CEIL-REASSIGNMENT
    :seconds: 300

    An address moving to another endpoint, a task replaced by one on another node, or a
    new task, service or endpoint. The effect of a removal is in this class, timed from
    when the request that deletes the object responds. So is the effect of an addition,
    such as a new task, service or endpoint, or a task's change to healthy. The effect
    of an addition is timed from when the request that makes the addition responds, or,
    for a new task, from when the task becomes a running task, whichever is later. Where
    no request makes it, it is timed from when the new task becomes a running task, or,
    for a task's change to healthy, from when the task's node emits the container's
    :api-event:`health_status` event. So is the effect of a change that is neither, such
    as a change of a service's endpoint mode, networks, published ports or aliases. An
    effect on the requesting node that depends on state from other nodes is in this
    class too, timed from when the request responds. An example is what the node reports
    of the other nodes' endpoints after the request gives the node its first local
    attachment to a Swarm-scoped network. What a node reports from the state that other
    nodes send it is in this class. A node's loss of its local attachment to a
    Swarm-scoped network, after its last container on that network stops or disconnects,
    is a removal, timed from when the request responds. A standalone container that
    stops without a request, because its process exits, is a removal too, timed from the
    container's :api-event:`die` event. A task's own state inside its container, and the
    state that the daemon sets up on the task's node for the task, are not in this class
    (:ref:`swarm-network-readme-what-holds-without-a-ceiling`). The effect on the other
    nodes of a task's change to unhealthy, the exit of its container, or a change of its
    desired state away from ``running`` is in this class too. It is timed from when the
    task's node emits the container's :api-event:`health_status` or :api-event:`die`
    event, or from when :api-op:`GET /tasks` first reports the new
    :api-field:`DesiredState`. What holds once no container of a service is running is
    in this class on a node that did not run every container of the service, timed from
    the last :api-event:`die` event of those containers.

    Its dominant term is gossip propagation and FDB reprogramming.

.. ceiling:: Node leave and rejoin
    :id: SWARM-CEIL-REJOIN
    :seconds: 120

    The effects of :api-op:`POST /swarm/init`, :api-op:`POST /swarm/join` and
    :api-op:`POST /swarm/leave`, on the node that sent the request and on the other
    nodes, are in this class, timed from when the request responds. So are the effects
    of a restart of a node's daemon, timed from when the node's daemon is back after the
    restart.

    Its dominant term is full cluster re-formation and network re-programming.

.. ceiling:: Allocation
    :id: SWARM-CEIL-ALLOCATION
    :seconds: 30

    A Swarm-scoped network that can be allocated, or the endpoint (VIPs and published
    ports) of a service whose networks are allocated. Also the leader's failed attempt
    to allocate a network or a service's endpoint, and what follows from it. The values
    that the allocator computes and the API reports are in this class: the subnets and
    addresses of a Swarm-scoped network, and the addresses, VIPs, published ports and
    address counts of a service. So is the effect on the task's own node of a task's
    change to unhealthy, the exit of its container, or a change of its desired state
    away from ``running``. The ceiling starts when the task's node emits the container's
    :api-event:`health_status` or :api-event:`die` event, or when :api-op:`GET /tasks`
    first reports the new :api-field:`DesiredState`. What holds once no container of a
    service is running is in this class on a node that ran every container of the
    service, from the last of those :api-event:`die` events. The effect of a change of
    leader is in this class, timed from when :api-op:`GET /nodes` on any manager first
    reports :api-field:`ManagerStatus.Leader` as true for the new leader
    (:ref:`swarm-readme-moments` in :doc:`../README`).

    Its dominant term is the allocator of the leader manager.

    For allocation, the ceiling starts when :api-op:`POST /networks/create`,
    :api-op:`POST /services/create` or :api-op:`POST /services/{id}/update` responds.
    For a network that cannot be allocated at a time after its create request responds,
    the ceiling of its allocation starts instead when the last request responds after
    which the network can be allocated (:ref:`swarm-network-readme-allocation`).

.. _swarm-network-readme-what-a-swarm-request-stores:

What a Swarm request stores
===========================

An expectation about a Swarm-scoped network that can be allocated holds once the network
is allocated (:ref:`swarm-network-readme-allocation`), except for what the request that
creates the network stores (:ref:`swarm-readme-what-a-swarm-request-stores` in
:doc:`../README`), and except for an expectation that states whether or when the network
is allocated, or what a response reports before the network is allocated.

:api-op:`POST /swarm/init` stores no network
(:ref:`swarm-readme-what-a-swarm-request-stores` in :doc:`../README`).

.. _swarm-network-readme-what-holds-without-a-ceiling:

What holds without a ceiling
============================

Examples of a task's own state inside its container
(:ref:`swarm-readme-what-holds-without-a-ceiling` in :doc:`../README`) are its
interfaces, the addresses on them, its routes, its :file:`/etc/hosts` and its
:file:`/etc/resolv.conf`. Examples of the state that the daemon sets up on the task's
node for the task are the node's gateway network, the masquerading of the container's
egress through it, the task's port bindings in ``host`` mode, and the network that
:api-op:`GET /networks` on the node lists for the task's local attachment.

An expectation about a task whose verdict is read from traffic, and that links no
ceiling, holds from the moment from which the two kinds of state of
:ref:`swarm-readme-what-holds-without-a-ceiling` in :doc:`../README` hold.

.. _swarm-network-readme-attachment-tasks:

Attachment tasks
================

An expectation can say that the attachment task of a request is in a state until the
task is deleted, or from an event until the task is deleted. Where the request waits 20
seconds for the attachment before it responds, that expectation says that the task
enters that state within 20 seconds of when the request is sent. It also says that
:api-op:`GET /tasks` with the filter :api-query:`runtime=attachment` lists the task in
that state from when the task enters that state, or from that event, until 20 seconds
after the request is sent.

.. _swarm-network-readme-local-attachments-to-an-ingress-network:

Local attachments to an ingress network
=======================================

.. not a limit: a timing rule

A node's local attachment to an ingress network created with :api-field:`Ingress` set
starts no later than when a ceiling has passed. For a network that :api-op:`POST
/networks/create` creates, that ceiling is the :need:`[[title|lower]] ceiling
([[seconds]] s) <SWARM-CEIL-ALLOCATION>`. For the ingress network that :api-op:`POST
/swarm/init` creates, and for a node that joins a Swarm that has an ingress network,
that ceiling is the :need:`[[title|lower]] ceiling ([[seconds]] s) <SWARM-CEIL-REJOIN>`.
Until that ceiling has passed, an expectation states nothing about the node and that
ingress network when the expectation's *Applies to* paragraph or statement, or a defect
that narrows the expectation, names a node's local attachment to a network.

.. _swarm-network-readme-host-requirements:

*******************
 Host requirements
*******************

.. hostreq-coverage::

The tags of the host requirements of the Swarm networking specs
(:ref:`readme-host-requirements` in :doc:`../../README`), besides those of
:doc:`../../network/README` and :doc:`../README`, are these:

.. vocabulary:: hostreq_tags
    :subsystem: swarm/network

.. _swarm-network-readme-ids:

*****
 IDs
*****

The Swarm networking specs have this code, the SPEC part of an ID
(:ref:`authoring-ids-titles-and-labels` in :doc:`../../authoring`):

.. vocabulary:: specs
    :subsystem: swarm/network

The Swarm networking specs have these codes, the AREA part of an ID
(:ref:`authoring-ids-titles-and-labels` in :doc:`../../authoring`):

.. vocabulary:: areas
    :subsystem: swarm/network

Besides the abbreviations of :doc:`../../authoring` and :doc:`../../network/authoring`,
a slug of the Swarm networking specs can use these: GW (gateway) and LB (load balancer).

.. toctree::
    :maxdepth: 2

    swarm-networking
    swarm-traffic
    swarm-lifecycle
    network-common
    bridge-networking
    container-dns
