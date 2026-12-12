################################
 Common networking surface area
################################

.. scope::
    :incomplete:

    the behavior that every network driver must have, the Engine API requests for
    networks and endpoints whose behavior does not depend on the network's driver, and
    the macvlan driver, which has no spec of its own.

:ref:`swarm-networking-network-lifecycle-api-surface` in
:doc:`../swarm/network/swarm-networking` covers the requests that are specific to
Swarm-scoped networks.

An endpoint :dfn:`requests an interface name` when its
:drvopt:`com.docker.network.endpoint.ifname` is set to that name and that name is not
empty. The endpoint requests only that name, as the option gives it, also where the name
contains ``%d``.

.. _network-common-requirements:

**************
 Requirements
**************

.. req:: Code written against an API version keeps working on later daemons
    :id: REQ-NET-API-BACKWARD-COMPATIBLE
    :source_kind: docs
    :source: https://docs.docker.com/reference/api/engine/#versioned-api-and-sdk, https://docs.docker.com/reference/api/engine/#minimum-api-version
    :refines: PRIN-STABLE

    Code that uses the Engine API keeps working without changes against later daemons
    that support the API version that the code uses. The daemon adjusts requests and
    responses to the API version that the client uses.

.. req:: An endpoint's ifname option names its interface in the container
    :id: REQ-NET-IFACE-NAME
    :source_kind: docs
    :source: https://docs.docker.com/engine/release-notes/28/#2800

    The endpoint option com.docker.network.endpoint.ifname sets the name of the
    container's interface, for every built-in driver on Linux.

.. req:: Network inspect reports the network's configuration as created
    :id: REQ-NET-INSPECT-CONFIGURATION
    :source_kind: api
    :source: api/openapi.yaml: definition Network (Created/Scope/Driver/EnableIPv6/IPAM/Internal/Attachable/Ingress/ConfigFrom/Labels), api/openapi.yaml: operation NetworkInspect

    GET /networks/{id} reports a network's scope, when it was created, and its IPAM
    configuration. GET /networks/{id} also reports the name of the driver given at
    create, and the EnableIPv6, Internal, Attachable, Ingress, ConfigFrom and Labels
    given at create. The IPAM configuration holds the subnets and gateways given at
    create. For each address family for which no subnet was given at create, it also
    holds the subnet that the daemon chose. For each subnet without a gateway given at
    create, it also holds the gateway that the daemon chose.

.. req:: With live-restore, containers keep running while the daemon is down
    :id: REQ-NET-LIVE-RESTORE
    :source_kind: docs
    :source: https://docs.docker.com/engine/daemon/live-restore/

    With live-restore enabled, containers keep running when the daemon terminates or
    restarts, so that daemon crashes, outages and upgrades do not interrupt them.

.. req:: Creating a network with an existing network's name is refused
    :id: REQ-NET-NAME-UNIQUE
    :source_kind: api
    :source: https://docs.docker.com/reference/api/engine/version-history/#v144-api-changes, https://github.com/moby/moby/pull/35030

    Network names must be unique. A create with the name of an existing network is
    refused at every API version, with the status 409.

.. _network-common-rationales:

************
 Rationales
************

.. rationale:: Driver properties decide a container's interfaces and its MAC requests
    :id: RAT-NET-DRIVER-PROPERTY-SETS

    Expectations in several specs are scoped by a property of the network's driver.
    Examples of such a property are "a driver that adds an interface to the container"
    and "a driver that accepts an endpoint MAC address". Those expectations do not list
    the drivers. The detectors that link this rationale say which built-in drivers have
    each property. A driver that started or stopped adding an interface would add or
    remove an interface in every container on its networks. The operator's tooling and
    debugging inside the container would then see a different set of interfaces. A
    driver that started or stopped accepting an endpoint MAC address would change which
    requests that set :api-field:`MacAddress` for an endpoint on its networks succeed.
    Either change should be deliberate.

.. _network-common-host-requirements:

*******************
 Host requirements
*******************

.. _network-common-kernel-facilities:

Kernel facilities
=================

.. hostreq:: Network namespaces
    :id: NET-HOST-NETNS
    :kind: os
    :platforms: linux
    :kernel_options: NET_NS

    *Needed when:*

    Without the facility, the daemon starts no container other than one whose
    :api-field:`HostConfig.NetworkMode` is ``host`` or ``container:<name>``.

