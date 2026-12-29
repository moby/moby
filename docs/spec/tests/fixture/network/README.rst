############
 Networking
############

The documents and their scopes:

.. spec-documents::

.. toctree::

    good
    broken
    markdown
    companion
    vocabulary
    templates/nested

The settings and vocabularies of the subsystem, which its README shows:

.. vocabulary:: implementation_settings
    :subsystem: network

.. vocabulary:: behavior_settings
    :subsystem: network

.. vocabulary:: observed_from
    :subsystem: network

.. vocabulary:: when
    :subsystem: network

.. vocabulary:: hostreq_tags
    :subsystem: network

.. hostreq-coverage::

    The content follows.

.. _network-readme-terms:

*******
 Terms
*******

A :dfn:`fixture flow` is what the fixture sends.
A :dfn:`fixture model word` is a word of the fixture's model. A :dfn:`fixture wide word` is a word
that a later change uses more widely. A :dfn:`fixture reach` is what a fixture flow gets to. A
:dfn:`fixture later word` is a word that only a later change uses. A :dfn:`fixture model state` is a
state of the fixture's model that the text names otherwise. Every fixture flow has a fixture reach.

.. _network-readme-nodes:

*******
 Nodes
*******

.. limit::

An expectation holds on a node that is a host.

.. _network-readme-limits:

********
 Limits
********

The sections that state a limit:

.. limits::
