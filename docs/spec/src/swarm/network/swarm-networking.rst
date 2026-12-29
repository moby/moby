###############################
 Swarm networking surface area
###############################

.. scope::
    :incomplete:

    Swarm networking: the cluster settings that change its verdicts, the node addresses
    of init and join, Swarm-scoped networks, the overlay network driver's options and
    networks, and the ingress network.

.. _swarm-networking-requirements:

**************
 Requirements
**************

.. req:: A container whose network attachment fails does not start
    :id: REQ-SWARM-ATTACH-FAILURE-START
    :source_kind: docs
    :source: api/openapi.yaml: operation ContainerStart, https://docs.docker.com/engine/containers/run/#exit-status, https://docs.docker.com/engine/release-notes/23.0/#2303

    When the daemon cannot attach a container to the container's network, both of these
    hold:

    - The start request is refused.
    - docker run exits non-zero (125 for a daemon error).

.. req:: An overlay named ingress with the internal label is the ingress network
    :id: REQ-SWARM-INGRESS-LEGACY-FORM
    :source_kind: issue
    :source: https://github.com/moby/swarmkit/pull/2028: the maintainers' request that the API definition of the flag say so, swarmkit api/specs.proto: NetworkSpec.Ingress

    Ingress networks created before the Ingress flag existed have the name ingress and
    the label com.docker.swarm.internal instead of the flag. Such a network is the
    ingress network.

.. req:: The ingress network can be deleted and created again with custom options
    :id: REQ-SWARM-INGRESS-REPLACEABLE
    :source_kind: docs
    :source: https://docs.docker.com/engine/swarm/networking/#customize-ingress, https://docs.docker.com/reference/cli/docker/network/create/#ingress, https://github.com/moby/moby/pull/31714

    Once no service publishes ports through the ingress network, an operator can delete
    the ingress network and create it again with --ingress. The new ingress network can
    have any name, and a custom subnet, gateway and driver options, such as its MTU or
    encryption. While no ingress network exists, services cannot publish ports through
    the routing mesh.

.. req:: A swarm has at most one ingress network
    :id: REQ-SWARM-INGRESS-SINGLE
    :source_kind: docs
    :source: https://docs.docker.com/engine/swarm/networking/#customize-ingress, https://docs.docker.com/reference/cli/docker/network/create/#ingress

    At most one network that GET /networks on a manager lists with Ingress true exists
    in a Swarm at a time. A request to create a second such network is refused.

.. req:: Standalone containers attach only to attachable Swarm networks
    :id: REQ-SWARM-NETWORK-ATTACHABLE
    :source_kind: docs
    :source: https://docs.docker.com/reference/cli/docker/network/create/, https://docs.docker.com/engine/network/drivers/overlay/#attach-a-container-to-an-overlay-network, https://docs.docker.com/reference/api/engine/version/v1.54/#tag/Network/operation/NetworkConnect

    By default a Swarm-scoped network accepts only Swarm services. A Swarm-scoped
    network that is created with Attachable also accepts standalone containers through
    docker run and docker network connect, on any node of the Swarm.

.. req:: A Swarm network of a local driver takes each node's config-only network
    :id: REQ-SWARM-NETWORK-CONFIG-FROM
    :source_kind: docs
    :source: https://docs.docker.com/reference/cli/docker/network/create/#swarm-networks-with-local-scope-drivers, https://docs.docker.com/reference/api/engine/version/v1.54/#tag/Network/operation/NetworkCreate

    An operator can promote a network of a node-local driver to scope swarm, and
    services can use that network. Each node takes its node-specific configuration, such
    as the subnet, from its own config-only network with the name that --config-from
    gives.

.. req:: A Swarm service can use the host network
    :id: REQ-SWARM-SERVICE-HOST-NETWORK
    :source_kind: docs
    :source: https://docs.docker.com/engine/network/drivers/host/

    A Swarm service can use the host network, by passing --network host to docker
    service create. The service's containers then send data using the host network of
    the daemon and the ports of that host network.

.. req:: Every manager lists a Swarm network with scope swarm
    :id: REQ-SWARM-NETWORK-SCOPE-VISIBLE
    :source_kind: docs
    :source: https://docs.docker.com/engine/swarm/services/#connect-the-service-to-an-overlay-network, https://docs.docker.com/engine/swarm/networking/#create-an-overlay-network, https://docs.docker.com/reference/api/engine/version/v1.54/#tag/Network/operation/NetworkInspect, https://docs.docker.com/reference/api/engine/version-history/#v129-api-changes

    After an overlay network is created in swarm mode, all manager nodes have access to
    it. After an overlay network is created in swarm mode, network ls and network
    inspect on any manager node report the network with its driver and the scope swarm.
    After an overlay network is created in swarm mode, a worker node reports the
    network, with its driver and the scope swarm, only while the worker node has a local
    attachment to the network. The scope parameter of the network list and inspect
    requests selects networks by scope.

.. req:: A static address that is not available makes the container fail to start
    :id: REQ-SWARM-NETWORK-STATIC-ADDRESS
    :source_kind: docs
    :source: https://docs.docker.com/reference/cli/docker/network/connect/#ip, https://docs.docker.com/reference/cli/docker/network/connect/#network-implications-of-stopping-pausing-or-restarting-containers

    A container's requested IP address on a network is applied when the container
    starts. If that address is no longer available when the container starts, the
    container fails to start. An address from outside the IPRange of the network's
    subnet is not given to a container that does not request that address while its
    holder is off the network.

.. req:: An overlay network uses the subnet, gateway and IP range it is given
    :id: REQ-SWARM-NETWORK-SUBNET-CONFIG
    :source_kind: docs
    :source: https://docs.docker.com/engine/swarm/networking/#configure-the-subnet-and-gateway, https://docs.docker.com/reference/cli/docker/network/create/

    An overlay network can be created with its own subnets, gateways and IP ranges in
    place of a subnet that the Swarm allocates. Each address that the network allocates
    in a subnet with an IP range, such as a container address, is then inside that
    subnet's IP range. A subnet without an IP range allocates from the whole subnet.

.. req:: A Swarm network is extended to a worker that uses it
    :id: REQ-SWARM-NETWORK-WORKER-ON-DEMAND
    :source_kind: docs
    :source: https://docs.docker.com/engine/swarm/services/#connect-the-service-to-an-overlay-network, https://docs.docker.com/engine/network/drivers/overlay/#use-an-overlay-network-for-standalone-containers

    A Swarm network is extended to a worker when a service task or an attached container
    on that worker needs it.

.. _swarm-networking-rationales:

************
 Rationales
************

.. rationale:: A worker is given only the cluster state that its own workloads use
    :id: RAT-SWARM-WORKER-HOLDS-WHAT-IT-USES

    The managers hold the cluster object and every Swarm-scoped network. A worker has no
    access to their store. A worker holds a network when a task or an attached
    standalone container on that worker uses that network
    (:need:`REQ-SWARM-NETWORK-WORKER-ON-DEMAND`). A worker also holds an ingress network
    created with :api-field:`Ingress` set, through the local attachment that every node
    has to it (:ref:`swarm-network-readme-terms-of-a-swarm` in :doc:`README`). A worker
    holds no other network and not the cluster object. What a worker's API reports
    follows from what the worker holds. A worker that starts to report
    :api-field:`Swarm.Cluster` has been given more of the cluster's state than before.
    So has a worker that starts to report a network other than these. How much of that
    state reaches the workers is a design decision about the cluster. That amount should
    not change as a side effect.

.. _swarm-networking-host-requirements:

*******************
 Host requirements
*******************

.. _swarm-networking-kernel-facilities:

Kernel facilities
=================

.. hostreq:: XFRM with ESP in transport mode and rfc4106(gcm(aes))
    :id: SWARM-HOST-XFRM
    :kind: os
    :platforms: linux
    :kernel_options: XFRM, XFRM_USER, XFRM_ALGO, INET_ESP, CRYPTO_AES, CRYPTO_GCM, CRYPTO_SEQIV, INET_XFRM_MODE_TRANSPORT, INET6_ESP, INET6_XFRM_MODE_TRANSPORT
    :when: swarm
    :tags: encrypted

    *Facility:* XFRM, with ESP in transport mode for the IP version of the node's
    data-path address, and the AEAD algorithm ``rfc4106(gcm(aes))`` with a 64-bit ICV

    *Needed when:* An expectation links it when a case of the expectation has an
    encrypted overlay network.

    *Kernel options:* :kconfig:`XFRM`, :kconfig:`XFRM_USER`, :kconfig:`XFRM_ALGO`,
    :kconfig:`CRYPTO_AES`, :kconfig:`CRYPTO_GCM`, :kconfig:`CRYPTO_SEQIV`. On a node
    whose data-path address is an IPv4 address, also :kconfig:`INET_ESP`, and, before
    Linux 5.2, :kconfig:`INET_XFRM_MODE_TRANSPORT`. On a node whose data-path address is
    an IPv6 address, also :kconfig:`INET6_ESP`, and, before Linux 5.2,
    :kconfig:`INET6_XFRM_MODE_TRANSPORT`.

.. hostreq:: VXLAN devices
    :id: SWARM-HOST-VXLAN
    :kind: os
    :platforms: linux
    :kernel_options: VXLAN
    :when: swarm

    *Needed when:*

.. needextend:: type == "expectation" and "SWARM-HOST-VXLAN" in covered_by and ("linux" in platforms) and "SWARM-HOST-VXLAN" not in pins
    :+requires: SWARM-HOST-VXLAN

.. hostreq:: Network namespaces, veth pairs and Linux bridges
    :id: SWARM-HOST-NETNS-VETH-BRIDGE
    :kind: os
    :platforms: linux
    :kernel_options: NET_NS, VETH, BRIDGE
    :when: swarm

    *Needed when:*

.. needextend:: type == "expectation" and "SWARM-HOST-NETNS-VETH-BRIDGE" in covered_by and ("linux" in platforms) and "SWARM-HOST-NETNS-VETH-BRIDGE" not in pins and "BR-HOST-NETNS-VETH-BRIDGE" not in pins
    :+requires: SWARM-HOST-NETNS-VETH-BRIDGE

