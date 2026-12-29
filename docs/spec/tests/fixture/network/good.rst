#############
 Valid items
#############

.. scope::
    :incomplete:

    the items that meet every rule, with a link to :doc:`markdown`.

Every item here meets every rule, so that the build reports nothing about this document.

A paragraph of the document itself can repeat its scope: the items that meet every rule, with a
link to the Markdown rendering.

.. limit::

An expectation of this document holds on a Linux node.

.. req:: The daemon keeps its promise
    :id: REQ-NET-TEST-PROMISE
    :source_kind: docs
    :source: The fixture
    :refines: PRIN-TEST-ROOT

.. req:: A promise that the daemon meets in no case
    :id: REQ-NET-TEST-BROKEN-PROMISE
    :source_kind: docs
    :source: The fixture

.. req:: The daemon keeps a promise that may change
    :id: REQ-NET-TEST-MAY-CHANGE
    :source_kind: docs
    :source: The fixture, which says that the behavior may change
    :violates: PRIN-STABLE

.. rationale:: A change to a detector of the fixture should be deliberate
    :id: RAT-NET-TEST-WHY

    Tests rely on it.

.. hostreq:: The kernel of the fixture
    :id: NET-HOST-TEST-KERNEL
    :kind: os
    :platforms: linux
    :kernel_options: BRIDGE
    :tags: macvlan

    *Needed when:*

.. ceiling:: The fixture converges in time
    :id: NET-CEIL-TEST
    :seconds: 30

.. needextend:: type == "expectation" and docname == "network/good" and "Valid items" in sections and "ctr" in vantage
    :+requires: NET-HOST-TEST-KERNEL

.. expectation:: Traffic from the underlay reaches the node or a container
    :id: NET-TEST-CONTRACT
    :observed_from: underlay → node or ctr (on the same node)
    :depends_on: os-linux
    :platforms: linux
    :refines: REQ-NET-TEST-PROMISE
    :within: NET-CEIL-TEST

    The names that these roles hold are where the checks look for them:
    :dockerd-flag:`--mtu`, :drvopt:`com.docker.network.driver.mtu`, :ipt-chain:`DOCKER-USER`,
    :repo-path:`api/openapi.yaml`, :repo-path:`integration/network/bridge/`, :api-op:`POST
    /networks/create` and :api-op:`GET /networks/{id}`, :dockerd-flag:`--debug`, :dockerd-flag:`-D`,
    :kconfig:`BRIDGE`, :kconfig:`CONFIG_`, :errno:`EPERM`, :errno:`ENOTCONN`, :signal:`SIGTERM`, :signal:`SIGSEGV`, :nft-table:`docker-bridges` and
    :nft-chain:`filter-FORWARD`, :drvopt:`com.docker.network.bridge.*`, :daemon-json:`userland-proxy`,
    :daemon-json:`registry-mirrors`, :ipt-chain:`DOCKER_OUTPUT`, :nft-chain:`dns-dnat`,
    :nft-table:`docker-lb-nat`. It holds within
    :need:`NET-CEIL-TEST`.

.. expectation:: The daemon breaks its promise
    :id: NET-TEST-DEFECT
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT, REQ-NET-TEST-BROKEN-PROMISE
    :narrows: NET-TEST-CONTRACT

    The daemon does what the fixture does not say.

.. expectation:: The API answers
    :id: NET-TEST-DETECTOR
    :observed_from: api, log
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

    The API answers a request.

.. expectation:: The daemon keeps a promise that may change
    :id: NET-TEST-PROVISIONAL
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :provisional_on: REQ-NET-TEST-MAY-CHANGE

    The daemon does what the fixture says, for now.

.. _good-a-section-that-states-a-limit:

*******************************
 A section that states a limit
*******************************

.. limit::
    :introduction:

.. limit::

An expectation of this section holds on a node with one interface.

A subsection of a marked section
================================

The marker of the section covers this subsection: an expectation of it holds only on a node with one
interface.

.. _good-placement:

***********
 Placement
***********

The section that the placement section of swarm/network/good.rst mirrors.

***************
 Defined terms
***************

This section uses the defined terms of the fixture as the build allows.

.. expectation:: A fixture flow takes its lane
    :id: NET-TEST-TERMS-USED
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    A fixture flow takes the fixture model word and the fixture wide word. The words "fixture
    lane" in quotes and the literal ``fixture lane`` name the term and do not use it.
