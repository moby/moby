############################
 Container DNS surface area
############################

.. scope::
    :incomplete:

    name resolution inside a container, whatever the drivers of the container's
    networks: the :file:`/etc/resolv.conf` that the daemon writes for a container, and
    the embedded resolver.

A :dfn:`valid` :resolv-opt:`ndots` is an integer of 0 or more.

A :dfn:`bridge-mode container` is a container whose :api-field:`HostConfig.NetworkMode`
is the default bridge.

A container's :dfn:`configured nameservers` are its :cli-flag:`--dns` nameservers or,
for a container created without them, the nameservers in the daemon's :daemon-json:`dns`
setting when the container last started. A container created without :cli-flag:`--dns`
nameservers, on a daemon without a :daemon-json:`dns` setting when the container last
started, has no configured nameservers.

.. limit::

On Linux nodes, an expectation of this spec does not cover a container for which any of
these holds:

- The container is attached only to the default bridge network, and has not had an
  endpoint on a user-defined network since it started.
- The container uses the host's network.
- The container is attached to the :network:`none` network.

An expectation of this spec does not cover a query that the embedded resolver forwards
to an upstream nameserver, where both of these hold:

- The query that the nameserver receives has an EDNS0 OPT record.
- The nameserver's answer over UDP is longer than the UDP size that the record
  advertises.

.. _container-dns-requirements:

**************
 Requirements
**************

.. req:: An internal-only container uses only configured nameservers on its networks
    :id: REQ-DNS-FWD-INTERNAL
    :source_kind: docs
    :source: https://github.com/moby/moby/security/advisories/GHSA-mq39-4gv4-mvpx, https://docs.docker.com/engine/release-notes/26.0/#2600, https://docs.docker.com/engine/release-notes/26.1/#2613, https://github.com/moby/moby/pull/47821, https://docs.docker.com/engine/release-notes/28/#2800
    :refines: PRIN-LEAST-ACCESS

    For a container connected only to internal networks, the daemon forwards no request
    to a nameserver outside the container's networks. The daemon also forwards no
    request from such a container to a nameserver from the host's /etc/resolv.conf,
    whatever the nameserver's address. The embedded resolver still forwards the queries
    of such a container to each of its configured nameservers whose address is in a
    subnet of one of the container's internal networks, where the container can reach
    that nameserver from its own network namespace.

.. req:: A name resolves over TCP as over UDP
    :id: REQ-DNS-NAMES-TCP
    :source_kind: observable
    :source: Clients whose resolver retries a query over TCP when the UDP answer has the TC bit set, as the resolver of glibc does. They rely on that retry to get every address of a name that has more addresses than a UDP answer holds, such as a network alias that many containers share

    The embedded resolver answers a DNS query over TCP as it answers the query over UDP,
    where it answers the query from its own records, or where the upstream nameservers
    to which it forwards the query answer the query over TCP as they answer it over UDP.
    Over UDP, the embedded resolver sets the TC bit in an answer that it truncates.

.. _container-dns-rationales:

************
 Rationales
************

.. _container-dns-host-requirements:

*******************
 Host requirements
*******************

.. _container-dns-kernel-facilities:

Kernel facilities
=================

.. hostreq:: nftables with the NAT expression
    :id: DNS-HOST-NFTABLES-NAT
    :kind: os
    :platforms: linux
    :kernel_options: NF_TABLES, NF_TABLES_IPV4, NFT_NAT, NFT_CHAIN_NAT_IPV4
    :when: nftables-backend

    *Needed when:* An expectation links it when a case of the expectation has a
    container or a task that sends a query to the embedded resolver. Without the
    facility, the daemon cannot set up the NAT rules for the embedded resolver in the
    container's network namespace.

    *Kernel options:* :kconfig:`NF_TABLES`, :kconfig:`NF_TABLES_IPV4`,
    :kconfig:`NFT_NAT`. Before Linux 5.1, also :kconfig:`NFT_CHAIN_NAT_IPV4`.

