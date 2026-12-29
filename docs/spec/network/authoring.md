<!-- Code generated from src/network/authoring.rst by "make md". DO NOT EDIT. -->

# Writing the networking specs

This document gives the rules for writing the networking specs, in addition to the rules
of [authoring.rst](../authoring.md). These rules are about the cases that tell the
outcomes of a DNS expectation apart, the implementations of **iptables**, and the
settings that change a container's networking as a whole. What the items of the
networking specs mean to a reader is in [Networking behavior specifications](README.md).

<a id="network-authoring-a-case-that-tells-the-outcomes-apart"></a>

## A case that tells the outcomes apart

Besides the examples of [A case that tells the outcomes apart](../authoring.md#authoring-a-case-that-tells-the-outcomes-apart) in
[authoring.rst](../authoring.md), these examples hold for the networking specs:

- An expectation about forwarding names a nameserver that has the record.
- An expectation that the resolver skips a nameserver names another nameserver after the
  skipped nameserver.
- An expectation that a DNS lookup finds a renamed container by its new name names a new
  name that differs from the old name in more than letter case, since DNS compares names
  regardless of case.

<a id="network-authoring-host-requirements"></a>

## Host requirements

The implementations of **iptables** and **ip6tables** are iptables-legacy
and iptables-nft, with the `when` settings of the same names
([What a host requirement names](../authoring.md#authoring-what-a-host-requirement-names) in [authoring.rst](../authoring.md)).

<a id="network-authoring-whole-container-settings"></a>

## Settings that change a container's networking as a whole

These settings of a container change its networking as a whole:
`HostConfig.NetworkMode` `host`, `none` and `container:<name>`, and
`NetworkDisabled` true. With them, the container shares the networking of the
host or of another container, or has none. The code that an expectation describes seldom
reads them, so a trace of that code does not show them. For each expectation about a
container, check what it states for a container with each of these settings, and narrow
its *Applies to* paragraph or add a case where the outcome differs. An example is the
limit on an expectation about connecting a running container to a network
([Limits](README.md#network-readme-limits) in [Networking behavior specifications](README.md)).
