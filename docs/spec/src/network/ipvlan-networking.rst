################################
 ipvlan networking surface area
################################

.. scope::
    :incomplete:

    the ipvlan network driver.

.. _ipvlan-networking-requirements:

**************
 Requirements
**************

.. _ipvlan-networking-host-requirements:

*******************
 Host requirements
*******************

.. _ipvlan-networking-kernel-facilities:

Kernel facilities
=================

.. hostreq:: ipvlan links in Linux 4.2 or later
    :id: IPVL-HOST-IPVLAN
    :kind: os
    :platforms: linux
    :kernel_options: IPVLAN

    *Facility:* ipvlan links, in Linux 4.2 or later

    *Needed when:* An expectation links it when a case of the expectation has an ipvlan
    network. The daemon checks the kernel version. On a kernel older than Linux 4.2, a
    request that creates such a network is refused, whether or not the kernel has ipvlan
    links. On a later kernel without the facility, a request that starts a container on
    such a network is refused.

.. needextend:: type == "expectation" and "IPVL-HOST-IPVLAN" in covered_by and ("linux" in platforms) and "IPVL-HOST-IPVLAN" not in pins
    :+requires: IPVL-HOST-IPVLAN

.. _ipvlan-networking-endpoint-options:

******************
 Endpoint options
******************

:ref:`network-common-endpoint-interfaces` in :doc:`network-common` covers the endpoints
of every driver that adds an interface to the container, ipvlan among them. This section
covers what is specific to the endpoints of an ipvlan network.

.. expectation:: An ipvlan connect with a MacAddress responds 500
    :id: IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :exact_form_of: NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT
    :concerns: NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT
    :violates: REQ-API-ERROR-STATUS

    *Applies to:* An ipvlan network, and a running container that is not attached to it

    :api-op:`POST /networks/{id}/connect` to that network, for the container, with
    :api-field:`MacAddress` set to a unicast MAC address, ``00:00:00:00:00:00``
    included, at API version 1.54 or later, responds 500. The message of that response
    contains :api-error:`ipvlan interfaces do not support custom mac address
    assignment`.

.. _ipvlan-networking-networks-and-interfaces:

*************************
 Networks and interfaces
*************************
