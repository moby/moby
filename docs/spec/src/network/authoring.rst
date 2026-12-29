##############################
 Writing the networking specs
##############################

This document gives the rules for writing the networking specs, in addition to the rules
of :doc:`authoring.rst <../authoring>`. These rules are about the cases that tell the
outcomes of a DNS expectation apart, the implementations of :program:`iptables`, and the
settings that change a container's networking as a whole. What the items of the
networking specs mean to a reader is in :doc:`README`.

.. _network-authoring-a-case-that-tells-the-outcomes-apart:

**************************************
 A case that tells the outcomes apart
**************************************

Besides the examples of :ref:`authoring-a-case-that-tells-the-outcomes-apart` in
:doc:`authoring.rst <../authoring>`, these examples hold for the networking specs:

- An expectation about forwarding names a nameserver that has the record.
- An expectation that the resolver skips a nameserver names another nameserver after the
  skipped nameserver.
- An expectation that a DNS lookup finds a renamed container by its new name names a new
  name that differs from the old name in more than letter case, since DNS compares names
  regardless of case.

.. _network-authoring-host-requirements:

*******************
 Host requirements
*******************

The implementations of :program:`iptables` and :program:`ip6tables` are iptables-legacy
and iptables-nft, with the ``when`` settings of the same names
(:ref:`authoring-what-a-host-requirement-names` in :doc:`authoring.rst <../authoring>`).

.. _network-authoring-whole-container-settings:

**********************************************************
 Settings that change a container's networking as a whole
**********************************************************

These settings of a container change its networking as a whole:
:api-field:`HostConfig.NetworkMode` ``host``, ``none`` and ``container:<name>``, and
:api-field:`NetworkDisabled` true. With them, the container shares the networking of the
host or of another container, or has none. The code that an expectation describes seldom
reads them, so a trace of that code does not show them. For each expectation about a
container, check what it states for a container with each of these settings, and narrow
its *Applies to* paragraph or add a case where the outcome differs. An example is the
limit on an expectation about connecting a running container to a network
(:ref:`network-readme-limits` in :doc:`README`).