.. needextend:: type == "expectation" and "NET-HOST-NETNS" in covered_by and ("linux" in platforms) and "NET-HOST-NETNS" not in pins
    :+requires: NET-HOST-NETNS

.. hostreq:: macvlan links
    :id: NET-HOST-MACVLAN
    :kind: os
    :platforms: linux
    :kernel_options: MACVLAN
    :tags: macvlan

    *Needed when:* An expectation links it when a case of the expectation has a
    container on a :driver:`macvlan` network. Without the facility, a request that
    starts such a container is refused.

.. _network-common-host-configuration:

Host configuration
==================

.. hostreq:: The host's firewall passes the traffic that an expectation involves
    :id: NET-HOST-FIREWALL-PASSES-TRAFFIC
    :kind: config
    :platforms: linux, windows

    *Facility:* The host's firewall passes the traffic that an expectation involves, to
    and from the node, its containers and its published ports. The host's firewall is
    every firewall rule of the node, and on a node where firewalld runs also firewalld's
    configuration, other than all of these:

    - the firewall rules and the firewalld configuration that the daemon programs
    - the firewalld configuration of an expectation (:ref:`network-readme-firewalld` in
      :doc:`README`)
    - the firewall rules that firewalld programs for those two firewalld configurations

    Rules that an operator or the operating system adds outside firewalld are part of
    the host's firewall, also on a node where firewalld runs.

    *Needed when:*

    Traffic that the host's firewall drops does not reach its destination.

.. needextend:: type == "expectation" and "NET-HOST-FIREWALL-PASSES-TRAFFIC" in covered_by and "NET-HOST-FIREWALL-PASSES-TRAFFIC" not in pins
    :+requires: NET-HOST-FIREWALL-PASSES-TRAFFIC

.. _network-common-network-api:

*************
 Network API
*************

.. expectation:: Creating a network with an existing network's name responds 409
    :id: NET-API-CREATE-DUPLICATE-NAME
    :observed_from: api
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-NET-NAME-UNIQUE, REQ-API-ERROR-STATUS

    *Applies to:* An existing network whose name is not the name of a predefined
    network, whether or not it was created with :api-field:`ConfigOnly` set

    On the node that has the network, :api-op:`POST /networks/create` with the network's
    name responds 409, whether or not the request sets :api-field:`ConfigOnly`. That
    holds also for a request whose :api-field:`Driver` is ``host``. The 409 response
    adds no network: :api-op:`GET /networks` on that node then lists the same networks
    with that name as before the request.

.. expectation:: A connect to a missing network gives no warning of the start's 404
    :id: NET-API-CONNECT-MISSING-START-FAILS
    :observed_from: api:solo
    :depends_on: none
    :platforms: linux, windows
    :violates: PRIN-WARN-AHEAD

    *Applies to:* A node that is not in a Swarm, with a created or stopped container
    whose :api-field:`HostConfig.NetworkMode` is not ``container:<name>``, and that was
    not created with :api-field:`NetworkDisabled` true

    :api-op:`POST /networks/{id}/connect` for the container, with an ``{id}`` that is
    not the name or an ID prefix of any network, responds 200 with an empty body. That
    response gives no warning. :api-op:`POST /containers/{id}/start` for the container
    then responds 404 while no network has that name, with a message that contains
    :api-error:`network <name> not found`.

.. expectation:: A container connected to a missing network uses it once it is created
    :id: NET-API-CONNECT-MISSING-CREATED-LATER
    :observed_from: api
    :depends_on: none
    :platforms: linux, windows
    :pins: NET-API-CONNECT-MISSING-START-FAILS

    *Applies to:* A created or stopped container whose
    :api-field:`HostConfig.NetworkMode` is none of ``host``, ``none`` and
    ``container:<name>``, and that was not created with :api-field:`NetworkDisabled`
    true

    :api-op:`POST /networks/{id}/connect` for the container, with an ``{id}`` that is
    not the name or an ID prefix of any network, responds 200. A client then creates a
    network with that name that is not config-only, with :api-op:`POST /networks/create`
    without a :api-field:`Driver`. :api-op:`POST /containers/{id}/start` for the
    container then responds 204. The container then has an address on that network.

