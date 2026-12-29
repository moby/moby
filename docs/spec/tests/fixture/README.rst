#########
 Fixture
#########

A spec project for the tests of the tooling: tests/test_build.py builds it with the configuration
and extensions in src/.

.. principle:: The root principle of the fixture
    :id: PRIN-TEST-ROOT

    The daemon does what the fixture says.

.. principle:: A promise holds across releases
    :id: PRIN-STABLE

    A promise that its source says may change violates this principle.

The settings of every subsystem: the README shows the implementation settings and leaves out the
behavior settings, and the build warns about the second.

.. vocabulary:: implementation_settings
    :subsystem: shared

The vantage points of every subsystem:

.. vocabulary:: observed_from
    :subsystem: shared

The documents of the fixture, which have no scope directive:

.. spec-documents::
    :no-scope:

.. toctree::

    network/README
    swarm/README
    storage/novocab

.. _readme-rules:

*******
 Rules
*******

.. limit::
    :introduction:

An expectation of the fixture holds only on a fixture node.

.. _readme-a-rule-after-the-introduction:

A rule after the introduction
=============================

An expectation of the fixture holds only where the fixture says so.

.. _readme-scope:

*******
 Scope
*******

.. limit::

The rules of this section limit an expectation.

.. _readme-limits:

Limits
======

The sections that state a limit:

.. limits::

.. _readme-defects:

Defects
=======

A defect narrows an expectation.
