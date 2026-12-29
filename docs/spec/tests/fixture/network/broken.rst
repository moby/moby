##############
 Broken items
##############

Each item here breaks one rule, which tests/test_build.py expects the build to report. A document
that LAX_DOCS does not list is held to every rule, as this one is.

.. expectation:: A defect whose category is written
    :id: NET-TEST-WRITTEN-CATEGORY
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-CONTRACT
    :category: contract

.. expectation:: An expectation whose needed_when is written
    :id: NET-TEST-WRITTEN-NEEDED-WHEN
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY
    :requires: NET-HOST-TEST-WRITTEN-NEEDED-WHEN, NET-HOST-TEST-EXTENDED-NEEDED-WHEN, NET-HOST-TEST-EXTENDED-WHEN,
        NET-HOST-TEST-REPLACED-WHEN
    :needed_when: Written by hand.

    The API answers.

.. hostreq:: A host requirement whose needed_when is written
    :id: NET-HOST-TEST-WRITTEN-NEEDED-WHEN
    :kind: config
    :platforms: linux
    :needed_when: Written by hand.

    *Needed when:* For a container.

.. hostreq:: A host requirement whose needed_when a needextend writes
    :id: NET-HOST-TEST-EXTENDED-NEEDED-WHEN
    :kind: config
    :platforms: linux

    *Needed when:* For a container.

.. needextend:: NET-HOST-TEST-EXTENDED-NEEDED-WHEN
    :needed_when: Written by a needextend.

.. hostreq:: A host requirement whose when a needextend changes
    :id: NET-HOST-TEST-EXTENDED-WHEN
    :kind: config
    :platforms: linux

    *Needed when:* For a container.

.. needextend:: NET-HOST-TEST-EXTENDED-WHEN
    :when: iptables-backend

.. hostreq:: A host requirement whose when a needextend replaces with another
    :id: NET-HOST-TEST-REPLACED-WHEN
    :kind: config
    :platforms: linux
    :when: nftables-backend

    *Needed when:* For a container.

.. needextend:: NET-HOST-TEST-REPLACED-WHEN
    :when: iptables-backend

.. req:: A requirement with the ID of an expectation
    :id: NET-TEST-NOT-A-REQ
    :source_kind: docs
    :source: The fixture
    :refines: PRIN-TEST-ROOT

.. expectation:: An expectation with the ID of a requirement
    :id: REQ-NET-TEST-NOT-AN-EXPECTATION
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: An expectation that depends on none and on the OS
    :id: NET-TEST-NONE-AND-OS
    :observed_from: api
    :depends_on: none, os-linux
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: A detector that does not say what it detects
    :id: NET-TEST-SAYS-NOTHING
    :observed_from: api
    :depends_on: none
    :platforms: linux

.. expectation:: Two vantage points without a separator
    :id: NET-TEST-OBSERVED-TWO
    :observed_from: node ctr
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: A vantage point outside the vocabulary
    :id: NET-TEST-OBSERVED-UNKNOWN
    :observed_from: api:manager
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: An empty vantage point
    :id: NET-TEST-OBSERVED-EMPTY
    :observed_from: api,
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: Two arrows
    :id: NET-TEST-OBSERVED-ARROWS
    :observed_from: node → ctr → node
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: A written vantage
    :id: NET-TEST-VANTAGE-WRITTEN
    :observed_from: api
    :vantage: node
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: Roles whose names the repository does not have
    :id: NET-TEST-ROLES
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

    :dockerd-flag:`--default-address-pools` is a daemon.json key, not a flag.
    :drvopt:`com.docker.network.bogus.driver` ends like an option. :ipt-chain:`bridge` and
    :nft-chain:`bridge` are strings of libnetwork, not chains. :repo-path:`/etc/passwd` and
    :repo-path:`../..` are outside the repository, and :repo-path:`API/openapi.yaml` has the wrong
    case. :repo-path:`project/PACKAGERS.md#no-such-heading` names no heading, and
    :repo-path:`api/openapi.yaml#paths` names no Markdown file. :api-op:`POST /networks/create trailing` and :api-op:`GET /networks/abc/bogus` are not
    operations. :dockerd-flag:`-X` is not a shorthand. :kconfig:`NOT_A_KCONFIG` is in no host
    requirement, and :kconfig:`CONFIG_BRIDGE` has its prefix. :errno:`ENOTANERRNO` and :signal:`SIGNOPE` do not exist. :nft-table:`filter-FORWARD`
    is a chain. :drvopt:`com.docker.netwrok.brige.*` matches no option. :daemon-json:`userland-proxi`
    is misspelled, and :daemon-json:`--icc` is a flag.