.. expectation:: GET /networks/{id} reports Scope local and the network's create fields
    :id: NET-API-INSPECT-CONFIGURATION
    :observed_from: api
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-NET-INSPECT-CONFIGURATION

    *Applies to:* A network that a :api-op:`POST /networks/create` request created
    without :api-field:`ConfigFrom`, where that request gave no :api-field:`Scope` or
    gave :api-field:`Scope` as ``local``, and whose driver is one of these:

    - a built-in node-local driver
    - on Windows, :driver:`nat`, :driver:`transparent`, :driver:`l2bridge`,
      :driver:`l2tunnel`, :driver:`internal`, :driver:`private` or :driver:`ics`

    :api-op:`GET /networks/{id}` for the network reports :api-field:`Scope` as
    ``local``. :api-op:`GET /networks/{id}` reports as :api-field:`Created` a time. By
    the node's clock, that time is not before the daemon received the :api-op:`POST
    /networks/create` request for the network. By the node's clock, that time is also
    not after the daemon sent the response to that request. For each of
    :api-field:`Driver`, :api-field:`Internal`, :api-field:`Attachable`,
    :api-field:`EnableIPv6` and :api-field:`Labels` that the request gave, :api-op:`GET
    /networks/{id}` reports the value that the request gave. For each subnet that the
    request gave in :api-field:`IPAM.Config`, of an IP version for which :api-op:`GET
    /networks/{id}` reports :api-field:`EnableIPv4` or :api-field:`EnableIPv6` as true,
    and whose address is not zero in every bit that its prefix length covers, the
    :api-field:`IPAM.Config` that :api-op:`GET /networks/{id}` reports has an entry
    whose :api-field:`Subnet` is the same prefix as that subnet. For a create request
    without :drvopt:`com.docker.network.enable_ipv4` and
    :drvopt:`com.docker.network.enable_ipv6` in its :api-field:`Options`, on a daemon
    whose :daemon-json:`default-network-opts` gives neither option for the network's
    driver, :api-op:`GET /networks/{id}` reports :api-field:`EnableIPv4` as true unless
    the request gives :api-field:`EnableIPv4` as false, and reports
    :api-field:`EnableIPv6` as true where, and only where, the request sets
    :api-field:`EnableIPv6`. Two prefixes are the same when they have the same IP
    version and the same prefix length, and their addresses are equal in the bits that
    the prefix length covers. Where the request gave a subnet as an IPv4-mapped IPv6
    prefix with a length of 96 or more, the subnet that the request gave is, for that
    comparison, for its IP version and for the bits of its address, the IPv4 prefix
    whose length is 96 less. A reported :api-field:`Subnet` is compared as the response
    gives it. For example, for a request that gave ``::ffff:10.20.0.0/120``, the
    reported :api-field:`IPAM.Config` has an entry whose :api-field:`Subnet` is
    ``10.20.0.0/24``. A reported ``::ffff:10.20.0.0/120`` is an IPv6 prefix, and is not
    the same prefix as ``10.20.0.0/24``.

.. expectation:: A subnet of an IP version that the network disables is dropped without a warning
    :id: NET-API-INSPECT-CONFIGURATION-DISABLED-SUBNET
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :concerns: NET-API-INSPECT-CONFIGURATION
    :violates: REQ-NET-INSPECT-CONFIGURATION

    *Applies to:* A node that is not in a Swarm

    :api-op:`POST /networks/create` for a :driver:`bridge` or :driver:`macvlan` network,
    without :api-field:`ConfigFrom`, that gives in :api-field:`IPAM.Config` a subnet S
    of an IP version that the request does not enable, and that enables the other IP
    version (:need:`NET-API-INSPECT-CONFIGURATION`), responds 201 with an empty
    :api-field:`Warning`. :api-op:`GET /networks/{id}` for the network then reports an
    :api-field:`IPAM.Config` without an entry whose :api-field:`Subnet` is the same
    prefix as S. Where both networks use the default IPAM driver, a later :api-op:`POST
    /networks/create` for a :driver:`bridge` network, whose :api-field:`IPAM.Config` has
    one entry, which gives S and no other field, and that enables the IP version of S,
    responds 201 when no network of the node other than the first network has a subnet
    that overlaps S in the :api-field:`IPAM.Config` that :api-op:`GET /networks/{id}`
    reports for it.

.. _network-common-endpoint-interfaces:

*********************
 Endpoint interfaces
*********************

.. limit::

In this section, an endpoint is an endpoint of a network driver that adds an interface
to the container (:ref:`network-common-driver-properties`).

The :dfn:`interface prefix` of a network is the value of its
:drvopt:`com.docker.network.container_iface_prefix` where the network is a bridge
network and that value is not empty. The interface prefix of every other network is
``eth``.

.. expectation:: An endpoint's interface has the name that it requests
    :id: NET-IFACE-NAME-REQUESTED
    :observed_from: api, ctr
    :depends_on: os-linux
    :platforms: linux
    :refines: REQ-NET-IFACE-NAME
    :requires: NET-HOST-MACVLAN, IPVL-HOST-IPVLAN
    :assumes: NET-DRVPROP-ADDS-INTERFACE

    *Applies to:* For the start, a created or stopped container, and, for the connect, a
    running container and a network that the container is not on, where the endpoints of
    the container that request an interface name, and for the connect the endpoint of
    the request, each request a different name, and each name that such an endpoint
    requests meets all of these:

    - It is a valid interface name that contains no ``%``, and it is neither ``all`` nor
      ``default``.
    - No interface of a new network namespace of the node, such as :netdev:`lo`, has
      that name.
    - It is not decimal digits appended to ``eth`` or to the interface prefix of a
      network of the container or, for the connect, of the network of the connect.
    - For the connect, no interface in the container's network namespace has that name.

    :api-op:`POST /containers/{id}/start` for the created or stopped container responds
    204, and the container's interface for each endpoint that requests an interface name
    then has the name that the endpoint requests. :api-op:`POST /networks/{id}/connect`
    to the network for the running container, with an endpoint that requests an
    interface name, responds 200. The container's interface on that network then has the
    name that the endpoint requests.

.. expectation:: A requested name with %d is accepted
    :id: NET-IFACE-NAME-PATTERN
    :observed_from: api, ctr
    :depends_on: os-linux
    :platforms: linux
    :refines: REQ-NET-API-BACKWARD-COMPATIBLE
    :requires: NET-HOST-MACVLAN, IPVL-HOST-IPVLAN
    :assumes: NET-DRVPROP-ADDS-INTERFACE

    *Applies to:* A Linux node, with an endpoint E that requests an interface name of
    the form that this expectation gives, where E is, for the start, an endpoint of a
    created or stopped container, and, for the connect, the endpoint of a connect of a
    running container to a network that the container is not on, and where all of these
    hold:

    - No other endpoint of the container requests an interface name.
    - E does not set :drvopt:`com.docker.network.endpoint.sysctls`.
    - E is not on an :driver:`ipvlan` network whose :drvopt:`ipvlan_mode` is ``l3`` or
      ``l3s``.

    The form is a valid interface name in which ``%d`` appears once and no other ``%``
    appears. No name that the form gives, with ``%d`` replaced by a decimal number, is
    decimal digits appended to ``eth`` or to the interface prefix of a network of the
    container or, for the connect, of the network of the connect.

    :api-op:`POST /containers/{id}/start` for the created or stopped container responds
    204. :api-op:`POST /networks/{id}/connect` to the network for the running container,
    with E, responds 200. After each of these requests, the container has an interface
    on the network of E.

.. expectation:: A requested name with %d gives an interface a number in its place
    :id: NET-IFACE-NAME-KERNEL-REWRITE
    :observed_from: api, ctr
    :depends_on: os-linux
    :platforms: linux
    :concerns: NET-IFACE-NAME-PATTERN, NET-IFACE-NAME-REQUESTED
    :violates: PRIN-FAILS-CLOSED, REQ-NET-IFACE-NAME
    :requires: NET-HOST-MACVLAN, IPVL-HOST-IPVLAN
    :assumes: NET-DRVPROP-ADDS-INTERFACE

    *Applies to:* An endpoint E that :need:`NET-IFACE-NAME-PATTERN` applies to, for the
    start or for the connect

    :api-op:`POST /containers/{id}/start` for the created or stopped container responds
    204. :api-op:`POST /networks/{id}/connect` to the network for the running container,
    with E, responds 200. After each of these requests, the name of the container's
    interface for E is the requested name with ``%d`` replaced by a decimal number.

.. expectation:: A connect is refused when the interface name is taken in the container
    :id: NET-IFACE-NAME-TAKEN-CONNECT-REFUSED
    :observed_from: api
    :depends_on: os-linux
    :platforms: linux
    :refines: PRIN-FAILS-CLOSED, PRIN-OWNS-ONLY-ITS-OWN
    :requires: BR-HOST-NETNS-VETH-BRIDGE

    *Applies to:* A running container C and a bridge network N that C is not on, where
    an interface in C's network namespace has the name that the endpoint of the connect
    gets, which is one of these:

    - for an endpoint that requests an interface name, that name, where the name is a
      valid interface name that contains no ``%``
    - for an endpoint that requests no interface name, where no endpoint of C requests
      an interface name, the interface prefix of N followed by the smallest whole
      number, written in decimal, for which no interface of an endpoint of C has that
      name

    :api-op:`POST /networks/{id}/connect` to N for C is refused. :api-op:`GET
    /containers/{id}/json` for C then reports the same networks as before the connect.
    :api-op:`GET /networks/{id}` for N then does not report C in
    :api-field:`Containers`.

.. expectation:: A refused connect leaves its interface in the container until the container stops
    :id: NET-IFACE-NAME-TAKEN-CONNECT-VETH-LEFT
    :observed_from: ctr, node
    :depends_on: os-linux
    :platforms: linux
    :concerns: NET-IFACE-NAME-TAKEN-CONNECT-REFUSED
    :violates: PRIN-NO-LEAKS
    :requires: BR-HOST-NETNS-VETH-BRIDGE

    *Applies to:* A running container C and a bridge network N that
    :need:`NET-IFACE-NAME-TAKEN-CONNECT-REFUSED` applies to

    :api-op:`POST /networks/{id}/connect` to N for C is refused. While C runs after that
    refusal, C's network namespace has a veth interface that it did not have before the
    connect, and the peer of that veth interface is a port of N's bridge on the node.

.. expectation:: On Windows, a container whose endpoint requests an interface name starts
    :id: NET-IFACE-NAME-REQUESTED-WINDOWS
    :observed_from: api
    :depends_on: os-windows
    :platforms: windows
    :refines: REQ-NET-API-BACKWARD-COMPATIBLE
    :assumes: NET-DRVPROP-ADDS-INTERFACE

    *Applies to:* Windows nodes with a created or stopped container with an endpoint
    that requests an interface name

    :api-op:`POST /containers/{id}/start` for the container responds 204. :api-op:`GET
    /containers/{id}/json` then reports :api-field:`State.Running` true. The response to
    that GET also reports a non-empty :api-field:`EndpointID` for the network.

.. expectation:: On Windows, the interface does not get the requested name
    :id: NET-IFACE-WINDOWS-NAME-IGNORED
    :observed_from: ctr
    :depends_on: os-windows
    :platforms: windows
    :concerns: NET-IFACE-NAME-REQUESTED-WINDOWS, NET-IFACE-NAME-REQUESTED
    :violates: PRIN-FAILS-CLOSED
    :assumes: NET-DRVPROP-ADDS-INTERFACE

    *Applies to:* A running Windows container with an endpoint whose
    :drvopt:`com.docker.network.endpoint.ifname` names a name N, where a container on
    the same node with the same networks, whose endpoints request no name, has no
    interface named N

    The container has an interface on that network. That interface does not have the
    name N.

.. expectation:: A connect with MacAddress is refused where the driver does not accept it
    :id: NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: PRIN-FAILS-CLOSED
    :requires: IPVL-HOST-IPVLAN
    :assumes: NET-DRVPROP-ENDPOINT-MAC

    *Applies to:* A network of a driver that :need:`NET-DRVPROP-ENDPOINT-MAC` lists as
    one that does not accept an endpoint MAC address, such as :driver:`ipvlan`, and a
    running container that is not attached to that network

    :api-op:`POST /networks/{id}/connect` to that network, for the container, with
    :api-field:`MacAddress` set to a unicast MAC address, ``00:00:00:00:00:00``
    included, at API version 1.54 or later, responds with a 4xx or 5xx status.
    :api-op:`GET /networks/{id}` then does not list the container.

.. _network-common-the-macvlan-driver:

********************
 The macvlan driver
********************

.. _network-common-default-gateway:

*****************
 Default gateway
*****************

This section covers which endpoint gives a container its default route, for every
network driver.

.. _network-common-file-etc-hosts:

********************
 :file:`/etc/hosts`
********************

This section covers the lines that the daemon writes to a container's
:file:`/etc/hosts`: the lines for the container's own addresses and names, the lines for
the loopback addresses, and the lines for the entries of
:api-field:`HostConfig.ExtraHosts`.

.. _network-common-driver-properties:

*******************
 Driver properties
*******************

This section holds the expectations that list which built-in drivers have each driver
property. It also holds :need:`NET-DRVPROP-PUBLISHED-PORT` and the defects that narrow
it. The networks of the :driver:`overlay` driver are Swarm objects.
:ref:`swarm-network-network-common-driver-properties` in
:doc:`../swarm/network/network-common` lists the driver properties of :driver:`overlay`.

.. expectation:: Every built-in driver but host and null adds an interface
    :id: NET-DRVPROP-ADDS-INTERFACE
    :observed_from: ctr
    :depends_on: os-linux, os-windows
    :platforms: linux, windows
    :requires: NET-HOST-MACVLAN, IPVL-HOST-IPVLAN, BR-HOST-NETNS-VETH-BRIDGE
    :rationale: RAT-NET-DRIVER-PROPERTY-SETS

    A container on a network of one of these drivers has an interface on the network:

    - :driver:`bridge`
    - :driver:`macvlan`
    - :driver:`ipvlan`
    - Windows: :driver:`nat`, :driver:`transparent`, :driver:`l2bridge`,
      :driver:`internal`, :driver:`private`
    - Windows, on a node where :api-op:`POST /networks/create` for a network of the
      driver responds 201: :driver:`l2tunnel`, :driver:`ics`

    A container on a network of one of these drivers does not have an interface on the
    network:

    - :driver:`host`
    - :driver:`null` (the :network:`none` network)

.. expectation:: Built-in drivers that add an interface accept an endpoint MAC address, except ipvlan
    :id: NET-DRVPROP-ENDPOINT-MAC
    :observed_from: api, ctr
    :depends_on: os-linux, os-windows
    :platforms: linux, windows
    :requires: NET-HOST-MACVLAN, IPVL-HOST-IPVLAN, BR-HOST-NETNS-VETH-BRIDGE
    :rationale: RAT-NET-DRIVER-PROPERTY-SETS

    In this expectation, a MAC attempt on a network of a driver is either of these,
    where the container's endpoint on the network sets :api-field:`MacAddress` to a
    unicast MAC address other than ``00:00:00:00:00:00`` that no other interface on the
    network has:

    - :api-op:`POST /containers/create` for a container on the network, at API version
      1.44 or later, and then the first :api-op:`POST /containers/{id}/start` for that
      container
    - :api-op:`POST /networks/{id}/connect` to the network for a running container, at
      API version 1.54 or later

    A create at an API version before 1.44, and a connect at an API version before 1.54,
    are not MAC attempts. A driver accepts an endpoint MAC address when, for each MAC
    attempt on a network of the driver, each request of the attempt succeeds and the
    container's interface on the network then has that MAC address. A driver does not
    accept an endpoint MAC address when, for each MAC attempt on a network of the
    driver, a request of the attempt responds with a 4xx or 5xx status.

    These drivers accept an endpoint MAC address:

    - Linux: :driver:`bridge`, :driver:`macvlan`
    - Windows: :driver:`nat`, :driver:`transparent`, :driver:`l2bridge`,
      :driver:`internal`, :driver:`private`
    - Windows, on a node where :api-op:`POST /networks/create` for a network of the
      driver responds 201: :driver:`l2tunnel`, :driver:`ics`

    These drivers do not accept an endpoint MAC address:

    - :driver:`ipvlan`

    For these drivers, the property does not apply, because they add no interface:

    - :driver:`host`
    - :driver:`null` (the :network:`none` network)

.. expectation:: A container's attach publishes its port or is refused
    :id: NET-DRVPROP-PUBLISHED-PORT
    :observed_from: api, client
    :depends_on: os-linux, os-windows
    :platforms: linux, windows
    :refines: PRIN-FAILS-CLOSED
    :requires: NET-HOST-MACVLAN, IPVL-HOST-IPVLAN, BR-HOST-NETNS-VETH-BRIDGE

    *Applies to:* A host port P that no other container and no process of the node uses,
    and, for the connect, a running container for which :api-op:`GET
    /containers/{id}/json` reports an empty :api-field:`NetworkSettings.Networks`, whose
    :api-field:`HostConfig.PortBindings` maps a port of the container, on which a
    process of the container listens, to P

    In each of these cases, one of its requests responds with a 4xx or 5xx status, or,
    once its last request has responded with a success status, P answers at the node's
    address:

    - on a Linux node, :api-op:`POST /containers/create` with a
      :api-field:`HostConfig.NetworkMode` that refers to a network of a built-in driver
      or a network mode, and with a :api-field:`HostConfig.PortBindings` that maps a
      port of the container, on which the container's command listens once the container
      runs, to P, followed by :api-op:`POST /containers/{id}/start` for the container
      that the create creates
    - on a Windows node, the same two requests, where
      :api-field:`HostConfig.NetworkMode` refers to a network of the :driver:`nat`
      driver
    - on a Linux node, :api-op:`POST /networks/{id}/connect` to a network of the
      :driver:`bridge`, :driver:`macvlan` or :driver:`ipvlan` driver, for the running
      container

.. expectation:: A start on a macvlan or ipvlan network ignores the container's published ports
    :id: NET-DRVPROP-PUBLISHED-PORT-START-IGNORED
    :observed_from: api, client
    :depends_on: os-linux
    :platforms: linux
    :requires: NET-HOST-MACVLAN, IPVL-HOST-IPVLAN
    :narrows: NET-DRVPROP-PUBLISHED-PORT
    :violates: PRIN-FAILS-CLOSED, PRIN-USER-INFORMED

    *Applies to:* A macvlan or ipvlan network, and a created or stopped container whose
    :api-field:`HostConfig.NetworkMode` names that network, for which :api-op:`GET
    /containers/{id}/json` reports only that network in
    :api-field:`NetworkSettings.Networks`, and whose
    :api-field:`HostConfig.PortBindings` maps a port of the container, on which the
    container's command listens once the container runs, to a host port that no other
    container and no process of the node uses

    :api-op:`POST /containers/{id}/start` for the container responds 204. The published
    port then does not answer at any address of the node. :api-op:`GET
    /containers/{id}/json` then reports an empty :api-field:`NetworkSettings.Ports`.

.. expectation:: A connect to a macvlan or ipvlan network ignores the container's published ports
    :id: NET-DRVPROP-PUBLISHED-PORT-CONNECT-IGNORED
    :observed_from: api, client
    :depends_on: os-linux
    :platforms: linux
    :requires: NET-HOST-MACVLAN, IPVL-HOST-IPVLAN
    :narrows: NET-DRVPROP-PUBLISHED-PORT
    :violates: PRIN-FAILS-CLOSED, PRIN-USER-INFORMED

    *Applies to:* A macvlan or ipvlan network, and a running container for which
    :api-op:`GET /containers/{id}/json` reports an empty
    :api-field:`NetworkSettings.Networks` and whose :api-field:`HostConfig.PortBindings`
    maps a port of the container, on which a process of the container listens, to a host
    port that no other container and no process of the node uses

    :api-op:`POST /networks/{id}/connect` to the network, for the container, responds
    200. The published port then does not answer at any address of the node.

.. expectation:: A create in the host network mode discards the container's published ports
    :id: NET-DRVPROP-PUBLISHED-PORT-HOST-MODE
    :observed_from: api, client
    :depends_on: os-linux
    :platforms: linux
    :narrows: NET-DRVPROP-PUBLISHED-PORT
    :violates: PRIN-FAILS-CLOSED

    *Applies to:* A Linux node, and a host port P that no container and no process of
    the node uses

    :api-op:`POST /containers/create` with :api-field:`HostConfig.NetworkMode` ``host``,
    not an ID of the :network:`host` network, and with a
    :api-field:`HostConfig.PortBindings` that maps a port of the container other than P,
    on which the container's command listens once the container runs, to P, responds
    201. That response has a :api-field:`Warnings` entry :api-error:`Published ports are
    discarded when using host network mode`. After :api-op:`POST /containers/{id}/start`
    for the container responds 204, P does not answer at any address of the node.

.. expectation:: A container in the none network mode starts with its published ports ignored
    :id: NET-DRVPROP-PUBLISHED-PORT-NONE-MODE
    :observed_from: api, client
    :depends_on: os-linux
    :platforms: linux
    :narrows: NET-DRVPROP-PUBLISHED-PORT
    :violates: PRIN-FAILS-CLOSED, PRIN-USER-INFORMED

    *Applies to:* A Linux node, and a created or stopped container whose
    :api-field:`HostConfig.NetworkMode` is ``none``, the full ID of the :network:`none`
    network, or a prefix of that ID that is neither the name of a network nor a prefix
    of another network's ID, and whose :api-field:`HostConfig.PortBindings` maps a port
    of the container, on which the container's command listens once the container runs,
    to a host port that no other container and no process of the node uses

    :api-op:`POST /containers/{id}/start` for the container responds 204. The published
    port then does not answer at any address of the node. :api-op:`GET
    /containers/{id}/json` then reports an empty :api-field:`NetworkSettings.Ports`.

.. _network-common-daemon-restart:

****************
 Daemon restart
****************

.. expectation:: With live-restore, a container keeps its addresses and published ports across a restart
    :id: NET-RESTART-LIVE-RESTORE-PORTS
    :observed_from: api, client
    :depends_on: os-linux
    :platforms: linux
    :refines: REQ-NET-LIVE-RESTORE

    *Applies to:* A daemon with :daemon-json:`live-restore` true,
    :daemon-json:`userland-proxy` true and the iptables backend, and a running container
    on one or more bridge networks whose :api-field:`HostConfig.PortBindings` has a
    binding for a port of the container, on which a process of the container listens,
    whatever :api-field:`HostPort` the binding gives, an empty one or a range of ports
    included

    The daemon is stopped with :signal:`SIGTERM` or killed with :signal:`SIGKILL`, and
    starts again. :api-op:`GET /containers/{id}/json` then reports for the container, on
    each of its bridge networks, the addresses that it reported for the container before
    the stop or the kill. For each binding that :api-op:`GET /containers/{id}/json`
    reported for a published port of the container in :api-field:`NetworkSettings.Ports`
    before the stop or the kill, the port then answers at the binding's
    :api-field:`HostPort`, at the addresses that the binding's :api-field:`HostIp`
    selects:

    - each IPv4 address of the node, where the binding's :api-field:`HostIp` is
      ``0.0.0.0``
    - each IPv6 address of the node, where the binding's :api-field:`HostIp` is ``::``
    - the binding's :api-field:`HostIp`, where it is another address

.. expectation:: Where a live-restored container's bridge is replaced, the API still reports its ports
    :id: NET-RESTART-LIVE-RESTORE-BRIDGE-REPLACED
    :observed_from: api, client
    :depends_on: os-linux
    :platforms: linux
    :concerns: NET-RESTART-LIVE-RESTORE-PORTS
    :violates: PRIN-USER-INFORMED

    *Applies to:* A daemon with :daemon-json:`live-restore` true,
    :daemon-json:`userland-proxy` true and the iptables backend, that was killed with
    :signal:`SIGKILL` while a container ran on a user-defined bridge network N and on no
    other network. The container's :api-field:`HostConfig.PortBindings` maps a port of
    the container, on which a process of the container listens, to a host port P. While
    the daemon is down, N's bridge is replaced by an interface that is not a bridge and
    that has the name of N's bridge.

    The daemon starts again. :api-op:`GET /networks` then lists N. :api-op:`GET
    /containers/{id}/json` then reports the container's endpoint on N
    (:ref:`network-readme-networks-and-interfaces` in :doc:`README`), and a binding of P
    in :api-field:`NetworkSettings.Ports`. The container receives no traffic to P at any
    address of the node.

.. expectation:: A user-defined bridge network keeps its ID across a restart
    :id: NET-RESTART-BRIDGE-NETWORK-KEPT
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: REQ-NET-INSPECT-CONFIGURATION

    *Applies to:* A user-defined bridge network that is not Swarm-scoped
    (:ref:`network-readme-drivers-and-scopes` in :doc:`README`)

    The daemon is stopped with :signal:`SIGTERM` or killed with :signal:`SIGKILL`, and
    starts again, whether :daemon-json:`live-restore` is true or false. :api-op:`GET
    /networks/{id}` with the network's ID then responds 200, and reports the
    :api-field:`Name` and the :api-field:`Driver` that it reported before the stop or
    the kill.
