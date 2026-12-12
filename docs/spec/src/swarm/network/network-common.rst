###########################################
 Common networking surface area in a Swarm
###########################################

.. scope::
    :incomplete:

    the cases of :doc:`../../network/network-common` that need a Swarm.

.. _swarm-network-network-common-network-api:

*************
 Network API
*************

.. _swarm-network-network-common-endpoint-interfaces:

*********************
 Endpoint interfaces
*********************

On a Linux node in a Swarm, the expectations of
:ref:`network-common-endpoint-interfaces` in :doc:`../../network/network-common` about
an endpoint also hold for an endpoint on an overlay network
(:need:`SWARM-DRVPROP-OVERLAY-INTERFACE`).

.. _swarm-network-network-common-default-gateway:

*****************
 Default gateway
*****************

This section also covers a container's endpoint on the node's gateway network, and the
starts of a container that give the container that endpoint.

.. expectation:: A container on only overlays has an endpoint on the gateway network
    :id: SWARM-NETGW-GWBRIDGE-ENDPOINT
    :observed_from: api:mgr, api:wkr (on the container's node)
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-OVERLAY-EGRESS

    *Applies to:* A Linux node in a Swarm, with a running container whose networks are
    each a network of the :driver:`overlay` driver, where at least one of those networks
    is not ``internal``

    On that node, :api-op:`GET /networks/{id}` for the node's gateway network reports
    the container's ID as a key of :api-field:`Containers`. :api-op:`GET
    /containers/{id}/json` for the container does not report the gateway network in
    :api-field:`NetworkSettings.Networks`.

.. expectation:: Without br_netfilter, each start of a container on an overlay has the same outcome
    :id: SWARM-NETGW-NO-BR-NETFILTER-START
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :refines: PRIN-REPEATABLE
    :pins: SWARM-HOST-BR-NETFILTER

    *Applies to:* A Linux node in a Swarm that lacks the netfilter hooks for bridged
    traffic (:need:`SWARM-HOST-BR-NETFILTER`), whose daemon has :daemon-json:`iptables`
    true and whose :sysctl:`net.ipv4.ip_forward` is 1, with a created or stopped
    standalone container whose networks are ``attachable`` overlay networks or bridge
    networks, and include an ``attachable`` overlay network that is not ``internal``,
    where no :api-op:`POST /containers/{id}/start` for the container, since the node's
    daemon last started, responds with a message that contains :api-error:`attaching to
    network failed, make sure your network options are correct and check manager logs:
    context deadline exceeded`

    All :api-op:`POST /containers/{id}/start` requests for the container, each sent
    while the container is created or stopped, respond with one status.

.. expectation:: Without br_netfilter, a container on an overlay and a bridge network sometimes starts
    :id: SWARM-NETGW-NO-BR-NETFILTER-MIXED-START
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :pins: SWARM-HOST-BR-NETFILTER
    :narrows: SWARM-NETGW-NO-BR-NETFILTER-START
    :violates: PRIN-REPEATABLE

    *Applies to:* A Linux node in a Swarm that lacks the netfilter hooks for bridged
    traffic (:need:`SWARM-HOST-BR-NETFILTER`), whose daemon has :daemon-json:`iptables`
    true and whose :sysctl:`net.ipv4.ip_forward` is 1, with a created or stopped
    standalone container whose networks are ``attachable`` overlay networks or bridge
    networks, and include an ``attachable`` overlay network that is not ``internal`` and
    a bridge network that is not ``internal``

    Repeated :api-op:`POST /containers/{id}/start` requests for the container, each sent
    while the container is created or stopped, give both outcomes: some respond 204, and
    others respond with a 4xx or 5xx status.

.. _swarm-network-network-common-file-etc-hosts:

********************
 :file:`/etc/hosts`
********************

.. _swarm-network-network-common-driver-properties:

*******************
 Driver properties
*******************

.. expectation:: The overlay driver adds an interface
    :id: SWARM-DRVPROP-OVERLAY-INTERFACE
    :observed_from: ctr, task
    :depends_on: os-linux, os-windows
    :platforms: linux, windows
    :rationale: RAT-NET-DRIVER-PROPERTY-SETS
    :requires: SWARM-HOST-XFRM, SWARM-HOST-IPTABLES-COMMAND, SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL, SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL, SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL

    A container on an :driver:`overlay` network has an interface on the network. That
    holds for a standalone container and for the container of a task.

.. expectation:: The overlay driver accepts an endpoint MAC address
    :id: SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC
    :observed_from: api:active, ctr
    :depends_on: os-linux, os-windows
    :platforms: linux, windows
    :rationale: RAT-NET-DRIVER-PROPERTY-SETS
    :assumes: NET-DRVPROP-ENDPOINT-MAC
    :requires: SWARM-HOST-XFRM, SWARM-HOST-IPTABLES-COMMAND, SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL, SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL, SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL

    *Applies to:* A node whose availability is ``active``, and an ``attachable``
    :driver:`overlay` network whose name no other network of the node has

    For a standalone container on that node, each request of each MAC attempt on that
    network, as :need:`NET-DRVPROP-ENDPOINT-MAC` defines a MAC attempt, succeeds, and
    the container's interface on the network then has that MAC address.
