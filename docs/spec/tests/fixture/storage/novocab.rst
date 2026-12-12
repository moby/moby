####################################
 A subsystem without vantage points
####################################

A subsystem whose vantage points conf.py does not list.

A limit that no README lists: the subsystem has no README.

.. limit::

.. expectation:: An expectation of a subsystem without vantage points
    :id: NET-TEST-NO-VOCABULARY
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY
    :requires: NET-HOST-TEST-STORAGE-WHEN

.. hostreq:: A host requirement whose when setting its subsystem does not list
    :id: NET-HOST-TEST-STORAGE-WHEN
    :kind: config
    :platforms: linux
    :when: swarm
    :tags: macvlan

    *Needed when:*

***********
 Placement
***********

.. expectation:: A contract that a defect in a subsection narrows
    :id: NET-TEST-STORAGE-CONTRACT
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

In a Swarm
==========

.. expectation:: A defect in a subsection apart from what it narrows
    :id: NET-TEST-STORAGE-SWARM
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-STORAGE-CONTRACT

A fixture flow is not a term of this subsystem, and a fixture reach is plain English here.