.. hostreq:: Netfilter hooks for bridged traffic
    :id: SWARM-HOST-BR-NETFILTER
    :kind: os
    :platforms: linux
    :kernel_options: BRIDGE_NETFILTER
    :when: iptables, swarm

    *Facility:* Netfilter hooks for bridged traffic (``br_netfilter``)

    *Needed when:*

    Without the facility, the daemon cannot set up the :network:`docker_gwbridge`
    network where :sysctl:`net.ipv4.ip_forward` is 1 when the daemon sets up that
    network. That holds whether the daemon or the host set that value. That holds when
    the daemon creates the network, and when the daemon restores a
    :network:`docker_gwbridge` network that exists. A task or a container then does not
    start on the node when both of these hold for its networks:

    - At least one of its networks is a network of the :driver:`overlay` driver, and is
      not ``internal``.
    - Each of its networks that is not ``internal`` is a network of the
      :driver:`overlay` driver.

    An example is a task whose only network is an overlay network that is not
    ``internal``. A task or a container whose networks are all ``internal`` overlay
    networks gets no endpoint on the :network:`docker_gwbridge` network
    (:ref:`swarm-network-network-common-default-gateway` in :doc:`network-common`). This
    requirement does not say whether a task or a container starts when it has a
    non-internal network of the :driver:`overlay` driver, and also a non-internal
    network of another driver. :ref:`swarm-network-network-common-default-gateway` in
    :doc:`network-common` covers that case for a standalone container on an
    ``attachable`` overlay network and a bridge network. This requirement also does not
    say whether a task or a container starts where the node lost the facility after the
    current start of the daemon, and the daemon created the :network:`docker_gwbridge`
    network, or set it up again, before the node lost the facility.

.. needextend:: type == "expectation" and "SWARM-HOST-BR-NETFILTER" in covered_by and ("linux" in platforms) and "SWARM-HOST-BR-NETFILTER" not in pins
    :+requires: SWARM-HOST-BR-NETFILTER

.. hostreq:: nftables with route chains and secpath matching
    :id: SWARM-HOST-NFTABLES-ROUTE-CHAINS
    :kind: os
    :platforms: linux
    :kernel_options: NF_TABLES, NF_TABLES_IPV4, NF_TABLES_IPV6, XFRM, NFT_CHAIN_ROUTE_IPV4, NFT_CHAIN_ROUTE_IPV6
    :when: nftables-backend, swarm

    *Needed when:*

    The overlay driver programs its table each time it sets up a subnet of one of its
    networks. Without the facility, the overlay driver cannot program its table. The
    setup of that subnet then fails. A task or a container that has an endpoint on that
    network then does not start on the node.

    *Kernel options:* :kconfig:`NF_TABLES`, :kconfig:`NF_TABLES_IPV4`,
    :kconfig:`NF_TABLES_IPV6`, and :kconfig:`XFRM`, which the ``meta secpath``
    expression of the overlay driver's table needs, also on a node that has no encrypted
    overlay network. Before Linux 5.2, also :kconfig:`NFT_CHAIN_ROUTE_IPV4` and
    :kconfig:`NFT_CHAIN_ROUTE_IPV6`.

.. needextend:: type == "expectation" and "SWARM-HOST-NFTABLES-ROUTE-CHAINS" in covered_by and ("linux" in platforms) and "SWARM-HOST-NFTABLES-ROUTE-CHAINS" not in pins
    :+requires: SWARM-HOST-NFTABLES-ROUTE-CHAINS

.. _swarm-networking-programs:

Programs
========

.. hostreq:: iptables with the tables, targets and matches it needs
    :id: SWARM-HOST-IPTABLES-COMMAND
    :kind: program
    :platforms: linux
    :when: iptables-backend, swarm

    *Facility:* :program:`iptables`, accepting the filter, mangle and nat tables, the
    :ipt-target:`MARK`, :ipt-target:`DNAT`, :ipt-target:`SNAT` and
    :ipt-target:`REDIRECT` targets, and the ``ipvs``, ``conntrack``, ``mark``, ``bpf``,
    ``policy``, ``owner``, ``tcp``, ``udp`` and ``sctp`` matches

    *Needed when:* An expectation links it when a case of the expectation has traffic to
    a VIP or to a port that a service publishes in ingress mode, or has an encrypted
    overlay network.

.. hostreq:: ip6tables with the tables, targets and matches it needs
    :id: SWARM-HOST-IP6TABLES-COMMAND
    :kind: program
    :platforms: linux
    :when: iptables-backend, swarm
    :tags: encrypted

    *Facility:* On a node whose data-path address is an IPv6 address,
    :program:`ip6tables`, accepting the filter and mangle tables, the :ipt-target:`MARK`
    target, and the ``bpf``, ``policy``, ``owner``, ``mark`` and ``udp`` matches

    *Needed when:* An expectation links it when a case of the expectation has an
    encrypted overlay network.

.. needextend:: type == "expectation" and ("linux" in platforms) and "SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL" in requires and "SWARM-HOST-IP6TABLES-COMMAND" not in pins
    :+requires: SWARM-HOST-IP6TABLES-COMMAND

.. hostreq:: nft accepting the overlay driver's table
    :id: SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND
    :kind: program
    :platforms: linux
    :when: nftables-backend, swarm, nft-command

    *Facility:* :program:`nft`, accepting sets declared with ``typeof``, base chains of
    type ``route`` on the ``output`` hook, and the ``meta secpath`` and ``meta skuid``
    expressions

    *Needed when:*

    The overlay driver programs its table each time it sets up a subnet of one of its
    networks. The setup of that subnet fails when the overlay driver cannot program its
    table.

.. needextend:: type == "expectation" and "SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND" in covered_by and ("linux" in platforms) and "SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND" not in pins
    :+requires: SWARM-HOST-NFT-OVERLAY-TABLE-COMMAND

.. hostreq:: Kernel options for iptables
    :id: SWARM-HOST-IPTABLES-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: NETFILTER, NETFILTER_ADVANCED, NETFILTER_XTABLES, NF_CONNTRACK, NF_NAT, NETFILTER_XT_TARGET_MASQUERADE, NETFILTER_XT_MATCH_ADDRTYPE, NETFILTER_XT_MATCH_CONNTRACK, IP_NF_NAT, IP_NF_TARGET_MASQUERADE
    :when: iptables-backend, swarm

    *Needed when:*

    Without the facility, a daemon with its default bridge network and the daemon option
    :daemon-json:`iptables` true does not start.

    The kernel options that :program:`iptables` needs, whichever implementation provides
    it. *Kernel options:* :kconfig:`NETFILTER`, :kconfig:`NETFILTER_ADVANCED`,
    :kconfig:`NETFILTER_XTABLES`, :kconfig:`NF_CONNTRACK`, :kconfig:`NF_NAT`,
    :kconfig:`NETFILTER_XT_TARGET_MASQUERADE`, :kconfig:`NETFILTER_XT_MATCH_ADDRTYPE`,
    :kconfig:`NETFILTER_XT_MATCH_CONNTRACK`. Before Linux 5.2, :kconfig:`IP_NF_NAT` and
    :kconfig:`IP_NF_TARGET_MASQUERADE` in place of
    :kconfig:`NETFILTER_XT_TARGET_MASQUERADE`.

.. needextend:: type == "expectation" and "SWARM-HOST-IPTABLES-KERNEL" in covered_by and ("linux" in platforms) and "SWARM-HOST-IPTABLES-KERNEL" not in pins
    :+requires: SWARM-HOST-IPTABLES-KERNEL

.. hostreq:: Kernel options for iptables from iptables-legacy
    :id: SWARM-HOST-IPTABLES-LEGACY-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: IP_NF_IPTABLES, IP_NF_FILTER, IP_NF_NAT, IP_NF_RAW, IP_NF_IPTABLES_LEGACY, NETFILTER_XTABLES_LEGACY
    :when: iptables-backend, iptables-legacy, swarm

    *Needed when:*

    Without a kernel option of this requirement other than :kconfig:`IP_NF_RAW`, a
    daemon with the daemon option :daemon-json:`iptables` true does not start. A daemon
    with :daemon-json:`iptables` false starts without the facility. The daemon adds the
    iptables rules of each of these items whatever the value of :daemon-json:`iptables`.
    Each of these items fails on the node where the item needs a rule that a missing
    kernel option of this requirement provides:

    - a task of a service that publishes a port in ingress mode
    - the setup of a subnet of an encrypted overlay network, and with it the start of a
      task or a container that has an endpoint on that network
    - the load balancing of traffic to a VIP or to a port that a service publishes in
      ingress mode

    For a failure of that load balancing, the node logs an error that contains
    :log:`Failed to add firewall mark rule`. None of these items needs a rule of the raw
    table, which :kconfig:`IP_NF_RAW` provides.

    A daemon with :daemon-json:`iptables` true that lacks only :kconfig:`IP_NF_RAW`
    starts. It then cannot add the rule of the raw table that it adds for each endpoint
    with an IPv4 address on a bridge network that is not ``internal`` and whose gateway
    mode for IPv4 is ``nat`` or not set, where the daemon option
    :daemon-json:`allow-direct-routing` is false. The node's gateway network is such a
    network. A task or a container that has such an endpoint does not start on the node.

    The kernel options that :program:`iptables` needs when iptables-legacy provides it.
    *Kernel options:* :kconfig:`IP_NF_IPTABLES`, :kconfig:`IP_NF_FILTER`,
    :kconfig:`IP_NF_NAT`, :kconfig:`IP_NF_RAW`. :kconfig:`IP_NF_IPTABLES_LEGACY` from
    Linux 6.9, and :kconfig:`NETFILTER_XTABLES_LEGACY` from Linux 6.17.

.. needextend:: type == "expectation" and "SWARM-HOST-IPTABLES-LEGACY-KERNEL" in covered_by and ("linux" in platforms) and "SWARM-HOST-IPTABLES-LEGACY-KERNEL" not in pins
    :+requires: SWARM-HOST-IPTABLES-LEGACY-KERNEL

.. hostreq:: The mangle table from iptables-legacy
    :id: SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: IP_NF_MANGLE, NETFILTER_XT_MARK
    :when: iptables-backend, iptables-legacy, swarm

    *Facility:* The mangle table and the :ipt-target:`MARK` target of
    :program:`iptables` when iptables-legacy provides it

    *Needed when:* An expectation links it when a case of the expectation has traffic to
    a VIP or to a port that a service publishes in ingress mode, or has an encrypted
    overlay network. Without the facility, the setup of a subnet of an encrypted overlay
    network on the node fails. A task or a container that has an endpoint on that
    network then does not start on the node. For a VIP or a port that a service
    publishes in ingress mode, the node logs an error that contains :log:`Failed to add
    firewall mark rule`. The node then does not load-balance the traffic to that VIP or
    port.

    *Kernel options:* :kconfig:`IP_NF_MANGLE`, :kconfig:`NETFILTER_XT_MARK`