.. needextend:: type == "expectation" and "DNS-HOST-NFTABLES-NAT" in covered_by and ("linux" in platforms) and ("Forwarding" in sections or "Names and answers" in sections) and ("ctr" in vantage or "task" in vantage) and "DNS-HOST-NFTABLES-NAT" not in pins
    :+requires: DNS-HOST-NFTABLES-NAT

.. _container-dns-programs:

Programs
========

.. hostreq:: iptables with the nat table and the DNAT and SNAT targets
    :id: DNS-HOST-IPTABLES-COMMAND
    :kind: program
    :platforms: linux
    :when: iptables-backend

    *Facility:* :program:`iptables`, accepting the nat table and the :ipt-target:`DNAT`
    and :ipt-target:`SNAT` targets

    *Needed when:* An expectation links it when a case of the expectation has a
    container or a task that sends a query to the embedded resolver.

.. needextend:: type == "expectation" and "DNS-HOST-IPTABLES-COMMAND" in covered_by and ("linux" in platforms) and ("Forwarding" in sections or "Names and answers" in sections) and ("ctr" in vantage or "task" in vantage) and "DNS-HOST-IPTABLES-COMMAND" not in pins
    :+requires: DNS-HOST-IPTABLES-COMMAND

.. hostreq:: The nft command
    :id: DNS-HOST-NFT-COMMAND
    :kind: program
    :platforms: linux
    :when: nftables-backend, nft-command

    *Facility:* :program:`nft`

    *Needed when:* An expectation links it when a case of the expectation has a
    container or a task that sends a query to the embedded resolver.

.. needextend:: type == "expectation" and "DNS-HOST-NFT-COMMAND" in covered_by and ("linux" in platforms) and ("Forwarding" in sections or "Names and answers" in sections) and ("ctr" in vantage or "task" in vantage) and "DNS-HOST-NFT-COMMAND" not in pins
    :+requires: DNS-HOST-NFT-COMMAND

.. hostreq:: Kernel options for iptables
    :id: DNS-HOST-IPTABLES-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: NETFILTER, NETFILTER_XTABLES, NF_CONNTRACK, NF_NAT, NETFILTER_XT_NAT
    :when: iptables-backend

    *Needed when:* An expectation links it when a case of the expectation has a
    container or a task that sends a query to the embedded resolver. Without the
    facility, the daemon cannot set up the NAT rules for the embedded resolver in the
    container's network namespace.

    The kernel options that :program:`iptables` needs, whichever implementation provides
    it. *Kernel options:* :kconfig:`NETFILTER`, :kconfig:`NETFILTER_XTABLES`,
    :kconfig:`NF_CONNTRACK`, :kconfig:`NF_NAT`, :kconfig:`NETFILTER_XT_NAT`

.. needextend:: type == "expectation" and "DNS-HOST-IPTABLES-KERNEL" in covered_by and ("linux" in platforms) and ("Forwarding" in sections or "Names and answers" in sections) and ("ctr" in vantage or "task" in vantage) and "DNS-HOST-IPTABLES-KERNEL" not in pins
    :+requires: DNS-HOST-IPTABLES-KERNEL

.. hostreq:: Kernel options for iptables from iptables-legacy
    :id: DNS-HOST-IPTABLES-LEGACY-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: IP_NF_IPTABLES, IP_NF_NAT, IP_NF_IPTABLES_LEGACY, NETFILTER_XTABLES_LEGACY
    :when: iptables-backend, iptables-legacy

    *Needed when:* An expectation links it when a case of the expectation has a
    container or a task that sends a query to the embedded resolver. Without the
    facility, the daemon cannot set up the NAT rules for the embedded resolver in the
    container's network namespace.

    The kernel options that :program:`iptables` needs when iptables-legacy provides it.
    *Kernel options:* :kconfig:`IP_NF_IPTABLES`, :kconfig:`IP_NF_NAT`.
    :kconfig:`IP_NF_IPTABLES_LEGACY` from Linux 6.9, and
    :kconfig:`NETFILTER_XTABLES_LEGACY` from Linux 6.17.

