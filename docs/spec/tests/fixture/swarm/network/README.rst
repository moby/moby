#######################
 Networking in a Swarm
#######################

A subsystem in a subdirectory of another subsystem. It extends network and swarm, so its items use the
vocabularies of both.

.. spec-documents::

.. toctree::

    good
    broken

The spec documents of the subsystem are broken, which mirrors network/broken, and container-dns, which
mirrors no document. Only container-dns is listed:

.. _swarm-network-readme-documents-that-mirror-none:

.. documents-mirroring-none::

The README shows the networking rows of behavior_settings, not its own: the build warns about it.

.. vocabulary:: hostreq_tags
    :subsystem: swarm/network

.. vocabulary:: behavior_settings
    :subsystem: network

.. vocabulary:: cluster_settings
    :subsystem: swarm/network

.. _swarm-network-readme-limits:

********
 Limits
********

The README has two limits directives: the build warns about the second.

.. limits::

.. limits::