.. hostreq:: Kernel options for iptables from iptables-nft
    :id: SWARM-HOST-IPTABLES-NFT-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: NF_TABLES, NF_TABLES_IPV4, NFT_COMPAT, NFT_NAT, NFT_CHAIN_NAT_IPV4, NETFILTER_XT_MARK
    :when: iptables-backend, iptables-nft, swarm

    *Needed when:*

    Without the facility, a daemon with the daemon option :daemon-json:`iptables` true
    does not start. A daemon with :daemon-json:`iptables` false starts without the
    facility. The daemon adds the iptables rules of each of these items whatever the
    value of :daemon-json:`iptables`. Each of these items fails on the node where the
    item needs a rule that a missing kernel option of this requirement provides:

    - a task of a service that publishes a port in ingress mode
    - the setup of a subnet of an encrypted overlay network, and with it the start of a
      task or a container that has an endpoint on that network
    - the load balancing of traffic to a VIP or to a port that a service publishes in
      ingress mode

    For a failure of that load balancing, the node logs an error that contains
    :log:`Failed to add firewall mark rule`.

    The kernel options that :program:`iptables` needs when iptables-nft provides it.
    *Kernel options:* :kconfig:`NF_TABLES`, :kconfig:`NF_TABLES_IPV4`,
    :kconfig:`NFT_COMPAT`, :kconfig:`NFT_NAT`, :kconfig:`NETFILTER_XT_MARK`. Before
    Linux 5.1, :kconfig:`NFT_CHAIN_NAT_IPV4` in place of :kconfig:`NFT_NAT`.

.. needextend:: type == "expectation" and "SWARM-HOST-IPTABLES-NFT-KERNEL" in covered_by and ("linux" in platforms) and "SWARM-HOST-IPTABLES-NFT-KERNEL" not in pins
    :+requires: SWARM-HOST-IPTABLES-NFT-KERNEL

.. hostreq:: The mangle OUTPUT chain from iptables-nft
    :id: SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: NFT_CHAIN_ROUTE_IPV4
    :when: iptables-backend, iptables-nft, swarm
    :tags: encrypted

    *Facility:* The :ipt-chain:`OUTPUT` chain of the mangle table of :program:`iptables`
    when iptables-nft provides it

    *Needed when:* An expectation links it when a case of the expectation has an
    encrypted overlay network. Without the facility, the setup of a subnet of an
    encrypted overlay network on the node fails. A task or a container that has an
    endpoint on that network then does not start on the node.

    *Kernel options:* Before Linux 5.2, :kconfig:`NFT_CHAIN_ROUTE_IPV4`

.. hostreq:: The iptables bpf, policy, owner and mark extensions
    :id: SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: NETFILTER_XT_MATCH_BPF, NETFILTER_XT_MATCH_POLICY, NETFILTER_XT_MATCH_OWNER, NETFILTER_XT_MARK
    :when: iptables-backend, swarm
    :tags: encrypted

    *Facility:* The ``bpf``, ``policy``, ``owner`` and ``mark`` matches and the
    :ipt-target:`MARK` target of :program:`iptables`, and, on a node whose data-path
    address is an IPv6 address, of :program:`ip6tables`

    *Needed when:* An expectation links it when a case of the expectation has an
    encrypted overlay network. Without the facility, the setup of a subnet of an
    encrypted overlay network on the node fails. A task or a container that has an
    endpoint on that network then does not start on the node.

    *Kernel options:* :kconfig:`NETFILTER_XT_MATCH_BPF`,
    :kconfig:`NETFILTER_XT_MATCH_POLICY`, :kconfig:`NETFILTER_XT_MATCH_OWNER`,
    :kconfig:`NETFILTER_XT_MARK`

.. hostreq:: The filter and mangle tables of ip6tables from iptables-legacy
    :id: SWARM-HOST-IP6TABLES-LEGACY-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: IP6_NF_IPTABLES, IP6_NF_FILTER, IP6_NF_MANGLE, IP6_NF_IPTABLES_LEGACY
    :when: iptables-backend, iptables-legacy, swarm
    :tags: encrypted

    *Facility:* On a node whose data-path address is an IPv6 address, the filter and
    mangle tables of :program:`ip6tables` when iptables-legacy provides it

    *Needed when:* An expectation links it when a case of the expectation has an
    encrypted overlay network. Without the facility, the setup of a subnet of an
    encrypted overlay network on the node fails. A task or a container that has an
    endpoint on that network then does not start on the node.

    *Kernel options:* :kconfig:`IP6_NF_IPTABLES`, :kconfig:`IP6_NF_FILTER` and
    :kconfig:`IP6_NF_MANGLE`, and, from Linux 6.9, :kconfig:`IP6_NF_IPTABLES_LEGACY`.

.. needextend:: type == "expectation" and ("linux" in platforms) and "SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL" in requires and "SWARM-HOST-IP6TABLES-LEGACY-KERNEL" not in pins
    :+requires: SWARM-HOST-IP6TABLES-LEGACY-KERNEL

.. hostreq:: The filter table and mangle OUTPUT chain of ip6tables from iptables-nft
    :id: SWARM-HOST-IP6TABLES-NFT-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: NF_TABLES_IPV6, NFT_CHAIN_ROUTE_IPV6
    :when: iptables-backend, iptables-nft, swarm
    :tags: encrypted

    *Facility:* On a node whose data-path address is an IPv6 address, the filter table
    and the :ipt-chain:`OUTPUT` chain of the mangle table of :program:`ip6tables` when
    iptables-nft provides it

    *Needed when:* An expectation links it when a case of the expectation has an
    encrypted overlay network. Without the facility, the setup of a subnet of an
    encrypted overlay network on the node fails. A task or a container that has an
    endpoint on that network then does not start on the node.

    *Kernel options:* :kconfig:`NF_TABLES_IPV6`, and, before Linux 5.2,
    :kconfig:`NFT_CHAIN_ROUTE_IPV6`.

.. needextend:: type == "expectation" and ("linux" in platforms) and "SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL" in requires and "SWARM-HOST-IP6TABLES-NFT-KERNEL" not in pins
    :+requires: SWARM-HOST-IP6TABLES-NFT-KERNEL

.. _swarm-networking-windows-facilities:

Windows facilities
==================

.. hostreq:: Host Networking Service overlay networks with VSID policies
    :id: SWARM-HOST-HNS-OVERLAY
    :kind: os
    :platforms: windows
    :when: swarm

    *Needed when:*

.. needextend:: type == "expectation" and "SWARM-HOST-HNS-OVERLAY" in covered_by and ("windows" in platforms) and "SWARM-HOST-HNS-OVERLAY" not in pins
    :+requires: SWARM-HOST-HNS-OVERLAY

.. _swarm-networking-host-configuration:

Host configuration
==================

.. hostreq:: Firewalls pass the managers' ports
    :id: SWARM-HOST-FIREWALL-MANAGER-PORTS
    :kind: config
    :platforms: linux, windows
    :when: swarm
    :tags: swarm

    *Facility:* Each node's firewall and the physical network between nodes pass TCP
    from every node in the Swarm, workers included, and from each host from when it
    sends :api-op:`POST /swarm/join` to join the Swarm until that request responds, to
    the ports that each manager's :api-field:`ListenAddr` and :api-field:`AdvertiseAddr`
    name, and to port 2377 where the manager's :api-field:`ListenAddr` names no port.

    *Needed when:*

.. needextend:: type == "expectation" and "SWARM-HOST-FIREWALL-MANAGER-PORTS" in covered_by and ("linux" in platforms or "windows" in platforms) and "SWARM-HOST-FIREWALL-MANAGER-PORTS" not in pins
    :+requires: SWARM-HOST-FIREWALL-MANAGER-PORTS

.. hostreq:: Firewalls pass the gossip and data-path ports
    :id: SWARM-HOST-FIREWALL-CLUSTER-PORTS
    :kind: config
    :platforms: linux, windows
    :when: swarm
    :tags: swarm

    *Facility:* Each node's firewall and the physical network between nodes pass TCP and
    UDP on port 7946, and UDP on the data-path port, to and from every node in the
    Swarm, workers included. The data-path port is the port that
    :ref:`swarm-network-readme-terms-of-a-swarm` in :doc:`README` defines.

    *Needed when:*

.. needextend:: type == "expectation" and "SWARM-HOST-FIREWALL-CLUSTER-PORTS" in covered_by and ("linux" in platforms or "windows" in platforms) and "SWARM-HOST-FIREWALL-CLUSTER-PORTS" not in pins
    :+requires: SWARM-HOST-FIREWALL-CLUSTER-PORTS

.. hostreq:: Firewalls pass IP protocol 50 (ESP)
    :id: SWARM-HOST-FIREWALL-ESP
    :kind: config
    :platforms: linux
    :when: swarm
    :tags: encrypted

    *Facility:* Each node's firewall and the physical network between nodes pass IP
    protocol 50 (ESP) to and from every node in the Swarm

    *Needed when:* An expectation links it when a case of the expectation has an
    encrypted overlay network.

.. needextend:: type == "expectation" and ("linux" in platforms) and "SWARM-HOST-XFRM" in requires and vantage != ["node"] and "SWARM-HOST-FIREWALL-ESP" not in pins
    :+requires: SWARM-HOST-FIREWALL-ESP

.. _swarm-networking-cluster-node-configuration:

******************************
 Cluster & node configuration
******************************

This section covers the cluster settings of the Swarm networking specs
(:ref:`swarm-network-readme-settings` in :doc:`README`), the node addresses that
:api-op:`POST /swarm/init` and :api-op:`POST /swarm/join` give, and what a node reports
about them.

.. expectation:: A worker's GET /info does not include Swarm.Cluster
    :id: SWARM-CLUSTER-INFO-WORKER
    :observed_from: api:wkr
    :depends_on: none
    :platforms: linux, windows
    :within: SWARM-CEIL-REJOIN
    :rationale: RAT-SWARM-WORKER-HOLDS-WHAT-IT-USES

    On a worker, :api-op:`GET /info` reports no value for :api-field:`Swarm.Cluster`:
    the response's :api-field:`Swarm` object has no :api-field:`Cluster` key, or that
    key is ``null``.

.. _swarm-networking-network-lifecycle-api-surface:

*********************************
 Network lifecycle & API surface