.. needextend:: type == "expectation" and "DNS-HOST-IPTABLES-LEGACY-KERNEL" in covered_by and ("linux" in platforms) and ("Forwarding" in sections or "Names and answers" in sections) and ("ctr" in vantage or "task" in vantage) and "DNS-HOST-IPTABLES-LEGACY-KERNEL" not in pins
    :+requires: DNS-HOST-IPTABLES-LEGACY-KERNEL

.. hostreq:: Kernel options for iptables from iptables-nft
    :id: DNS-HOST-IPTABLES-NFT-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: NF_TABLES, NF_TABLES_IPV4, NFT_COMPAT, NFT_NAT, NFT_CHAIN_NAT_IPV4
    :when: iptables-backend, iptables-nft

    *Needed when:* An expectation links it when a case of the expectation has a
    container or a task that sends a query to the embedded resolver. Without the
    facility, the daemon cannot set up the NAT rules for the embedded resolver in the
    container's network namespace.

    The kernel options that :program:`iptables` needs when iptables-nft provides it.
    *Kernel options:* :kconfig:`NF_TABLES`, :kconfig:`NF_TABLES_IPV4`,
    :kconfig:`NFT_COMPAT`, :kconfig:`NFT_NAT`. Before Linux 5.1,
    :kconfig:`NFT_CHAIN_NAT_IPV4` in place of :kconfig:`NFT_NAT`.

.. needextend:: type == "expectation" and "DNS-HOST-IPTABLES-NFT-KERNEL" in covered_by and ("linux" in platforms) and ("Forwarding" in sections or "Names and answers" in sections) and ("ctr" in vantage or "task" in vantage) and "DNS-HOST-IPTABLES-NFT-KERNEL" not in pins
    :+requires: DNS-HOST-IPTABLES-NFT-KERNEL

.. _container-dns-host-configuration:

Host configuration
==================

.. _container-dns-file-resolv-conf:

*********************
 :file:`resolv.conf`
*********************

.. limit::

The expectations of this section hold for a :file:`/etc/resolv.conf` that has not
changed since the daemon wrote it.

.. _container-dns-names-and-answers:

*******************
 Names and answers
*******************

The :dfn:`order of the networks` ranks the querying container's networks on a Linux
node. On a node that is not in a Swarm, the order of the networks follows these rules,
in this order:

1. Endpoints with a higher :api-field:`GwPriority` first.
2. Networks that are not ``internal`` first.
3. Endpoints that give the querying container a gateway or a default route for more IP
   versions first. This rule applies whether or not the querying container's default
   route for a version goes through those endpoints.
4. Network names in byte order.

Each rule orders only the networks that the earlier rules leave equal.

.. expectation:: A name with records gets the same answer over TCP as over UDP
    :id: DNS-NAMES-TCP
    :observed_from: ctr
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-DNS-NAMES-TCP

    *Applies to:* A querying container, and a name that the embedded resolver has
    records for on one of the querying container's networks

    The embedded resolver answers an A, AAAA or MX query for the name over UDP and over
    TCP from its own records, without forwarding the query, with the same rcode over
    both. The answer over TCP has every record of the answer over UDP. The answer over
    UDP has every record of the answer over TCP, or has the TC bit. In this expectation,
    the records of an answer are those of its answer section.

.. _container-dns-forwarding:

************
 Forwarding
************

.. limit::

On Windows nodes, the expectations of this section that state what the embedded resolver
forwards, or how it answers a query that it forwards, hold for a container whose
endpoints are each on a :driver:`nat` network that was created without
:drvopt:`com.docker.network.windowsshim.disable_gatewaydns` set to true.

An expectation of this section that says that the embedded resolver forwards a query
upstream does not cover a container whose configured nameservers are all ``127.0.0.11``.
A sentence that says where the queries that the embedded resolver sends arrive, or that
the embedded resolver sends no query, does not say that the embedded resolver forwards a
query.

