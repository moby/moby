################################################
 Valid items in a subsystem that extends others
################################################

.. scope::

    the items of a nested subsystem that meet every rule.

Its labels start with ``swarm-network-good-``, because network/good.rst has the same file name.

.. expectation:: An expectation from a vantage point of each extended subsystem
    :id: SWARM-TEST-VANTAGES
    :observed_from: task → ctr
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY
    :requires: SWARM-HOST-TEST-WHEN, SWARM-HOST-TEST-CASE, SWARM-HOST-TEST-NO-CASE
    :tags: swarm

    A container sees the packet from the task.

.. hostreq:: A host requirement whose when settings come from both extended subsystems
    :id: SWARM-HOST-TEST-WHEN
    :kind: config
    :platforms: linux
    :when: swarm; iptables-backend
    :tags: macvlan, encrypted

    *Facility:* A facility of the fixture

    *Needed when:* An expectation links it when a case of the expectation has a task on an overlay network. Without the facility, the task does not start.

.. hostreq:: A host requirement without when that states a case
    :id: SWARM-HOST-TEST-CASE
    :kind: config
    :platforms: linux
    :tags: macvlan

    *Needed when:* An expectation links it when a case of the expectation has a task on an overlay network.

.. hostreq:: A host requirement with when that states no case
    :id: SWARM-HOST-TEST-NO-CASE
    :kind: config
    :platforms: linux
    :when: swarm
    :tags: encrypted

    *Needed when:*

    Without the facility, the task does not start.

.. _swarm-network-good-placement:

***********
 Placement
***********

.. expectation:: A contract of a manager in the Placement section
    :id: SWARM-TEST-CONTRACT
    :observed_from: api:mgr
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    The manager answers.

.. expectation:: A contract about any node that a manager or a worker observes
    :id: SWARM-TEST-ANY-NODE-MGR
    :observed_from: api:mgr, api:wkr
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    *Applies to:* A Swarm, and any node of the Swarm

    On that node, the daemon answers.

.. expectation:: A contract about an active node
    :id: SWARM-TEST-ACTIVE-NODE
    :observed_from: api:active
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    *Applies to:* A Swarm, and an active node of the Swarm that many nodes trust

    On that node, the daemon answers.
