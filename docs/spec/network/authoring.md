<!-- Code generated from src/network/authoring.rst by "make md". DO NOT EDIT. -->

# Writing the networking specs

This document gives the rules for writing the networking specs, in addition to the rules
of [authoring.rst](../authoring.md). These rules are about the cases that tell the
outcomes of a DNS expectation apart, the implementations of **iptables**, and the
codes, suffixes and abbreviations of the IDs of the networking specs. What the items of
the networking specs mean to a reader is in [Networking behavior specifications](README.md).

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

<a id="network-authoring-ids"></a>

## IDs

### Spec codes

The networking specs have these codes, the SPEC part of an ID
([IDs, titles and labels](../authoring.md#authoring-ids-titles-and-labels) in [authoring.rst](../authoring.md)):

| Code   | Documents         |
|--------|-------------------|
| `NET`  | network-common    |
| `BR`   | bridge-networking |
| `IPVL` | ipvlan-networking |
| `DNS`  | container-dns     |

### Area codes

The networking specs have these codes, the AREA part of an ID
([IDs, titles and labels](../authoring.md#authoring-ids-titles-and-labels) in [authoring.rst](../authoring.md)):

| Document          | Section                        | Area      |
|-------------------|--------------------------------|-----------|
| network-common    | Network API                    | `API`     |
| network-common    | Endpoint interfaces            | `IFACE`   |
| network-common    | The macvlan driver             | `MACVLAN` |
| network-common    | Default gateway                | `GW`      |
| network-common    | `/etc/hosts`                   | `HOSTS`   |
| network-common    | Driver properties              | `DRVPROP` |
| network-common    | Daemon restart                 | `RESTART` |
| bridge-networking | Base-chain priorities          | `PRIO`    |
| bridge-networking | `DOCKER-USER`                  | `USER`    |
| bridge-networking | Cross-generation cleanup       | `CLEAN`   |
| bridge-networking | Firewall backend and firewalld | `FW`      |
| bridge-networking | Rule content                   | `RULES`   |
| bridge-networking | Network and endpoint options   | `OPT`     |
| bridge-networking | Isolation                      | `ISO`     |
| bridge-networking | Port publishing                | `PUB`     |
| bridge-networking | Egress                         | `EGRESS`  |
| bridge-networking | Gateway modes                  | `GWMODE`  |
| bridge-networking | Default gateway                | `GW`      |
| bridge-networking | Hosts without IPv6             | `NOV6`    |
| ipvlan-networking | Endpoint options               | `OPT`     |
| ipvlan-networking | Networks and interfaces        | `NETIF`   |
| container-dns     | `resolv.conf`                  | `RESOLV`  |
| container-dns     | Names and answers              | `NAMES`   |
| container-dns     | Forwarding                     | `FWD`     |
| container-dns     | Port 53 in the container       | `PORT53`  |

### Suffixes

Besides the suffixes of [authoring.rst](../authoring.md), a twin, partner or variant
of an expectation of the networking specs can extend that expectation's ID with one of
these:

| Suffix         | Meaning                                        |
|----------------|------------------------------------------------|
| `-V4`, `-V6`   | The IP-version variant of an expectation       |
| `-NFT`, `-IPT` | The firewall-backend variant of an expectation |

### Abbreviations

Besides the abbreviations of [authoring.rst](../authoring.md), a slug of the
networking specs can use these: ICC, IFACE (interface), IPT, NFT, NS (namespace), V4 and
V6.