.. expectation:: A forwarded query gets the same answer over TCP as over UDP
    :id: DNS-FWD-TCP
    :observed_from: ctr
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-DNS-NAMES-TCP

    *Applies to:* A querying container, and a question that the embedded resolver
    forwards to the querying container's upstream nameservers for a query over UDP,
    where each of those nameservers receives each query with that question that the
    embedded resolver sends it, over UDP and over TCP, and answers it within 1 second,
    and all of those answers have the same rcode and the same records in any order

    The embedded resolver answers a query with that question over UDP and over TCP, with
    the same rcode over both. The answer over TCP has every record of the answer over
    UDP. The answer over UDP has every record of the answer over TCP, or has the TC bit.
    In this expectation, the records of an answer are those of its answer section,
    without their TTLs.

.. expectation:: A forwarded answer over UDP has every record, whatever its size
    :id: DNS-FWD-TCP-UNTRUNCATED
    :observed_from: ctr
    :depends_on: none
    :platforms: linux, windows
    :exact_form_of: DNS-FWD-TCP

    *Applies to:* A querying container, and a question that the embedded resolver
    forwards to the querying container's upstream nameservers for a query over UDP,
    where each of those nameservers receives each query with that question that the
    embedded resolver sends it, over UDP and over TCP, and answers it within 1 second,
    and all of those answers have the same rcode and the same records in any order

    The answer of the embedded resolver over UDP to a query with that question has every
    record of its answer over TCP to such a query, also where the query over UDP has no
    EDNS0 OPT record and the answer over UDP is longer than 512 bytes. In this
    expectation, the records of an answer are those of its answer section, without their
    TTLs.

.. expectation:: An internal-only container never queries unreachable or host nameservers
    :id: DNS-FWD-INTERNAL
    :observed_from: ctr, node, underlay
    :depends_on: none
    :platforms: linux
    :refines: REQ-DNS-FWD-INTERNAL

    *Applies to:* Linux nodes whose daemon has any :daemon-json:`dns` setting or has
    none, with a container that has one or more networks, each of them ``internal``

    No query of the container that the embedded resolver sends to a nameserver arrives
    at a listener at which a query that the container itself sends from its own network
    namespace, to the same address and port, would not arrive. Where the container has
    no configured nameservers, or each of its configured nameservers is ``127.0.0.11``,
    the embedded resolver sends no DNS query message for a query of the container onto
    any interface of the container's network namespace or of the node's host network
    namespace, whatever nameservers, if any, the host's :file:`resolv.conf` names. A DNS
    query message is a DNS message whose QR bit is 0.

.. expectation:: An internal-only container resolves through a nameserver on its networks
    :id: DNS-FWD-INTERNAL-NETWORK-NAMESERVER
    :observed_from: ctr
    :depends_on: os-linux
    :platforms: linux
    :refines: REQ-DNS-FWD-INTERNAL
    :requires: BR-HOST-NETNS-VETH-BRIDGE

    *Applies to:* A Linux node with all of these:

    - an ``internal`` bridge network N that was created without
      :drvopt:`com.docker.network.bridge.enable_icc`
    - a running container S on N, in which a DNS server listens on UDP and TCP port 53
      at S's IPv4 address on N and has an A record for a name X of two or more labels,
      such as ``ns.example``
    - a running container C that is attached only to ``internal`` networks, N among
      them, and that was created with :cli-flag:`--dns` naming only S's IPv4 address on
      N, where no endpoint on C's networks has the name X, and X is not
      :dns-name:`<name>.<network>` for one of C's networks

    From C, X resolves to the address that S's A record for X gives, for a query over
    UDP and for a query over TCP.

.. _container-dns-port-53-in-the-container:

**************************
 Port 53 in the container
**************************

.. _container-dns-deliberately-not-asserted:

***************************
 Deliberately not asserted
***************************

- The comments the daemon writes into :file:`resolv.conf`, such as the file's header and
  the comment that records where :resolv-opt:`ndots` came from.
- The firewall rules that the daemon programs in a container's network namespace:
  whether they exist, their content and names, and the hooks and priorities of their
  base chains.