*********************************

This section covers Swarm-scoped networks: the requests that create, inspect and list
them, and the attachment of containers and tasks to them. It also covers the options of
the overlay driver, overlay networks and the ingress network.

.. _swarm-networking-overlay-driver-options:

Overlay driver options
======================

.. _swarm-networking-swarm-scoped-networks:

Swarm-scoped networks
=====================

.. limit::

An expectation here about a network that is not Swarm-scoped and that has the name of a
Swarm-scoped network does not cover the Swarm's predefined networks.

.. _swarm-networking-create-inspect-and-list:

Create, inspect and list
------------------------

.. expectation:: A Swarm-scoped network reports its Driver within the allocation ceiling
    :id: SWARM-SCOPED-CREATE-ALLOCATED
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-NETWORK-SCOPE-VISIBLE
    :within: SWARM-CEIL-ALLOCATION

    *Applies to:* A Swarm-scoped network that a :api-op:`POST /networks/create` request
    created

    Within the :need:`[[title|lower]] ceiling ([[seconds]] s) <SWARM-CEIL-ALLOCATION>`
    of the network's allocation, :api-op:`GET /networks/{id}` on a manager reports the
    network's :api-field:`Driver`.

.. expectation:: An unallocatable network inspects with empty Driver, IPAM and Options
    :id: SWARM-SCALE-UNALLOCATABLE-INSPECT
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :within: SWARM-CEIL-ALLOCATION
    :narrows: SWARM-SCOPED-CREATE-ALLOCATED
    :violates: REQ-SWARM-NETWORK-SCOPE-VISIBLE, REQ-NET-INSPECT-CONFIGURATION

    *Applies to:* An overlay network that cannot be allocated

    On a manager, :api-op:`GET /networks/{id}` for that network responds 200 with an
    empty :api-field:`Driver`, :api-field:`IPAM`, :api-field:`Options` and
    :api-field:`Status`. The response is the same even when :api-op:`POST
    /networks/create` named a driver or a subnet. The response does not report the
    failure in any field.

.. expectation:: A create that asks for an unallocatable overlay responds 201
    :id: SWARM-SCOPED-CREATE-UNALLOCATABLE
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :concerns: SWARM-SCALE-UNALLOCATABLE-INSPECT
    :violates: REQ-SWARM-NETWORK-SCOPE-VISIBLE, PRIN-FAIL-FAST, PRIN-FAILS-CLOSED

    :api-op:`POST /networks/create` for a network of the :driver:`overlay` driver
    responds 201 when the request meets any of these conditions:

    - The network uses the default IPAM driver, and two subnets that the request gives
      in :api-field:`IPAM.Config` overlap.
    - The network uses the default IPAM driver, and the request gives, as the
      :api-field:`Gateway` of an IPv4 subnet whose prefix length is 30 or less, the
      first or the last address of that subnet.
    - The network's :drvopt:`com.docker.network.driver.overlay.vxlanid_list` has an
      entry that is not a string of one or more of the digits 0 to 9 with a value below
      4294967296, or gives a subnet of the network a VNI of 16777216 or more.

    The network that the request creates is never allocated: :api-op:`GET
    /networks/{id}` on a manager does not report its :api-field:`Driver`.

.. expectation:: Managers report an overlay network's Driver, Options and IPAM together
    :id: SWARM-SCOPED-INSPECT-FIELDS-TOGETHER
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :pins: SWARM-SCOPED-CREATE-ALLOCATED

    *Applies to:* An overlay network that :api-op:`POST /networks/create` created, and
    the managers without a local attachment to the network

    Each response of such a manager to :api-op:`GET /networks/{id}` for the network that
    has the status 200 reports :api-field:`Driver`, :api-field:`Options` and
    :api-field:`IPAM` all empty or all non-empty. Once a manager without a local
    attachment to the network has responded with the three fields non-empty, each
    :api-op:`GET /networks/{id}` for the network that is sent after that response to any
    manager without a local attachment to the network reports the three fields
    non-empty, while the leader of the Swarm does not change.

.. expectation:: GET /networks/{id} reports Scope swarm and the network's create fields
    :id: SWARM-SCOPED-INSPECT
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :refines: REQ-NET-INSPECT-CONFIGURATION, REQ-SWARM-NETWORK-SCOPE-VISIBLE

    *Applies to:* An allocated Swarm-scoped network

    :api-op:`GET /networks/{id}` for that network reports :api-field:`Scope` as
    ``swarm``. For a network that :api-op:`POST /networks/create` created, :api-op:`GET
    /networks/{id}` reports as :api-field:`Created` a time. That time is by the clock of
    the manager that was the leader when a manager handled the create request. By that
    clock, the time is not before the manager that handled the create request received
    the request. By that clock, the time is also not after the manager that handled the
    create request sent the response. :api-op:`GET /networks/{id}` reports
    :api-field:`Ingress` as true for a network created with :api-field:`Ingress` set,
    and for a network named :network:`ingress` created with the label
    ``com.docker.swarm.internal``. :api-op:`GET /networks/{id}` reports
    :api-field:`Ingress` as false for any other network. For each of
    :api-field:`Driver`, :api-field:`Attachable`, :api-field:`Internal`,
    :api-field:`EnableIPv6`, :api-field:`ConfigFrom` and :api-field:`Labels` that the
    create request gave, :api-op:`GET /networks/{id}` reports the value that the create
    request gave.

    For a network of the :driver:`overlay` driver, all of these hold:

    - :api-field:`IPAM.Config` holds each subnet that the allocation gives the network,
      with a gateway in that subnet.
    - For each subnet that the create request gave, the allocation gives the network a
      subnet that is the same prefix as that subnet.
    - On a manager without a local attachment to the network, :api-field:`IPAM.Config`
      holds no subnet that is not the same prefix as a subnet that the allocation gives
      the network.
    - Where the create request gave a gateway for a subnet, :api-field:`IPAM.Config`
      holds that gateway address for the subnet that is the same prefix as that subnet.

    :need:`NET-API-INSPECT-CONFIGURATION` says when two prefixes are the same.

.. expectation:: Inspect of an ingress network created with Ingress set reports no Labels
    :id: SWARM-INGRESS-INSPECT-NO-LABELS
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux, windows
    :narrows: SWARM-SCOPED-INSPECT
    :violates: REQ-NET-INSPECT-CONFIGURATION

    *Applies to:* A node with a local attachment to an ingress network that was created
    with :api-field:`Ingress` set and with :api-field:`Labels`

    :api-op:`GET /networks/{id}` for that network on that node reports no
    :api-field:`Labels` for the network.

.. expectation:: A manager with a local attachment reports when it set up the network as Created
    :id: SWARM-SCOPED-INSPECT-CREATED-LOCAL
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :violates: REQ-NET-INSPECT-CONFIGURATION
    :narrows: SWARM-SCOPED-INSPECT

    *Applies to:* A Swarm-scoped network that :api-op:`POST /networks/create` created,
    and a manager with a local attachment to the network, where that local attachment
    started after a moment M, where M is the latest of these moments that comes before
    the local attachment started:

    - the moment at which a request was sent to the manager's daemon that started a
      standalone container on the network, or that connected one to it, after the create
      request responded, and the manager had no local attachment to the network when the
      request was sent
    - the moment at which the manager's daemon was last stopped or killed, where that
      was after the create request responded

    While that local attachment lasts, on that manager, :api-op:`GET /networks/{id}` for
    the network, with the network's full ID, its name or a prefix of its ID as ``{id}``,
    reports a :api-field:`Created` that, by the manager's clock, is not before M.

.. expectation:: A worker lists a Swarm-scoped network while it has an attachment
    :id: SWARM-SCOPED-LIST-WORKER
    :observed_from: api:wkr
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-SWARM-NETWORK-WORKER-ON-DEMAND

    *Applies to:* A worker with a local attachment to a Swarm-scoped network

    On that worker, :api-op:`GET /networks` lists the network.

.. expectation:: A worker creates a ConfigFrom network with its config-only network's configuration
    :id: SWARM-SCOPED-CONFIG-FROM-WORKER
    :observed_from: api:wkr
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-NETWORK-CONFIG-FROM

    *Applies to:* A Swarm-scoped network of a node-local driver created with
    :api-field:`ConfigFrom`, and a worker that has a local attachment to that network
    and that has the config-only network that :api-field:`ConfigFrom` names, where the
    create request of that config-only network gave an option and, for each IP version
    that the config-only network enables, a subnet in :api-field:`IPAM.Config`

    On that worker, :api-op:`GET /networks/{id}` for the Swarm-scoped network reports
    the :api-field:`Options`, :api-field:`EnableIPv4` and :api-field:`EnableIPv6` that
    :api-op:`GET /networks/{id}` on that worker reports for the config-only network. In
    the response for the Swarm-scoped network, :api-field:`IPAM.Config` holds a subnet
    that is the same prefix as each subnet that the create request of the config-only
    network gave in :api-field:`IPAM.Config`, and no other subnet.
    :need:`NET-API-INSPECT-CONFIGURATION` says when two prefixes are the same.

.. _swarm-networking-names-shared-with-other-networks:

Names shared with other networks
--------------------------------

.. expectation:: Creating a network with a Swarm-scoped network's name responds 409
    :id: SWARM-SCOPED-NAME-CONFLICT
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-NET-NAME-UNIQUE, REQ-API-ERROR-STATUS

    *Applies to:* A Swarm with a Swarm-scoped network other than the Swarm's predefined
    networks

    From when :api-op:`GET /networks` on a manager first lists that network,
    :api-op:`POST /networks/create` on a manager with the name of that network responds
    409, whatever :api-field:`Driver` the request gives, :driver:`host` and a driver
    that the node does not have included, and whether or not the request sets
    :api-field:`ConfigOnly`. On a worker with a local attachment to that network,
    :api-op:`POST /networks/create` responds 409 for a network that is not Swarm-scoped
    and that has the name of that network, whatever its :api-field:`Driver`,
    :driver:`host` and a driver that the node does not have included, and whether or not
    the request sets :api-field:`ConfigOnly`. The 409 response adds no network:
    :api-op:`GET /networks` on the node that responded lists the same networks with that
    name as before the request.