.. expectation:: An expectation that names a kernel option of its own
    :id: NET-TEST-OWN-KCONFIG
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY
    :kernel_options: ONLY_ON_AN_EXPECTATION

    Only a host requirement's kernel options count: :kconfig:`ONLY_ON_AN_EXPECTATION`.

.. expectation:: An expectation that has a kind of its own
    :id: NET-TEST-OWN-KIND
    :observed_from: api
    :depends_on: os-linux
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY
    :requires: NET-HOST-TEST-OWN-SECONDS
    :kind: os

    Only a host requirement has a kind.

.. hostreq:: A host requirement that has seconds of its own
    :id: NET-HOST-TEST-OWN-SECONDS
    :kind: os
    :platforms: linux
    :seconds: 5

    *Needed when:* For a container.

    *Needed when:* For a task.

.. expectation:: A ceiling that is named but not linked
    :id: NET-TEST-CEILING-UNLINKED
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

    It holds within :need:`[[title|lower]] ceiling ([[seconds]] s)
    <NET-CEIL-TEST>`.

.. expectation:: A host requirement of another platform
    :id: NET-TEST-WRONG-PLATFORM
    :observed_from: api
    :depends_on: none
    :platforms: windows
    :rationale: RAT-NET-TEST-WHY
    :requires: NET-HOST-TEST-KERNEL

.. expectation:: An expectation with a retired ID
    :id: NET-TEST-RETIRED
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: A vantage that a needextend writes
    :id: NET-TEST-EXTENDED-VANTAGE
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. needextend:: NET-TEST-EXTENDED-VANTAGE
    :vantage: node

.. expectation:: An observed_from that a needextend changes
    :id: NET-TEST-EXTENDED-OBSERVED
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. needextend:: NET-TEST-EXTENDED-OBSERVED
    :observed_from: no such vantage point

.. expectation:: A covered_by that is written
    :id: NET-TEST-WRITTEN-COVERED-BY
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY
    :covered_by: NET-HOST-TEST-KERNEL

.. expectation:: A covered_by that a needextend writes
    :id: NET-TEST-EXTENDED-COVERED-BY
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. needextend:: NET-TEST-EXTENDED-COVERED-BY
    :covered_by: NET-HOST-TEST-KERNEL

.. needextend:: type == "expectation" and "SWARM-HOST-TEST-DESCRIBES-NODE" in covered_by and "linux" in platforms
    :+requires: NET-HOST-TEST-KERNEL

.. expectation:: A contract that refines the requirement with the ID of an expectation
    :id: NET-TEST-REFINES-NOT-A-REQ
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: NET-TEST-NOT-A-REQ

.. rationale:: A rationale with the ID of an expectation
    :id: NET-TEST-NOT-A-RATIONALE

    Its ID has no RAT- prefix.

.. principle:: A principle with the ID of an expectation
    :id: NET-TEST-NOT-A-PRINCIPLE

    Its ID has no PRIN- prefix.

.. hostreq:: A host requirement without HOST in its ID
    :id: NET-TEST-NOT-A-HOSTREQ
    :kind: os
    :platforms: linux

    *Needed when:* Without the facility, the daemon logs an error.

.. ceiling:: A ceiling without CEIL in its ID
    :id: NET-TEST-NOT-A-CEILING
    :seconds: 30

.. expectation:: An expectation with the ID of a host requirement
    :id: NET-HOST-TEST-NOT-AN-EXPECTATION
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY
    :requires: NET-TEST-NOT-A-HOSTREQ
    :within: NET-TEST-NOT-A-CEILING

.. expectation:: A CLI form that does not depend on the CLI
    :id: NET-TEST-CLI-WITHOUT-CLI
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :cli_for: NET-TEST-DETECTOR
    :rationale: RAT-NET-TEST-WHY, NET-TEST-NOT-A-RATIONALE

.. expectation:: A dependency on Linux on a Windows node
    :id: NET-TEST-OS-LINUX-ON-WINDOWS
    :observed_from: api
    :depends_on: os-linux
    :platforms: windows
    :rationale: RAT-NET-TEST-WHY

.. expectation:: A dependency on Windows on a Linux node
    :id: NET-TEST-OS-WINDOWS-ON-LINUX
    :observed_from: api
    :depends_on: os-windows
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. req:: A requirement without a source
    :id: REQ-NET-TEST-NO-SOURCE
    :source_kind: docs

.. expectation:: A contract that refines the requirement without a source
    :id: NET-TEST-REFINES-NO-SOURCE
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: REQ-NET-TEST-NO-SOURCE

