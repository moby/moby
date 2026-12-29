###################
 Markdown rendering
###################

The interface is named eth<N> in text, and ``eth<N>`` in code.

.. This comment holds <N>.

.. A comment that holds --> <i>ended</i>, which would end an HTML comment.

::

    ip link set eth<N> up

.. rationale:: An interface is named eth<N>
    :id: RAT-NET-TEST-OUTER

    The outer rationale holds another.

    .. rationale:: A rationale inside a rationale
        :id: RAT-NET-TEST-INNER

        The inner rationale.

A role in code: ``:ref:`x` and y``, and code that starts with a backquote:
:literal:`\`x\` and y`. A link to a file of the repository:
`openapi <../../../../../api/openapi.yaml>`__.

The limit is
>=1280 bytes, set with ``echo 1
> /proc/x`` and kept by
- y + z.

.. list-table::
    :header-rows: 1

    - - Pattern
      - Meaning
    - - ``a|b`` and c|d
      - Either one
        or the other

.. _markdown-cells:

Markdown cells and anchors
==========================

The title's own id starts with the name of the document, as a label does.

A status at the start of a line is not a list: the request responds
403. A count is:
1. Not a list either.

>=1280 bytes start this paragraph.

# of retries starts this one.

.. list-table::
    :header-rows: 1

    - - Release
      - Change
    - - 29.0
      - First
    - - 29.10
      - Tenth

The links of this document are in :doc:`companion`. The :repo-path:`packagers' notes
<project/PACKAGERS.md#building-docker>` link to a heading of a file of the repository. A line of a paragraph
+ that starts with a plus, or
1) with a number.

2) A second
paragraph.

- 4789\. A list item that starts
  with a number.

Lines that would make a heading, a fence or a list of the lines before them:
-
here, and
==
there, and
~~~
code, and
01. Not a list.

Text that would be HTML
=======================

Text that would be HTML elsewhere: <script>alert(1)</script>, <img src=x onerror=alert(1)>,
</p> and <!-- a comment -->.
``<script>alert(1)</script>`` in code, and
<script>alert(1)</script> at the start of a line.

.. list-table::
    :header-rows: 1

    - - Cell
      - Text
    - - <script>alert(1)</script>
      - <b>bold</b> and ``<b>``

The interface eth<N> in a title
===============================

Its section's title holds an angle bracket.

A rubric
========

A rubric heads what follows it, one level below its section's title.

.. rubric:: A heading that is no section

Text under the rubric.