.. expectation:: A worker creates a local network with a Swarm-scoped network's name
    :id: SWARM-SCOPED-NAME-COLLISION-LOCAL
    :observed_from: api:wkr
    :depends_on: none
    :platforms: linux, windows
    :concerns: SWARM-SCOPED-NAME-CONFLICT
    :violates: REQ-NET-NAME-UNIQUE

    *Applies to:* A Swarm with a Swarm-scoped network other than one of the Swarm's
    predefined networks, and a worker on which :api-op:`GET /networks` does not list
    that network

    :api-op:`POST /networks/create` on that worker, for a network that is not
    Swarm-scoped and that has the name of that Swarm-scoped network, responds 201.
    :api-op:`GET /networks` on the worker then lists the new network.

.. expectation:: A container naming the shared name starts on the local network
    :id: SWARM-SCOPED-NAME-COLLISION-START-BY-NAME
    :observed_from: api:active
    :depends_on: none
    :platforms: linux, windows
    :pins: SWARM-SCOPED-NAME-COLLISION-LOCAL

    *Applies to:* A node with a network that is not Swarm-scoped, that was not created
    with :api-field:`ConfigOnly` set and that has the name of a Swarm-scoped network,
    with a created standalone container that names a network by the name that the two
    networks share (:ref:`swarm-network-readme-attachments` in :doc:`README`)

    On that node, :api-op:`POST /containers/{id}/start` for the container responds 204.
    :api-op:`GET /containers/{id}/json` then reports the ID of the network that is not
    Swarm-scoped as a :api-field:`NetworkID`.

.. _swarm-networking-services-on-the-host-network:

Services on the host network
----------------------------

