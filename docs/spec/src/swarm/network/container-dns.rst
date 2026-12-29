#######################################
 Container DNS surface area in a Swarm
#######################################

.. scope::
    :incomplete:

    the cases of :doc:`../../network/container-dns` that need a Swarm.

.. limit::

An expectation of this document that names a user-defined network
(:ref:`network-readme-networks-and-interfaces` in :doc:`../../network/README`), or the
user-defined networks of a container, in its *Applies to* paragraph or its statement
does not cover the node's gateway network (:ref:`swarm-network-readme-data-path` in
:doc:`README`) or an ingress network as such a network.

On Linux nodes, the expectations of :ref:`container-dns-names-and-answers` and
:ref:`container-dns-forwarding` in :doc:`../../network/container-dns` also hold for an
overlay network and for a container on it. On Linux nodes, an expectation of those
sections that names a bridge network also holds with an overlay network in place of that
bridge network. Where the embedded resolver has records for a name on one or more of the
querying container's overlay networks, an expectation of
:ref:`container-dns-names-and-answers` covers a query for the name only where each
endpoint that has the name and is on one of those overlay networks is on the node of the
querying container. An expectation of :ref:`container-dns-forwarding` holds with an
overlay network in place of a bridge network only where the containers that the
expectation names are all on one node.

.. _swarm-network-container-dns-names-and-answers:

*******************
 Names and answers
*******************

On a node in a Swarm, the order of the networks (:ref:`container-dns-names-and-answers`
in :doc:`../../network/container-dns`) puts the networks in these three groups, in this
order:

1. the Swarm-scoped networks other than the ingress network
2. the ingress network
3. the networks that are not Swarm-scoped

Inside each group, the rules of :ref:`container-dns-names-and-answers` in
:doc:`../../network/container-dns` order the networks, where the querying container has
at most 12 endpoints, its endpoint on the node's gateway network included. For a
querying container with more endpoints, the order of the networks inside a group is not
defined.

.. _swarm-network-container-dns-forwarding:

************
 Forwarding
************

On Windows nodes, the expectations of :ref:`container-dns-forwarding` in
:doc:`../../network/container-dns` that state what the embedded resolver forwards, or
how it answers a query that it forwards, also hold for a container that has an endpoint
on a network of the :driver:`overlay` driver and whose other endpoints, if any, are each
on a network of the :driver:`overlay` driver, or on a :driver:`nat` network that was
created without :drvopt:`com.docker.network.windowsshim.disable_gatewaydns` set to true.