.. expectation:: A contract that refines a promise that may change
    :id: NET-TEST-REFINES-UNSTABLE
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: REQ-NET-TEST-MAY-CHANGE

.. expectation:: Provisional on a promise that does not say it may change
    :id: NET-TEST-PROVISIONAL-ON-STABLE
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :provisional_on: REQ-NET-TEST-PROMISE

.. hostreq:: A host requirement that no expectation needs
    :id: NET-HOST-TEST-UNNEEDED
    :kind: os
    :platforms: linux
    :kernel_options: CONFIG_BRIDGE

.. expectation:: A detector that narrows
    :id: NET-TEST-NARROWS-NOT-DEFECT
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :narrows: NET-TEST-DETECTOR
    :rationale: RAT-NET-TEST-WHY

.. expectation:: A detector that concerns
    :id: NET-TEST-CONCERNS-NOT-DEFECT
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :concerns: NET-TEST-DETECTOR
    :rationale: RAT-NET-TEST-WHY

.. expectation:: A defect that affects no expectation
    :id: NET-TEST-DEFECT-AFFECTS-NOTHING
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT

.. expectation:: A detector whose rationale names it back
    :id: NET-TEST-CYCLE
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-CYCLE

    A request responds 200.

.. rationale:: A rationale that names the detector that links it
    :id: RAT-NET-TEST-CYCLE

    A change to the response should be deliberate (:need:`NET-TEST-CYCLE`).

.. expectation:: A detector that pins itself
    :id: NET-TEST-SELF-LINK
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY
    :pins: NET-TEST-SELF-LINK

    A request responds 200.

.. req:: A requirement that no expectation refines
    :id: REQ-NET-TEST-UNREFINED
    :source_kind: docs
    :source: The fixture

.. req:: A promise that may change, which no expectation is provisional on
    :id: REQ-NET-TEST-UNSTABLE-UNUSED
    :source_kind: docs
    :source: The fixture
    :violates: PRIN-STABLE

.. ceiling:: A ceiling that bounds nothing
    :id: NET-CEIL-TEST-UNUSED
    :seconds: 30

.. rationale:: A rationale that no expectation links
    :id: RAT-NET-TEST-UNUSED

    Nothing links it.

.. req:: A requirement with a written category and vantage
    :id: REQ-NET-TEST-CATEGORY
    :source_kind: docs
    :source: The fixture
    :category: contract
    :vantage: node

.. expectation:: A contract that refines the requirement with a written category
    :id: NET-TEST-REFINES-CATEGORY
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: REQ-NET-TEST-CATEGORY

.. expectation:: An empty observed_from
    :id: NET-TEST-OBSERVED-NOTHING
    :observed_from:
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: Words for an arrow
    :id: NET-TEST-OBSERVED-WORDS
    :observed_from: underlay to node
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: A contract that a needextend gives a violation
    :id: NET-TEST-EXTENDED-CATEGORY
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: REQ-NET-TEST-PROMISE

.. needextend:: NET-TEST-EXTENDED-CATEGORY
    :+violates: PRIN-TEST-ROOT

.. needextend:: REQ-NET-TEST-NO-SOURCE
    :vantage: node

.. expectation:: A provisional expectation whose category is written, as its links give it
    :id: NET-TEST-WRITTEN-MATCHING
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :provisional_on: REQ-NET-TEST-MAY-CHANGE
    :category: provisional

.. expectation:: The CLI form of a CLI expectation
    :id: NET-TEST-CLI-OF-CLI
    :observed_from: api
    :depends_on: cli
    :platforms: linux
    :cli_for: NET-TEST-CLI-TARGET
    :rationale: RAT-NET-TEST-WHY

.. expectation:: A CLI expectation that another names as its API form
    :id: NET-TEST-CLI-TARGET
    :observed_from: api
    :depends_on: cli
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. needextend:: REQ-NET-TEST-UNREFINED
    :category: contract

.. needextend:: type == "expectation" and "A retitled section" in sections
    :+requires: NET-HOST-TEST-KERNEL

.. needextend:: type == "expectation" and 'A section in single quotes' in sections
    :+requires: NET-HOST-TEST-KERNEL

.. note::

    .. needextend:: type == "expectation" and sections[0] == "A nested section by index"
        :+requires: NET-HOST-TEST-KERNEL

.. needextend:: type == "expectation" and docname in ['network/no-such-spec', 'network/brokn']
    :+requires: NET-HOST-TEST-KERNEL

.. needextend:: type == "expectation" and docname == "network/retitled"
    :+requires: NET-HOST-TEST-KERNEL

.. needextend:: type == "expectation" and ("linx" in platforms)
    :+requires: NET-HOST-TEST-KERNEL

