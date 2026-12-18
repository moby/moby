<!-- Code generated from src/swarm/network/container-dns.rst by "make md". DO NOT EDIT. -->

# Container DNS surface area in a Swarm

Scope: the cases of [Container DNS surface area](../../network/container-dns.md) that need a Swarm.

This document is not yet complete.

An expectation of this document that names a user-defined network
([Networks and interfaces](../../network/README.md#network-readme-networks-and-interfaces) in [Networking behavior specifications](../../network/README.md)), or the
user-defined networks of a container, in its *Applies to* paragraph or its statement
does not cover the node's gateway network ([Data path](README.md#swarm-network-readme-data-path) in
[Swarm networking behavior specifications](README.md)) or an ingress network as such a network.

On Linux nodes, the expectations of [Names and answers](../../network/container-dns.md#container-dns-names-and-answers) and
[Forwarding](../../network/container-dns.md#container-dns-forwarding) in [Container DNS surface area](../../network/container-dns.md) also hold for an
overlay network and for a container on it. On Linux nodes, an expectation of those
sections that names a bridge network also holds with an overlay network in place of that
bridge network. Where the embedded resolver has records for a name on one or more of the
querying container's overlay networks, an expectation of
[Names and answers](../../network/container-dns.md#container-dns-names-and-answers) covers a query for the name only where each
endpoint that has the name and is on one of those overlay networks is on the node of the
querying container. An expectation of [Forwarding](../../network/container-dns.md#container-dns-forwarding) holds with an
overlay network in place of a bridge network only where the containers that the
expectation names are all on one node.

<a id="swarm-network-container-dns-names-and-answers"></a>

## Names and answers

On a node in a Swarm, the order of the networks ([Names and answers](../../network/container-dns.md#container-dns-names-and-answers)
in [Container DNS surface area](../../network/container-dns.md)) puts the networks in these three groups, in this
order:

1. the Swarm-scoped networks other than the ingress network
2. the ingress network
3. the networks that are not Swarm-scoped

Inside each group, the rules of [Names and answers](../../network/container-dns.md#container-dns-names-and-answers) in
[Container DNS surface area](../../network/container-dns.md) order the networks, where the querying container has
at most 12 endpoints, its endpoint on the node's gateway network included. For a
querying container with more endpoints, the order of the networks inside a group is not
defined.

<a id="swarm-network-container-dns-forwarding"></a>

## Forwarding

On Windows nodes, the expectations of [Forwarding](../../network/container-dns.md#container-dns-forwarding) in
[Container DNS surface area](../../network/container-dns.md) that state what the embedded resolver forwards, or
how it answers a query that it forwards, also hold for a container that has an endpoint
on a network of the `overlay` driver and whose other endpoints, if any, are each
on a network of the `overlay` driver, or on a `nat` network that was
created without `com.docker.network.windowsshim.disable_gatewaydns` set to true.
