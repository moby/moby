##############################
 Writing the networking specs
##############################

This document gives the rules for writing the networking specs, in addition to the rules
of :doc:`authoring.rst <../authoring>`. These rules are about the cases that tell the
outcomes of a DNS expectation apart, the implementations of :program:`iptables`, and the
codes, suffixes and abbreviations of the IDs of the networking specs. What the items of
the networking specs mean to a reader is in :doc:`README`.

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

.. _network-authoring-ids:

*****
 IDs
*****

Spec codes
==========

The networking specs have these codes, the SPEC part of an ID
(:ref:`authoring-ids-titles-and-labels` in :doc:`authoring.rst <../authoring>`):

.. vocabulary:: specs
    :subsystem: network

Area codes
==========

The networking specs have these codes, the AREA part of an ID
(:ref:`authoring-ids-titles-and-labels` in :doc:`authoring.rst <../authoring>`):

.. vocabulary:: areas
    :subsystem: network

Suffixes
========

Besides the suffixes of :doc:`authoring.rst <../authoring>`, a twin, partner or variant
of an expectation of the networking specs can extend that expectation's ID with one of
these:

.. vocabulary:: suffixes
    :subsystem: network

Abbreviations
=============

Besides the abbreviations of :doc:`authoring.rst <../authoring>`, a slug of the
networking specs can use these: ICC, IFACE (interface), IPT, NFT, NS (namespace), V4 and
V6.