.. expectation:: A task of a service on host is on the node's own host network
    :id: SWARM-SCOPED-PREDEFINED-HOST-TASK
    :observed_from: api:mgr, api:wkr (on the task's node)
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-SERVICE-HOST-NETWORK

    *Applies to:* A node that runs a task whose :api-field:`Spec` names the
    :network:`host` network and no other network, of a service that had no port in
    ingress mode at any moment since the task was created

    On that node, :api-op:`GET /containers/{id}/json` for the task's container reports
    the node's own :network:`host` network, and no other network, in
    :api-field:`NetworkSettings.Networks`. The :api-field:`NetworkID` that it reports
    there is the ID of the network named :network:`host` that :api-op:`GET /networks` on
    that node lists with :api-field:`Scope` ``local``.

.. expectation:: A service on host with an overlay or ingress port is created with failing tasks
    :id: SWARM-SCOPED-HOST-NETWORK-COMBINED-ACCEPTED
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :concerns: SWARM-SCOPED-PREDEFINED-HOST-TASK
    :violates: PRIN-FAIL-FAST

    *Applies to:* A Swarm with an overlay network

    :api-op:`POST /services/create` for a service attached to the :network:`host`
    network and to an overlay network responds 201. :api-op:`POST /services/create` for
    a service on :network:`host` that publishes a port in ingress mode also responds
    201. Every task that is created while its service is attached to the :network:`host`
    network and to an overlay network fails at start. Every task that is created while
    its service is on :network:`host` and publishes a port in ingress mode also fails at
    start.

.. _swarm-networking-standalone-containers:

Standalone containers
---------------------

The driver on a node :dfn:`can create the network with its configuration` on the node at
a moment when, in the state of the node at that moment without the Swarm-scoped network,
:api-op:`POST /networks/create` on that node would succeed for a request that gives only
these: a name that no network of the node has, the driver of the Swarm-scoped network,
:api-field:`Scope` as ``local``, and the options, :api-field:`EnableIPv4`,
:api-field:`EnableIPv6` and IPAM configuration of the configuration of the Swarm-scoped
network on that node (:ref:`swarm-network-readme-networks-of-node-local-drivers` in
:doc:`README`).

.. expectation:: A standalone container attaches to an attachable network on any active node
    :id: SWARM-SCOPED-ATTACHABLE-STANDALONE
    :observed_from: api:active
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-SWARM-NETWORK-ATTACHABLE
    :requires: SWARM-HOST-XFRM, SWARM-HOST-IPTABLES-COMMAND, SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL, SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL, SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL, NET-HOST-MACVLAN, IPVL-HOST-IPVLAN

    *Applies to:* A Swarm with all of these:

    - a node whose availability is ``active``
    - an attachable Swarm-scoped network that was not created with
      :api-field:`ConfigFrom` and whose driver is not a managed plugin, where, for a
      network of a node-local driver, the driver on the node can create the network with
      its configuration on the node
    - for the start, a created or stopped container on that node and on the network,
      whose static addresses on the network, if it has any, are available on the network
      from when the start is sent until it responds
    - for the connect, a running standalone container on that node that is not attached
      to the network

    On that node, :api-op:`POST /containers/{id}/start` for the created or stopped
    container responds 204. That container is then running and has an address on the
    network. On that node, :api-op:`POST /networks/{id}/connect` to the network for the
    running standalone container that is not attached to the network responds 200. That
    holds for a request in which each address that the connect requests, if it requests
    any, is available on the network from when the request is sent until it responds.
    That running container then has an address on the network.

.. expectation:: docker run and docker network connect attach to an attachable network on active nodes
    :id: SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI
    :observed_from: api:active
    :depends_on: cli
    :platforms: linux, windows
    :refines: REQ-SWARM-NETWORK-ATTACHABLE
    :requires: SWARM-HOST-XFRM, SWARM-HOST-IPTABLES-COMMAND, SWARM-HOST-IPTABLES-ENCRYPTION-KERNEL, SWARM-HOST-IPTABLES-LEGACY-MANGLE-KERNEL, SWARM-HOST-IPTABLES-NFT-ROUTE-KERNEL, NET-HOST-MACVLAN, IPVL-HOST-IPVLAN
    :cli_for: SWARM-SCOPED-ATTACHABLE-STANDALONE

    *Applies to:* A Swarm with all of these:

    - a node whose availability is ``active``
    - an attachable Swarm-scoped network that was not created with
      :api-field:`ConfigFrom` and whose driver is not a managed plugin, where, for a
      network of a node-local driver, the driver on the node can create the network with
      its configuration on the node
    - for the connect, a running standalone container on that node that is not attached
      to the network

    On that node, :cli:`docker run -d --network` naming the network exits zero. That
    holds for a command in which each of :cli-flag:`--ip` and :cli-flag:`--ip6` that the
    command gives, if it gives either, has an address that is available on the network
    from when the command runs until it exits. The container that the command creates
    then runs and is attached to the network. On that node, :cli:`docker network
    connect` naming the network and the running standalone container exits zero. That
    holds for a command in which each of :cli-flag:`--ip` and :cli-flag:`--ip6` that the
    command gives, if it gives either, has an address that is available on the network
    from when the command runs until it exits. That running container then has an
    address on the network.

.. expectation:: A connect by the Swarm network's ID is refused beside a same-named local network
    :id: SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID
    :observed_from: api:active
    :depends_on: none
    :platforms: linux, windows
    :pins: SWARM-SCOPED-NAME-COLLISION-LOCAL
    :narrows: SWARM-SCOPED-ATTACHABLE-STANDALONE, SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG, SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI, SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI
    :violates: REQ-SWARM-NETWORK-ATTACHABLE

    *Applies to:* A node with a network that is not Swarm-scoped and that has the name
    of an attachable Swarm-scoped network, and a running standalone container on that
    node that is not attached to either network

    On that node, :api-op:`POST /networks/{id}/connect` for the container, with the ID
    of the Swarm-scoped network as ``{id}``, responds with a 4xx or 5xx status.

.. expectation:: A connect by the Swarm network's full ID beside a same-named local network responds 500
    :id: SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500
    :observed_from: api:active
    :depends_on: none
    :platforms: linux, windows
    :exact_form_of: SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID
    :narrows: SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500, SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT, SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT, SWARM-OVL-ATTACH-FAILURE-TIMEOUT, SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT
    :concerns: SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID
    :violates: PRIN-ERRORS-ACTIONABLE

    *Applies to:* A node whose availability is ``active``, with a network that is not
    Swarm-scoped and that has the name of an attachable Swarm-scoped network, and a
    running standalone container on that node that is not attached to either network,
    where all of these hold:

    - The Swarm-scoped network can be allocated from when the connect is sent until it
      responds.
    - Where the Swarm-scoped network's driver is a managed plugin, the node has that
      plugin enabled.

    On that node, :api-op:`POST /networks/{id}/connect` for the container, with the full
    ID of the Swarm-scoped network as ``{id}``, responds 500, with a message that
    contains :api-error:`could not find network <id> after successful attachment`.
    ``<id>`` is the ``{id}`` of the request. Where the Swarm-scoped network's driver is
    a multi-host driver, that holds for a request in which each address that the connect
    requests, if it requests any, is available on that network from when the request is
    sent until it responds.

.. expectation:: A start of a container naming the Swarm network by ID responds 500
    :id: SWARM-SCOPED-NAME-COLLISION-START-BY-ID
    :observed_from: api:active
    :depends_on: none
    :platforms: linux, windows
    :pins: SWARM-SCOPED-NAME-COLLISION-LOCAL
    :narrows: SWARM-SCOPED-ATTACHABLE-STANDALONE, SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG, SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI, SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI, SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500, SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT, SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT, SWARM-OVL-ATTACH-FAILURE-TIMEOUT, SWARM-ENC-NO-XFRM-CTR-START-HTTP500, SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT
    :concerns: SWARM-SCOPED-NAME-COLLISION-START-BY-NAME
    :violates: PRIN-ERRORS-ACTIONABLE, REQ-SWARM-NETWORK-ATTACHABLE

    *Applies to:* A node whose availability is ``active``, with a network that is not
    Swarm-scoped and that has the name of an attachable Swarm-scoped network, and with a
    created or stopped standalone container that names the Swarm-scoped network by its
    full ID (:ref:`swarm-network-readme-attachments` in :doc:`README`), where all of
    these hold:

    - The Swarm-scoped network can be allocated from when the start is sent until it
      responds.
    - Where the Swarm-scoped network's driver is a multi-host driver, the container's
      static addresses on that network, if it has any, are available on that network
      from when the start is sent until it responds.
    - Where the Swarm-scoped network's driver is a managed plugin, the node has that
      plugin enabled.

    On that node, :api-op:`POST /containers/{id}/start` for the container responds 500,
    with a message that contains :api-error:`could not find network <ref> after
    successful attachment`. ``<ref>`` is the key of the container's endpoint settings
    for the Swarm-scoped network, in the :api-field:`NetworkSettings.Networks` that
    :api-op:`GET /containers/{id}/json` reports for the container just before the start
    is sent. The message does not contain the ID of the network that is not Swarm-scoped
    and that has the name of the Swarm-scoped network.

.. expectation:: Attachment to a Swarm-scoped host network times out
    :id: SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT
    :observed_from: api:mgr, api:wkr, log
    :depends_on: none
    :platforms: linux
    :narrows: SWARM-SCOPED-ATTACHABLE-STANDALONE, SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI
    :violates: REQ-API-ERROR-STATUS, PRIN-ERRORS-ACTIONABLE

    *Applies to:* A Linux node whose availability is ``active``, an attachable
    Swarm-scoped network of the :driver:`host` driver that was created without
    :api-field:`ConfigFrom`, for the start, a created or stopped standalone container on
    that node and on the network, and, for the connect, a running container on that node
    that is not attached to the network

    On that node, each of these requests responds 500 after 20 seconds with
    :api-error:`attaching to network failed, make sure your network options are correct
    and check manager logs: context deadline exceeded`:

    - :api-op:`POST /containers/{id}/start` for the created or stopped container
    - :api-op:`POST /networks/{id}/connect` to the network for the running container

    For each of the two requests, all of these hold:

    - From when the node rejects the request's attachment task until the task is
      deleted, :api-op:`GET /tasks` with the :api-query:`runtime=attachment` filter
      lists the task as rejected, with a :api-field:`Status.Err` that contains
      :api-error:`only one instance of "host" network is allowed`.
    - The attachment task is deleted before the request responds.
    - After the request is sent, the node's daemon log has an entry at the error level
      that contains :api-error:`only one instance of "host" network is allowed`.

.. expectation:: A standalone container attaches where the node has the config-only network or plugin
    :id: SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-NETWORK-ATTACHABLE
    :requires: NET-HOST-MACVLAN, IPVL-HOST-IPVLAN

    *Applies to:* A Swarm with all of these:

    - a node whose availability is ``active``
    - an attachable Swarm-scoped network that was created with :api-field:`ConfigFrom`,
      or whose driver is a managed plugin, or both, where, for a network created with
      :api-field:`ConfigFrom`, the driver is node-local and the node has the config-only
      network that :api-field:`ConfigFrom` names, and where, for a network whose driver
      is a managed plugin, the node has that plugin enabled, and where, for a network of
      a node-local driver, the driver on the node can create the network with its
      configuration on the node
    - for the start, a created or stopped container on that node and on the network,
      whose static addresses on the network, if it has any, are available on the network
      from when the start is sent until it responds
    - for the connect, a running standalone container on that node that is not attached
      to the network

    On that node, :api-op:`POST /containers/{id}/start` for the created or stopped
    container responds 204. That container is then running and has an address on the
    network. On that node, :api-op:`POST /networks/{id}/connect` to the network for the
    running standalone container that is not attached to the network responds 200. That
    holds for a request in which each address that the connect requests, if it requests
    any, is available on the network from when the request is sent until it responds.
    That running container then has an address on the network.

.. expectation:: docker run and docker network connect attach where the node has the config-only network or plugin
    :id: SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG-CLI
    :observed_from: api:active
    :depends_on: cli
    :platforms: linux
    :refines: REQ-SWARM-NETWORK-ATTACHABLE
    :requires: NET-HOST-MACVLAN, IPVL-HOST-IPVLAN
    :cli_for: SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG

    *Applies to:* A Swarm with all of these:

    - a node whose availability is ``active``
    - an attachable Swarm-scoped network that was created with :api-field:`ConfigFrom`,
      or whose driver is a managed plugin, or both, where, for a network created with
      :api-field:`ConfigFrom`, the driver is node-local and the node has the config-only
      network that :api-field:`ConfigFrom` names, and where, for a network whose driver
      is a managed plugin, the node has that plugin enabled, and where, for a network of
      a node-local driver, the driver on the node can create the network with its
      configuration on the node
    - for the connect, a running standalone container on that node that is not attached
      to the network

    On that node, :cli:`docker run -d --network` naming the network exits zero. That
    holds for a command in which each of :cli-flag:`--ip` and :cli-flag:`--ip6` that the
    command gives, if it gives either, has an address that is available on the network
    from when the command runs until it exits. The container that the command creates
    then runs and is attached to the network. On that node, :cli:`docker network
    connect` naming the network and the running standalone container exits zero. That
    holds for a command in which each of :cli-flag:`--ip` and :cli-flag:`--ip6` that the
    command gives, if it gives either, has an address that is available on the network
    from when the command runs until it exits. That running container then has an
    address on the network.

.. expectation:: Attaching to an attachable network is refused on a drained or paused node
    :id: SWARM-SCOPED-ATTACH-DRAINED
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux, windows
    :concerns: SWARM-SCOPED-ATTACHABLE-STANDALONE, SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG
    :violates: REQ-SWARM-NETWORK-ATTACHABLE

    *Applies to:* A node whose availability is ``drain`` or ``pause``, an attachable
    Swarm-scoped network, for the start, a created or stopped container on that node and
    on the network, and, for the connect, a running standalone container on that node
    that is not attached to the network

    On that node, :api-op:`POST /containers/{id}/start` for the created or stopped
    container responds with a 4xx or 5xx status. On that node, :api-op:`POST
    /networks/{id}/connect` to the network, for the running container, responds with a
    4xx or 5xx status. After that connect, :api-op:`GET /containers/{id}/json` for the
    running container does not list the network in
    :api-field:`NetworkSettings.Networks`.

.. expectation:: Attaching on a drained or paused node responds 500 after 20 seconds
    :id: SWARM-SCOPED-ATTACH-DRAINED-HTTP500
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux, windows
    :exact_form_of: SWARM-SCOPED-ATTACH-DRAINED
    :concerns: SWARM-SCOPED-ATTACH-DRAINED
    :violates: PRIN-ERRORS-ACTIONABLE

    *Applies to:* A node whose availability is ``drain`` or ``pause``, an attachable
    Swarm-scoped network, for the start, a created or stopped container on that node and
    on the network, and, for the connect, a running standalone container on that node
    that is not attached to the network

    On that node, :api-op:`POST /containers/{id}/start` for the created or stopped
    container responds 500 after 20 seconds, with a message that contains
    :api-error:`attaching to network failed, make sure your network options are correct
    and check manager logs: context deadline exceeded`. On that node, :api-op:`POST
    /networks/{id}/connect` to the network, for the running container, responds 500
    after 20 seconds, with a message that contains the same text.

.. expectation:: Attachment on a drained or paused node times out
    :id: SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux, windows
    :pins: SWARM-SCOPED-ATTACH-DRAINED-HTTP500

    *Applies to:* A node whose availability is ``drain`` or ``pause``, an attachable
    Swarm-scoped network, for the start, a created or stopped standalone container on
    that node and on the network, and, for the connect, a running standalone container
    on that node that is not attached to the network

    The requests of this expectation are these requests on that node:

    - :api-op:`POST /containers/{id}/start` for the created or stopped container
    - :api-op:`POST /networks/{id}/connect` to the network for the running container

    Where the network is allocated, the start's container has no static address on the
    network and the connect requests no address, the attachment task of each of the two
    requests is in the ``pending`` state until the task is deleted. Where the network is
    an overlay network and the node has no local attachment to it, the attachment task
    of each of the two requests is in the ``new`` state, with an empty
    :api-field:`Status.Err`, until the task is deleted, when any of these holds from
    when the request is sent until it responds:

    - The network cannot be allocated.
    - An IPv4 address that the start requests on the network, or that the connect
      requests, is not available on the network.
    - An IPv6 address that the start requests on the network, or that the connect
      requests, is not available on the network, and the request requests no IPv4
      address on the network.

    :api-op:`GET /tasks` with the :api-query:`runtime=attachment` filter reports the
    state and the :api-field:`Status.Err` of the attachment task. The attachment task is
    deleted before the request responds.

.. expectation:: A node without the config-only network refuses a container start
    :id: SWARM-SCOPED-CONFIG-FROM-MISSING-START
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-NETWORK-CONFIG-FROM, REQ-SWARM-ATTACH-FAILURE-START

    *Applies to:* A Swarm-scoped network of a node-local driver, created with
    :api-field:`ConfigFrom` naming a config-only network, and a node whose availability
    is ``active`` that has no config-only network with the name that
    :api-field:`ConfigFrom` gives, with a created or stopped container on the network

    On that node, :api-op:`POST /containers/{id}/start` for the container responds with
    a 4xx or 5xx status.

.. expectation:: Without the config-only network, start responds 500 after 20 seconds
    :id: SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :exact_form_of: SWARM-SCOPED-CONFIG-FROM-MISSING-START
    :concerns: SWARM-SCOPED-CONFIG-FROM-MISSING-START
    :violates: PRIN-ERRORS-ACTIONABLE

    *Applies to:* An attachable Swarm-scoped network of a node-local driver, created
    with :api-field:`ConfigFrom` naming a config-only network, and a node whose
    availability is ``active`` that has no config-only network with the name that
    :api-field:`ConfigFrom` gives, with a created or stopped container on the network

    On that node, :api-op:`POST /containers/{id}/start` for the container responds 500
    after 20 seconds, with a message that contains :api-error:`attaching to network
    failed, make sure your network options are correct and check manager logs: context
    deadline exceeded`.

.. expectation:: A node without the config-only network refuses a connect
    :id: SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-NETWORK-CONFIG-FROM, PRIN-FAILS-CLOSED

    *Applies to:* A Swarm-scoped network of a node-local driver, created with
    :api-field:`ConfigFrom` naming a config-only network, and a node whose availability
    is ``active`` that has no config-only network with the name that
    :api-field:`ConfigFrom` gives, with a running standalone container that is not on
    the network

    On that node, :api-op:`POST /networks/{id}/connect` to the network, for the
    container, responds with a 4xx or 5xx status. :api-op:`GET /containers/{id}/json`
    then does not list the network in :api-field:`NetworkSettings.Networks`.

.. expectation:: Without the config-only network, connect responds 500 after 20 seconds
    :id: SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :exact_form_of: SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT
    :concerns: SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT
    :violates: PRIN-ERRORS-ACTIONABLE

    *Applies to:* An attachable Swarm-scoped network of a node-local driver, created
    with :api-field:`ConfigFrom` naming a config-only network, and a node whose
    availability is ``active`` that has no config-only network with the name that
    :api-field:`ConfigFrom` gives, with a running standalone container that is not on
    the network

    On that node, :api-op:`POST /networks/{id}/connect` to the network, for the
    container, responds 500 after 20 seconds, with a message that contains
    :api-error:`attaching to network failed, make sure your network options are correct
    and check manager logs: context deadline exceeded`.

.. expectation:: Attachment failures that a Linux node's own setup decides time out
    :id: SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT
    :observed_from: api:mgr, api:wkr, log
    :depends_on: none
    :platforms: linux
    :concerns: SWARM-SCOPED-CONFIG-FROM-MISSING-START, SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT
    :violates: PRIN-ERRORS-ACTIONABLE

    *Applies to:* A node whose availability is ``active``, an attachable Swarm-scoped
    network, for the start, a created or stopped standalone container on that node and
    on the network, and, for the connect, a running standalone container on that node
    that is not attached to the network

    The requests of this expectation are these requests on that node:

    - :api-op:`POST /containers/{id}/start` for the created or stopped container
    - :api-op:`POST /networks/{id}/connect` to the network for the running container

    In cases 2 and 3 of the table of this expectation, each of the two requests responds
    500 after 20 seconds with :api-error:`attaching to network failed, make sure your
    network options are correct and check manager logs: context deadline exceeded`. For
    each case, the table states what happens to the attachment task, the
    :api-field:`Status.Err` of the attachment task, and where the failure is reported.
    An empty cell states nothing about its case.

    .. list-table::
        :header-rows: 1

        - - Case
          - The attachment fails when
          - The attachment task
          - :api-field:`Status.Err` of the attachment task
          - Where the failure is reported
        - - 1
          - The network is a Swarm-scoped network of a node-local driver created with
            :api-field:`ConfigFrom`. The container's node has no config-only network
            with the name that :api-field:`ConfigFrom` gives. The network's driver is
            built in, or is a managed plugin that the container's node has enabled.
          - After the container's node rejects the attachment task and until the task is
            deleted, :api-op:`GET /tasks` with the :api-query:`runtime=attachment`
            filter lists the attachment task as rejected. The attachment task is deleted
            before the request responds.
          - After the container's node rejects the attachment task and until the task is
            deleted, the :api-field:`Status.Err` of the attachment task contains
            :api-error:`configuration network "<name>" does not exist`, where ``<name>``
            is the name that the network's :api-field:`ConfigFrom` gives.
          - After each of the two requests is sent, the node's daemon log has an entry
            at the error level that contains :api-error:`configuration network "<name>"
            does not exist`.
        - - 2
          - The network's driver is a managed plugin that the container's node does not
            have enabled, whatever options, :api-field:`IPAM.Options` and
            :api-field:`IPAM.Config` the network's create request gave.
          - The attachment task stays in the ``pending`` state until it is deleted. The
            attachment task is deleted before the request responds. :api-op:`GET /tasks`
            with the :api-query:`runtime=attachment` filter reports that state.
          -
          -
        - - 3
          - The network is a Swarm-scoped network of a node-local driver other than
            :driver:`host` (:need:`SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT`). The
            network's driver is built in, or is a managed plugin that the container's
            node has enabled. The driver on the container's node cannot create the
            network with its configuration on the node. The case of the network is not
            case 1. Examples are a parent interface that the node does not have, and a
            subnet that overlaps a subnet of another network of the node.
          -
          -
          - After each of the two requests is sent, the node's daemon log has an entry
            at the error level whose message is :log:`fatal task error`.

.. expectation:: After an attachment times out, the next start or connect responds 404 at once
    :id: SWARM-SCOPED-ATTACH-RETRY-SKIPS-ATTACHMENT
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux, windows
    :narrows: SWARM-SCOPED-ATTACHABLE-STANDALONE, SWARM-SCOPED-ATTACHABLE-STANDALONE-PLUGIN-OR-CONFIG, SWARM-OVL-ATTACH-FAILURE-TIMEOUT, SWARM-SCOPED-ATTACH-FAILURE-TIMEOUT-NODE, SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT, SWARM-ENC-NO-XFRM-ATTACH-TIMEOUT, SWARM-SCOPED-ATTACH-MISSING-ON-NODE-TIMEOUT, SWARM-SCOPED-ATTACH-DRAINED-HTTP500, SWARM-SCOPED-CONFIG-FROM-MISSING-START-HTTP500, SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500, SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED, SWARM-ENC-NO-XFRM-CTR-START-HTTP500, SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500, SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500, SWARM-SCOPED-NAME-COLLISION-START-BY-ID, SWARM-SCOPED-CONFIG-FROM-MISSING-CONNECT-HTTP500, SWARM-SCOPED-NAME-COLLISION-CONNECT-BY-ID-HTTP500, SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED
    :concerns: SWARM-OVL-STATIC-ADDRESS-IN-USE, SWARM-SCOPED-ATTACH-DRAINED, SWARM-NETGW-NO-BR-NETFILTER-START
    :violates: REQ-SWARM-NETWORK-ATTACHABLE, PRIN-REPEATABLE

    *Applies to:* A node without a local attachment to an attachable Swarm-scoped
    network N, a standalone container C on that node, and a request R of one of these
    kinds, where R responded 500 after 20 seconds with :api-error:`attaching to network
    failed, make sure your network options are correct and check manager logs: context
    deadline exceeded`, and where the node's daemon has not restarted since R:

    - the last :api-op:`POST /containers/{id}/start` for C on the node, where C is
      created or stopped and N is its only network
    - a :api-op:`POST /networks/{id}/connect` to N for C on the node, where C is running
      and is not on N, and where no later connect for C on the node has the same
      ``{id}`` as R

    For a start R, the next :api-op:`POST /containers/{id}/start` for C on the node
    responds 404 at once. For a connect R, the next :api-op:`POST
    /networks/{id}/connect` for C on the node with the same ``{id}`` as R responds 404
    at once. The message of that 404 contains :api-error:`network <ref> not found`. For
    a start, ``<ref>`` is the string by which C names N
    (:ref:`swarm-network-readme-attachments` in :doc:`README`). For a connect, ``<ref>``
    is the ``{id}`` of R. The next request for C on the node after that 404, of the same
    kind as R and, for a connect, with the same ``{id}`` as R, does not respond 404 at
    once. A connect for C on the node whose ``{id}`` names N and is not the ``{id}`` of
    R does not respond 404 at once, where no earlier connect for C on the node with that
    ``{id}`` responded 500 after 20 seconds.

.. _swarm-networking-overlay-networks:

Overlay networks
================

This subsection holds the expectations about overlay networks: their VNIs, MTUs,
addresses, VIPs and peers.

.. limit::

In this subsection, the network of an expectation that names none is an overlay network.

.. expectation:: A container does not start with a static address that stays in use
    :id: SWARM-OVL-STATIC-ADDRESS-IN-USE
    :observed_from: api:active
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-SWARM-NETWORK-STATIC-ADDRESS, REQ-SWARM-ATTACH-FAILURE-START

    *Applies to:* A created or stopped container with a static IPv4 address on an
    attachable overlay, where that address is in use on the overlay from when the start
    is sent until it responds

    :api-op:`POST /containers/{id}/start` responds with a 4xx or 5xx status.

.. expectation:: A static address in use responds 500 after 20 seconds
    :id: SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500
    :observed_from: api:active
    :depends_on: none
    :platforms: linux, windows
    :exact_form_of: SWARM-OVL-STATIC-ADDRESS-IN-USE
    :concerns: SWARM-OVL-STATIC-ADDRESS-IN-USE
    :violates: PRIN-ERRORS-ACTIONABLE, REQ-API-ERROR-STATUS

    *Applies to:* A created or stopped container with a static IPv4 address on an
    attachable overlay, where that address is in use on the overlay from when the start
    is sent until it responds

    :api-op:`POST /containers/{id}/start` responds 500 after 20 seconds. The response's
    message contains :api-error:`attaching to network failed, make sure your network
    options are correct and check manager logs: context deadline exceeded`.

.. expectation:: Attachment failures that the network decides time out
    :id: SWARM-OVL-ATTACH-FAILURE-TIMEOUT
    :observed_from: api:mgr, api:wkr, log
    :depends_on: none
    :platforms: linux, windows
    :narrows: SWARM-SCOPED-ATTACHABLE-STANDALONE, SWARM-SCOPED-ATTACHABLE-STANDALONE-CLI, SWARM-DRVPROP-OVERLAY-ENDPOINT-MAC
    :concerns: SWARM-OVL-STATIC-ADDRESS-IN-USE, SWARM-SCALE-UNALLOCATABLE-CTR-START, SWARM-OVL-STATIC-ADDRESS-OUTSIDE
    :violates: REQ-API-ERROR-STATUS, PRIN-ERRORS-ACTIONABLE

    *Applies to:* A node whose availability is ``active``, an attachable overlay
    network, for the start, a created or stopped standalone container on that node and
    on the network, and, for the connect, a running standalone container on that node
    that is not attached to the network

    In each case that the table of this expectation lists, each of these requests on
    that node waits 20 seconds:

    - :api-op:`POST /containers/{id}/start` for the created or stopped container
    - :api-op:`POST /networks/{id}/connect` to the network for the running container

    Each of the two requests then responds 500 with :api-error:`attaching to network
    failed, make sure your network options are correct and check manager logs: context
    deadline exceeded`. The 20-second wait and the 500 response do not apply to these
    requests, whose responses other items state:

    - the start in case 2 for a static IPv4 address in use
      (:need:`SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500`)
    - the start in case 2 for a static IPv4 address outside the network's subnets, on a
      node without a local attachment to the network
      (:need:`SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED`)
    - the start in case 3 (:need:`SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500`)

    For each case, the table also states what happens to the attachment task, the
    :api-field:`Status.Err` of the attachment task, and where the failure is reported.
    An empty cell states nothing about its case. The request, or the state of the
    network that it names, decides each of these cases.

    .. list-table::
        :header-rows: 1

        - - Case
          - The attachment fails when
          - The attachment task
          - :api-field:`Status.Err` of the attachment task
          - Where the failure is reported
        - - 1
          - The network is an overlay network created with :api-field:`ConfigFrom`, and
            neither case 2 nor case 3 holds.
          - After the container's node rejects the attachment task and until the task is
            deleted, :api-op:`GET /tasks` with the :api-query:`runtime=attachment`
            filter lists the attachment task as rejected. The attachment task is deleted
            before the request responds.
          - After the container's node rejects the attachment task and until the task is
            deleted, the :api-field:`Status.Err` of the attachment task contains the
            error that a service's task gets for the same cause. That error is
            :api-error:`user-specified configurations are not supported if the network
            depends on a configuration network`.
          - After the attachment task is deleted, no response of the Engine API reports
            the error that the task's :api-field:`Status.Err` contained as the error of
            the attachment task, of the request, or of the container that the request
            names. After each of the two requests is sent, the node's daemon log has an
            entry at the error level that contains that error.
        - - 2
          - An address that the start requests on the network, or that the connect
            requests, is not available on the network from when the request is sent
            until it responds. For an IPv6 address, case 2 holds only where the request
            requests no IPv4 address on the network, or an IPv4 address that the request
            requests is not available on the network from when the request is sent until
            it responds. Case 2 holds whether or not the node has a local attachment to
            the network, and whether or not the network was created with
            :api-field:`ConfigFrom`. The subnets of an overlay network created with
            :api-field:`ConfigFrom` are the subnets that its allocation gives it.
          - The attachment task stays in the ``new`` state until it is deleted. The
            attachment task is deleted before the request responds. :api-op:`GET /tasks`
            with the :api-query:`runtime=attachment` filter reports that state.
          - The :api-field:`Status.Err` of the attachment task is empty until the task
            is deleted.
          - After each of the two requests is sent, the leader manager's log has an
            entry at the error level that contains :log:`task allocation failure`. Such
            an entry gives, in a field, the error of the allocation. The responses to
            the two requests do not contain that error. The daemon log of a node other
            than the leader manager has no entry, at any level, that contains that
            error.
        - - 3
          - The network cannot be allocated from when the request is sent until it
            responds. Case 3 holds whether or not the network was created with
            :api-field:`ConfigFrom`.
          - The attachment task stays in the ``new`` state until it is deleted. The
            attachment task is deleted before the request responds. :api-op:`GET /tasks`
            with the :api-query:`runtime=attachment` filter reports that state.
          - The :api-field:`Status.Err` of the attachment task is empty until the task
            is deleted.
          - After each of the two requests is sent, the leader manager's log has an
            entry at the error level that contains :log:`task allocation failure`. Such
            an entry gives, in a field, the error of the allocation. The responses to
            the two requests do not contain that error. The daemon log of a node other
            than the leader manager has no entry, at any level, that contains that
            error.

.. expectation:: With an available static IPv4 address, a static IPv6 address is ignored
    :id: SWARM-OVL-STATIC-ADDRESS-IPV6-IGNORED
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :concerns: SWARM-OVL-ATTACH-FAILURE-TIMEOUT
    :violates: REQ-SWARM-NETWORK-STATIC-ADDRESS

    *Applies to:* A node whose availability is ``active``, an attachable overlay network
    N, and a created or stopped standalone container C on that node and on N, with a
    static IPv4 address on N that is available on N, and a static IPv6 address on N that
    is not available on N, from when the start is sent until it responds

    :api-op:`POST /containers/{id}/start` for C on that node responds 204. :api-op:`GET
    /containers/{id}/json` for C then reports, in C's entry for N in
    :api-field:`NetworkSettings.Networks`, an :api-field:`IPAMConfig` that gives C's
    static IPv4 address and no :api-field:`IPv6Address`.

.. expectation:: On an unattached node, a start with an off-subnet address responds 500 after 20 seconds
    :id: SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED
    :observed_from: api:active
    :depends_on: none
    :platforms: linux, windows
    :exact_form_of: SWARM-OVL-STATIC-ADDRESS-OUTSIDE
    :concerns: SWARM-OVL-STATIC-ADDRESS-OUTSIDE
    :violates: PRIN-ERRORS-ACTIONABLE, PRIN-FAIL-FAST, REQ-API-ERROR-STATUS

    *Applies to:* An attachable overlay, and a node without a local attachment to it

    On that node, :api-op:`POST /containers/create` for a container on the overlay, with
    a static IPv4 address outside the overlay's subnets, responds 201. :api-op:`POST
    /containers/{id}/start` for that container then responds 500 after 20 seconds,
    whether or not the node has a local attachment to the overlay when the start is
    sent. The message of that response contains :api-error:`attaching to network failed,
    make sure your network options are correct and check manager logs: context deadline
    exceeded`.

.. expectation:: A static address outside the overlay's subnets is refused at create or start
    :id: SWARM-OVL-STATIC-ADDRESS-OUTSIDE
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux, windows
    :refines: REQ-SWARM-ATTACH-FAILURE-START, PRIN-FAILS-CLOSED

    *Applies to:* An attachable overlay, and any node of the Swarm

    On that node, :api-op:`POST /containers/create` for a container on the overlay, with
    a static IPv4 address outside the overlay's subnets, responds with a 4xx or 5xx
    status. Or :api-op:`POST /containers/create` responds 201, and :api-op:`POST
    /containers/{id}/start` for that container then responds with a 4xx or 5xx status.

.. expectation:: Addresses that are not static stay inside the subnet's IPRange
    :id: SWARM-OVL-IPRANGE
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-NETWORK-SUBNET-CONFIG, REQ-SWARM-NETWORK-STATIC-ADDRESS
    :within: SWARM-CEIL-ALLOCATION

    *Applies to:* An overlay network with a subnet that has an :api-field:`IPRange`

    Every task address, VIP and node load-balancer address in that subnet is inside that
    :api-field:`IPRange`. A task address is an address of a task other than an
    attachment task (:ref:`swarm-network-readme-terms-of-a-swarm` in :doc:`README`). The
    address in that subnet of each standalone container that is on the network and does
    not request a static address is inside that :api-field:`IPRange` too. :api-op:`GET
    /tasks` reports the task addresses in the network attachments of each task other
    than an attachment task. :api-op:`GET /services/{id}` reports the VIPs in
    :api-field:`Endpoint.VirtualIPs`. :api-op:`GET /networks/{id}` on a node with a
    local attachment to the network reports the addresses of that node's endpoints in
    :api-field:`Containers`. Those endpoints include the endpoints of that node's tasks,
    the endpoints of that node's standalone containers and that node's load-balancer
    endpoint. When the request that created the network gave no :api-field:`Gateway` for
    the subnet, the :api-field:`Gateway` that :api-op:`GET /networks/{id}` on a manager
    reports for the subnet is inside that :api-field:`IPRange` too. Any
    :api-field:`Gateway` of that subnet, whether the create request gave it or the
    manager chose it, is not a task address, VIP or node load-balancer address in that
    subnet. Such a :api-field:`Gateway` is also not the address in that subnet of a
    standalone container that is on the network and does not request a static address.

.. expectation:: Without a Gateway, the gateway is the lowest assignable IPRange address
    :id: SWARM-OVL-IPRANGE-GATEWAY
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :exact_form_of: SWARM-OVL-IPRANGE
    :within: SWARM-CEIL-ALLOCATION

    *Applies to:* A subnet for which the create request of its overlay network gave an
    :api-field:`IPRange` and no :api-field:`Gateway`

    The :api-field:`Gateway` that :api-op:`GET /networks/{id}` on a manager reports for
    the subnet is the lowest address in :api-field:`IPRange`, other than the subnet's
    network address when the subnet is an IPv6 subnet or an IPv4 subnet with a prefix
    length of 30 or less. For an IPv4 subnet with a prefix length of 31 or 32, the
    network address can be the :api-field:`Gateway`.

.. _swarm-networking-the-ingress-network:

The ingress network
===================

This section covers the requests that create or delete an ingress network, the requests
that name an ingress network or that need one, and which nodes list an ingress network
and set it up.

.. expectation:: A second ingress network is refused
    :id: SWARM-INGRESS-DUPLICATE
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-INGRESS-SINGLE, REQ-API-ERROR-STATUS, REQ-SWARM-INGRESS-LEGACY-FORM

    *Applies to:* A Swarm with an ingress network

    :api-op:`POST /networks/create` for a network of the :driver:`overlay` driver with
    :api-field:`Ingress` set and :api-field:`Attachable` not set responds with a 4xx
    status.

.. expectation:: A labeled ingress beside a custom one is listed but not allocated
    :id: SWARM-INGRESS-LABEL-SECOND
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :within: SWARM-CEIL-ALLOCATION
    :narrows: SWARM-SCOPED-CREATE-ALLOCATED
    :concerns: SWARM-INGRESS-DUPLICATE
    :violates: REQ-SWARM-INGRESS-SINGLE, REQ-SWARM-NETWORK-SCOPE-VISIBLE

    *Applies to:* A Swarm whose ingress network was created with :api-field:`Ingress`
    set, under a name other than :network:`ingress`

    :api-op:`POST /networks/create` for a network of the :driver:`overlay` driver named
    :network:`ingress`, with the label ``com.docker.swarm.internal`` and without
    :api-field:`Ingress`, responds 201 with an empty :api-field:`Warning`. :api-op:`GET
    /networks` on a manager then lists two networks whose :api-field:`Ingress` is true.
    While the manager that was the leader when the request responded is still the leader
    and its daemon does not restart, the new network is not allocated: :api-op:`GET
    /networks/{id}` on a manager does not report its :api-field:`Driver`, also after the
    other ingress network is deleted.

.. expectation:: Without an ingress network, ingress-mode ports are refused
    :id: SWARM-INGRESS-ABSENT-PUBLISH
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :refines: REQ-SWARM-INGRESS-REPLACEABLE, REQ-API-ERROR-STATUS

    *Applies to:* A Swarm without an ingress network, and, for the update, a service
    that publishes no port in ingress mode

    :api-op:`POST /services/create` and :api-op:`POST /services/{id}/update` with an
    entry of :api-field:`EndpointSpec.Ports` whose :api-field:`PublishMode` is
    ``ingress``, is not set, or is a value that the API reference does not list respond
    with a 4xx status, whether or not that entry gives a :api-field:`PublishedPort`. The
    create adds no service, and the update does not change the service.

.. _swarm-networking-deliberately-not-asserted:

***************************
 Deliberately not asserted
***************************

- The existence, names and topology of internal sandboxes, network-namespace paths, and
  generated :link-kind:`veth`, bridge and VXLAN interface names, beyond what an
  expectation states.
- The order in which the daemon allocates subnets from an address pool, addresses within
  a subnet, the published ports that the daemon assigns to a service that does not set
  :api-field:`PublishedPort`, and VNIs to networks created without
  :drvopt:`com.docker.network.driver.overlay.vxlanid_list`, beyond what an expectation
  states.
- The value of :api-field:`LocalLBIndex`, an internal firewall mark that :cli:`docker
  network inspect --verbose` shows.