.. needextend:: type == "expectation" and docname == "network/good" and "In a Swarm" in sections
    :+requires: NET-HOST-TEST-KERNEL

.. needextend:: type == "expectation" and docname == "network/broken" and "swarm/" in docname
    :+requires: NET-HOST-TEST-KERNEL

.. needextend:: docname in ["network/broken", "network/brokn"] and id == "NET-TEST-EXTENDED-VANTAGE"
    :+requires: NET-HOST-TEST-KERNEL

.. needextend:: type == "expectation" and (docname == "network/broken"
    :+requires: NET-HOST-TEST-KERNEL

.. needextend:: type == "expectation" and nosuchname == 1
    :+requires: NET-HOST-TEST-KERNEL

.. needextend:: type == "expectation" and id.nosuchmethod()
    :+requires: NET-HOST-TEST-KERNEL

.. expectation:: An observed_from that wraps
    :id: NET-TEST-OBSERVED-WRAPPED
    :observed_from: underlay → node or
        ctr
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

.. expectation:: A title that joins two clauses; with a semicolon
    :id: NET-TEST-SEMICOLON
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-CONTRACT

    The body joins two clauses; with a semicolon. Code is not prose: ``a; b`` and :cli:`docker x; y`
    hold no semicolon that counts.

.. expectation:: A statement in the list below that names a position, as "the next item" does
    :id: NET-TEST-POSITIONAL
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-CONTRACT

    *Applies to:* A daemon

    The daemon does what the previous sentence says. A value above 1280 and a previous daemon are
    not positions. The phrase "the table below" is an example, and ``the table below`` is code.

Text between items that points at the table below breaks the rule too. The phrase "the previous
sentence" in double quotes is an example of what the rule forbids, as is "see ``x`` in the table
below". Markup inside a phrase does not hide it: the **following** section, and the next table.

.. expectation:: A detector whose nested rationale names a position
    :id: NET-TEST-POSITIONAL-NESTED
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-POSITIONAL-OUTER, RAT-NET-TEST-POSITIONAL-INNER

    The API answers.

.. rationale:: A rationale that holds another
    :id: RAT-NET-TEST-POSITIONAL-OUTER

    The outer rationale names no position.

    .. rationale:: A rationale inside a rationale
        :id: RAT-NET-TEST-POSITIONAL-INNER

        The inner rationale names the following item.

.. expectation:: A statement that opens with a starting state
    :id: NET-TEST-OPENS-WITH-STATE
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-CONTRACT

    While the daemon runs, it responds.

.. expectation:: A statement that opens with an emphasized starting state
    :id: NET-TEST-OPENS-WITH-EMPHASIS
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-CONTRACT

    .. A comment before the statement.

    *While* the daemon runs, it responds. *Applies to:* is not the first paragraph.

A vocabulary that conf.py does not have, and one for a subsystem that it has no rows for:

.. vocabulary:: no_such_vocabulary

.. vocabulary:: observed_from
    :subsystem: storage

.. vocabulary:: categories
    :subsystem: network

A scope of two paragraphs, and a second scope:

.. scope::

    One paragraph.

    Another paragraph.

.. scope::

    the broken items.

.. scope::

    the broken items, again.

.. toctree::
    :hidden:

    ipvlan-networking
    vocabulary

A list of documents without scopes, whose toctree names one with a scope:

.. spec-documents::
    :no-scope:

A paragraph that repeats the scope of good.rst: the items that meet every rule, with a link to the
Markdown rendering.

***********
 Placement
***********

A section without a label that states a limit, and a limits directive outside a README:

.. limit::

.. limits::

.. expectation:: A contract that the placement defects narrow
    :id: NET-TEST-PLACED-CONTRACT
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT
    :requires: NET-HOST-TEST-SWARM-WHEN

    The daemon answers.

.. expectation:: A detector between the contract and a defect
    :id: NET-TEST-PLACED-BETWEEN
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

    The API answers.

.. expectation:: A defect that a detector parts from what it narrows
    :id: NET-TEST-PLACED-APART
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-PLACED-CONTRACT

    The daemon does not answer.

.. expectation:: A defect that is the exact form of another spec's expectation
    :id: BR-TEST-PLACED-EXACT-FORM
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :exact_form_of: NET-TEST-CONTRACT
    :narrows: NET-TEST-CONTRACT

    The daemon responds 500.

.. expectation:: A defect whose target is in the mirror of this section
    :id: NET-TEST-PLACED-MIRROR-TARGET
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: SWARM-TEST-MIRRORED-TARGET

    The daemon does not answer a manager.

Repeated title
==============

.. expectation:: A contract in the first of two subsections of one title
    :id: NET-TEST-PLACED-TWIN-TARGET
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    The daemon answers twice.

Links to :doc:`README.md <../README>` and :doc:`README.rst <../README>` name files, and a link to
:doc:`the fixture <../README>` has text of its own, which a document for readers does not.

.. _not-broken-label:

A label that does not start with the name of its document
=========================================================

The section has a label of another document.

.. hostreq:: A host requirement whose when setting only a subsystem that extends network lists
    :id: NET-HOST-TEST-SWARM-WHEN
    :kind: config
    :platforms: linux
    :when: swarm
    :tags: encrypted

    *Needed when:* The node is in a Swarm, for an encrypted overlay network.

***********************************
 Another section of repeated title
***********************************

Repeated title
==============

The subsection has the title of a subsection of Placement, which holds NET-TEST-PLACED-TWIN-TARGET.

.. expectation:: A defect in a subsection of the title of the one that holds what it narrows
    :id: NET-TEST-PLACED-TWIN
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-PLACED-TWIN-TARGET

    The daemon does not answer twice. This body uses A Retired *fixture*
    phrase, over a line break and with markup, and uses a retired fixture phrase again. It uses an
    allowed fixture phrase, which spec_retired_phrases allows in this document.

.. expectation:: A defect whose target sits in a section of another document
    :id: NET-TEST-PLACED-OTHER-DOC
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :violates: PRIN-TEST-ROOT
    :narrows: NET-TEST-STORAGE-CONTRACT

    The daemon does not answer at all.

*******************
 An unmarked limit
*******************

An expectation of this section holds only on Linux nodes.

.. not a limit: says what the section holds

This section holds only the items that test the check of an unmarked limit.

.. not a limit: precedes a paragraph without the wording

The daemon answers.

.. not a limit: a list whose items say what the section holds

- The daemon answers in a list.
- A list item with a nested list:

  - This section holds only the items that test the check of an unmarked limit.

.. not a limit: precedes a list without the wording

- The daemon answers in a second list.

.. not a limit: precedes a definition list

A fixture definition
    The daemon answers in a definition list.

.. _broken-a-marked-introduction:

***********************
 A marked introduction
***********************

.. limit::
    :introduction:

An expectation of this section holds only on Linux nodes.

.. expectation:: The API answers after a marked introduction
    :id: NET-TEST-AFTER-MARKED-INTRODUCTION
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    The daemon answers.

An expectation of this section holds only on a worker.

A subsection after a marked introduction
========================================

An expectation of this subsection holds only on a manager.

*************************
 A pointing introduction
*************************

:doc:`../README` gives the rules of this section. :need:`PRIN-TEST-ROOT` states its principle.

A subsection that says what it covers
=====================================

This subsection covers what :doc:`../README` gives.

A subsection with an introduction of references
===============================================

:doc:`../README` and :need:`PRIN-TEST-ROOT` say what holds here.

- A list makes this introduction more than references.

*****************************************
 A pointing introduction before an item
*****************************************

:doc:`../README` gives the rules of this section.

.. expectation:: The API answers after a pointing introduction
    :id: NET-TEST-AFTER-POINTING-INTRODUCTION
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    The daemon answers.

****************************************************
 An introduction that goes on after its reference
****************************************************

:doc:`../README` gives the rules. This section covers the probe.

***************
 Defined terms
***************

This section breaks the rules of defined terms. A :dfn:`fixture flow` is defined again here.

A :dfn:`fixture section word` is a word of this section. A :dfn:`fixture dead word` is a word that
no text uses.

.. expectation:: A fixture flow is broken
    :id: NET-TEST-TERMS-BROKEN
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :refines: PRIN-TEST-ROOT

    A :dfn:`fixture item word` is a word of this item. The fixture author word decides it.

A :dfn:`fixture late word` is a word that this section defines after its item. The fixture late
word is used here.

A 3" pipe comes before the "fixture flow" example here.

*****************
 Another section
*****************

This section uses a fixture section word outside the section that defines it, and a fixture flow.
A :dfn:`fixture lane` is a path of a fixture flow.

A subsection
============

This subsection takes the only fixture lane of the fixture.

A link with another scheme than https: `run <javascript:alert(1)>`__.

.. raw:: html

    <script>alert(1)</script>

.. expectation:: An item whose ID the build reserves
    :id: NET-TEST-RESERVED
    :observed_from: api
    :depends_on: none
    :platforms: linux
    :rationale: RAT-NET-TEST-WHY

    A request responds 200.

**********************************
 A section with two of one title
**********************************

Twin
====

The first subsection.

Twin
====

The second subsection, with the path of titles of the first.
