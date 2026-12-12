################################################
 Broken items in a subsystem that extends others
################################################

.. scope::

    the broken items of a nested subsystem.

Its labels start with ``swarm-network-broken-``, because network/broken.rst has the same file name.

.. limit::

An expectation of this document holds on a manager.

.. spec-documents::

.. toctree::
    :hidden:

    container-dns

.. _broken-not-swarm-network:

**********************************************
 A label that starts with the file name alone
**********************************************

The section has a label that starts with the file name, not with the path.

***********
 Placement
***********

network/broken.rst has a section of this title, which holds NET-TEST-PLACED-CONTRACT.

.. expectation:: A defect in the mirror of the section that holds what it narrows
    :id: SWARM-TEST-MIRROR-PLACED
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-PLACED-CONTRACT

    On a manager, the daemon does not answer.

.. expectation:: A contract that a defect of the mirrored section narrows
    :id: SWARM-TEST-MIRRORED-TARGET
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    On a manager, the daemon answers.

A host requirement whose *Needed when* states no case describes the node, so every expectation of
the spec's documents needs it. The needextend adds it to one of them: the build warns about the
others. Its filter leaves out the documents of another requirement, which it does not add.

.. hostreq:: A host requirement that describes the node
    :id: SWARM-HOST-TEST-DESCRIBES-NODE
    :kind: config
    :platforms: linux

    *Needed when:*

.. needextend:: id == "SWARM-TEST-MIRRORED-TARGET" and "SWARM-HOST-TEST-DESCRIBES-NODE" in covered_by and "NET-HOST-TEST-KERNEL" not in covered_by
    :+requires: SWARM-HOST-TEST-DESCRIBES-NODE

*****************************************
 A section that network/broken.rst lacks
*****************************************

.. expectation:: A defect in a section that mirrors none that holds what it narrows
    :id: SWARM-TEST-MIRROR-MISPLACED
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-PLACED-CONTRACT

    On a worker, the daemon does not answer.

This section is outside the marked introduction: an expectation of it holds only on a worker.

.. expectation:: A contract about any node that only active nodes observe
    :id: SWARM-TEST-ANY-NODE-ACTIVE
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    *Applies to:* A Swarm, and any node of the Swarm

    On that node, the daemon answers.

.. expectation:: A contract about every node, over two lines, that only active nodes observe
    :id: SWARM-TEST-EVERY-NODE-ACTIVE
    :observed_from: api:active (on that node)
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    *Applies to:* A Swarm with a network, and Every
    node of the Swarm

    On each node, the daemon answers.

.. expectation:: A contract about any node that only managers observe
    :id: SWARM-TEST-ANY-NODE-MGR-ONLY
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    *Applies to:* A Swarm, and any node of the Swarm

    On that node, the daemon answers.

.. expectation:: A contract about any node that managers and active nodes observe
    :id: SWARM-TEST-ANY-NODE-MGR-ACTIVE
    :observed_from: api:mgr, api:active
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    *Applies to:* A Swarm, and any node of the Swarm

    On that node, the daemon answers.
