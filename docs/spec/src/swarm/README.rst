###############################
 Swarm behavior specifications
###############################

This document gives the model that every Swarm spec shares (:ref:`readme-baseline` in
:doc:`../README` says which specs are for a node in a Swarm). This document covers these
documents:

.. spec-documents::
    :no-scope:

.. _swarm-readme-terms-of-a-swarm:

******************
 Terms of a Swarm
******************

A node is a :dfn:`node of a Swarm` from when its :api-op:`POST /swarm/init` request that
creates the Swarm, or its :api-op:`POST /swarm/join` request that joins the Swarm,
succeeds. The node stops being a node of the Swarm when its :api-op:`POST /swarm/leave`
request succeeds, or when a :api-op:`DELETE /nodes/{id}` request for the node succeeds.
A node stays a node of the Swarm while its daemon does not run. An entry that
:api-op:`GET /nodes` lists for a node that has stopped being a node of the Swarm is not
a node of the Swarm. :ref:`readme-baseline` in :doc:`../README` says until when no
expectation states anything about the daemon of a node that a :api-op:`DELETE
/nodes/{id}` request deletes.

An :dfn:`attachment task` is a task that a manager creates for the attachment of a
standalone container to a Swarm object. :api-op:`GET /tasks` lists it with the filter
:api-query:`runtime=attachment`.

A :dfn:`Swarm request` is a request that asks to create, change or delete a Swarm
object, or a request of the Engine API's Swarm operations, such as :api-op:`POST
/swarm/init`. What a request asks decides whether the request is a Swarm request,
whatever its outcome. An example is :api-op:`POST /networks/create` on a node in a Swarm
for a network of the :driver:`overlay` driver, or with :api-field:`Scope` set to
``swarm``, where the request does not set :api-field:`ConfigOnly`.

A :dfn:`request about a node-local object` is a request whose subject is a node-local
object (:ref:`readme-terms-and-outcomes` in :doc:`../README`), such as a container, an
endpoint of a container, or a network or a volume of local scope, and that asks to
create, change or delete no Swarm object. A request about a task, such as :api-op:`GET
/tasks`, is not a request about a node-local object, also where the task is an
attachment task or the request names a container.

A service's :dfn:`running tasks` are the tasks that :api-op:`GET /tasks` reports with
:api-field:`Status.State` and :api-field:`DesiredState` both ``running``. If a task has
a healthcheck, the task is a running task only once the task's container has reported
healthy, and only while that container has never reported unhealthy.

A task :dfn:`shuts down gracefully` when the orchestrator shuts the task down. Examples
are a shutdown after a scale-down, after an update that replaces the task, after the
deletion of the task's service, and after a drain of the task's node. :api-op:`POST
/containers/{id}/stop` for the task's container is not a graceful shutdown.

A :dfn:`node partition` divides the nodes of a Swarm into two sides. It blocks all
traffic between the nodes of one side and the nodes of the other, in both directions.
The managers that hold a quorum are on one side.

In an *Applies to* paragraph, "any node" and "every node" name each node of the Swarm
whose daemon runs, of each role and each availability. The expectation has a case for
each such node, and an object that the phrase places, such as a container on any node,
is on that node in that case. For a node that joins the Swarm, that a request promotes
or demotes, or whose daemon restarts,
:ref:`swarm-readme-nodes-that-join-change-role-or-restart` says from when the
expectation states something about that node.

An expectation that says that a task fails, or fails at start, is about the state
``failed``. One that says that a task is rejected, or that a node rejects it, is about
the state ``rejected``. The Swarm specs reserve the forms "reject", "rejects" and
"rejected" for a task. :ref:`swarm-readme-task-states` says when such an expectation
holds.

.. _swarm-readme-the-carry-over-rule:

*********************
 The carry-over rule
*********************

On a node in a Swarm, every expectation of the specs of a subsystem holds as written. An
expectation that holds for a container also holds for the container of a service's task,
unless its statement or its *Applies to* paragraph names a standalone container
(:ref:`readme-terms-and-outcomes` in :doc:`../README`). Such an expectation observed
from ``ctr`` also holds observed from ``task``. Such an expectation about :api-op:`POST
/containers/{id}/start` for a container also holds for the start of the container of a
service's task that the task's node makes for the task. Where an expectation that holds
for a container names a request that starts a container, also as the bound of an
interval, that start counts as such a request. For that start, a sentence that says that
the request responds with a 2xx status says that :api-op:`GET /tasks` reports the task's
:api-field:`Status.State` as ``running``. A sentence that says that the request is
refused says that the task fails (:ref:`swarm-readme-task-states`). A task that a node
rejects gets no such start. A sentence that gives the status of a refusal or the message
of the response states nothing about that start.

On a node in a Swarm, these also hold for an expectation of the specs of a subsystem:
the conventions of this document, and those of the README of the Swarm specs of the
expectation's subsystem (:ref:`readme-mirrors` in :doc:`../README` gives the text of a
mirror that also holds).

.. limit::

An expectation of the specs of a subsystem covers no Swarm request. It covers no Swarm
object, and no other request that names a Swarm object, unless the Swarm specs extend
the expectation to that Swarm object. The Swarm specs of a subsystem extend an
expectation of the subsystem to a Swarm object when the README of those Swarm specs, or
the mirror of the expectation's document, says that the expectation also holds for that
Swarm object, or for a container or an endpoint that uses it. The expectation then also
covers that Swarm object, and each request that names that Swarm object and that is not
a Swarm request. A task, the task's service, and the Swarm requests that created or
updated that service do not take the container of the task out of the scope of an
expectation about a container.

.. _swarm-readme-daemon-settings:

*****************
 Daemon settings
*****************

This document lists these behavior settings (:ref:`readme-daemon-settings` in
:doc:`../README`) for the Swarm specs of every subsystem, because the seconds of the
ceilings of every Swarm spec depend on them:

.. vocabulary:: behavior_settings
    :subsystem: swarm

.. _swarm-readme-cluster-settings:

******************
 Cluster settings
******************

For the rules of :ref:`readme-daemon-settings` in :doc:`../README`, which defines the
cluster settings, a cluster setting is a behavior setting. The README of the Swarm specs
of a subsystem lists a cluster setting where those rules have the README of a subsystem
list a behavior setting. The baseline leaves a cluster setting at the value that
:api-op:`POST /swarm/init` sets by default.

This document lists these cluster settings for the Swarm specs of every subsystem. The
readings that this document defines, the seconds of the ceilings of every Swarm spec and
whether a node stays in the Swarm depend on these settings:

.. vocabulary:: cluster_settings
    :subsystem: swarm

.. _swarm-readme-limits-in-a-swarm:

*******************
 Limits in a Swarm
*******************

The Swarm specs cover only Swarms whose managers are Linux nodes. The Swarm specs cover
no node whose daemon runs in rootless mode.

.. limits::

.. _swarm-readme-timing:

********
 Timing
********

The node's daemon carries out a request about a node-local object itself
(:ref:`readme-effects-and-responses` in :doc:`../README`).

.. _swarm-readme-moments:

Moments
=======

A ceiling of the Swarm specs gives the start of each change in its class as one of these
moments:

- when a request responds
- when a task becomes a running task (:ref:`swarm-readme-terms-of-a-swarm`)
- when a node emits the :api-event:`die` event or the :api-event:`health_status` event
  of a container
- when :api-op:`GET /tasks` first reports a new :api-field:`DesiredState` for a task
- when :api-op:`GET /services/{id}` first reports :api-field:`UpdateStatus.State` as
  ``completed`` or as ``rollback_completed`` for an update of the service
- when a node's daemon is back after a restart
- when a node partition starts, and when it is removed
  (:ref:`swarm-readme-terms-of-a-swarm`)
- after a change of leader, when :api-op:`GET /nodes` on any manager first reports
  :api-field:`ManagerStatus.Leader` as true for the new leader

A node's daemon is :dfn:`back after a restart` once the daemon's API responds again and
:api-op:`GET /info` on the node reports :api-field:`Swarm.LocalNodeState` as ``active``.

.. _swarm-readme-convergence-ceilings:

Convergence ceilings
====================

Each Swarm spec defines its own convergence ceilings (:ref:`readme-convergence-ceilings`
in :doc:`../README`), in the README of the Swarm specs of its subsystem. Each class of
change of a Swarm spec has a ceiling.

.. _swarm-readme-updates-of-a-service:

Updates of a service
====================

This section gives the start of the ceiling for an update of a service, for every effect
of :api-op:`POST /services/{id}/update` for which the ceiling of the effect's class
gives no other start.

An update :dfn:`replaces a task` of the service when, after the update's request
responds, :api-op:`GET /tasks` reports the task's :api-field:`DesiredState` as
``shutdown`` and a new task of the service in the task's place, whose :api-field:`Spec`
is the service's :api-field:`TaskTemplate` after the update. A new task is in the place
of a task of a replicated service when it has the same :api-field:`Slot`, and in the
place of a task of a global service when it is on the same node. An update does not
replace a task whose :api-field:`Status.State` is ``failed`` or ``rejected`` when the
new task appears. The fields that an update changes do not decide whether the update
replaces a task.

For an update that replaces at least one of the service's tasks, the start is when
:api-op:`GET /services/{id}` reports :api-field:`UpdateStatus.State` as ``completed``
for that update. For a rollback that the request asks for, or that the update's failure
action starts, the start is when :api-op:`GET /services/{id}` reports
:api-field:`UpdateStatus.State` as ``rollback_completed``. For an update that replaces
none of the service's tasks, the start is when the request responds.

The effect of an update on a new task is timed from the later of two moments: the start
of the ceiling for the update, and when the task becomes a running task.

.. _swarm-readme-nodes-that-join-change-role-or-restart:

Nodes that join, change role or restart
=======================================

.. not a limit: a widening

Some expectations hold on more than one node of a Swarm. An example is an expectation
that states what holds on every node or on every manager. Each expectation observed from
``api:mgr``, ``api:wkr`` or ``api:active`` is also such an expectation. Such an
expectation also applies to each of these nodes, where the node is of a kind that the
expectation is about:

- a node that joins the Swarm
- a node that a request promotes to a manager
- a node that a request demotes to a worker
- a node whose daemon restarts

.. not a limit: defines a term

In this section, the node whose :api-op:`POST /swarm/init` request creates the Swarm
joins the Swarm by that request.

.. not a limit: a timing rule

For such a node, the expectation is read as an expectation that also links the ceiling
that the README of the Swarm specs of its subsystem gives for that join, promotion,
demotion or restart. Where that README gives no ceiling for it, or the subsystem has no
Swarm specs, that ceiling is 120 seconds. Until that ceiling has passed, the expectation
states nothing about the behavior of that node, the responses of that node's API
included, other than the response to that join, promotion or demotion request itself.
That ceiling is timed from when the join, promotion or demotion request responds, or,
for a restart, from when the node's daemon is back after the restart
(:ref:`swarm-readme-moments`). That reading holds whether the join, the promotion, the
demotion or the restart came before or after the expectation's case or action. An
expectation about what holds after a daemon starts is not read this way for that
daemon's own restart (:ref:`readme-effects-and-responses` in :doc:`../README`).

.. _swarm-readme-what-a-swarm-request-stores:

What a Swarm request stores
===========================

What a Swarm request :dfn:`stores` is the ID, the name and the labels of the object that
the request creates or changes. What a Swarm request that deletes an object stores is
that the object is deleted. What a Swarm request stored holds once the request responds,
on every manager, whichever manager handled the request. An example is a network or a
service that :api-op:`GET /networks` or :api-op:`GET /services` lists with the name and
labels that the request gave.

On a manager whose node set up the object for a task or a container of the node, the
deletion of the object holds on that manager within the ceiling of the class of the
deletion, as an effect other than what the request stored.

Every effect of a Swarm request other than what the request stored holds within the
ceiling of its class on every node, the manager that handled the request included.
Examples are the effects of a request about a service, a Swarm-scoped network or a node.

.. _swarm-readme-what-holds-without-a-ceiling:

What holds without a ceiling
============================

.. not a limit: a timing rule

Two kinds of state of a task hold without a ceiling: the task's own state inside its
container, and the state that the daemon of the task's node sets up on that node for the
task before the task's process starts. Both kinds hold from when :api-op:`GET /tasks`
first reports the task's :api-field:`Status.State` as ``running``. Until then, an
expectation states nothing about either kind of state. The README of the Swarm specs of
a subsystem gives examples of each kind.

.. _swarm-readme-task-states:

Task states
===========

.. not a limit: a timing rule

An expectation about the state that a task enters, or the error that it reports, holds
when :api-op:`GET /tasks` reports that state for the task. The expectation does not hold
when :api-op:`GET /tasks` reports a state that excludes the expected state. Such a state
is a final state that the task enters without the expected one, such as ``failed`` or
``rejected`` for an expectation that the task runs, or ``running`` for an expectation
that the task fails or is rejected. While the task is in an earlier state, the verdict
is not decided. No ceiling bounds how long a task takes to enter a state, which includes
pulling its image.

.. _swarm-readme-observed-from:

***************
 Observed from
***************

Only the Swarm specs use these vantage points (:ref:`readme-vantage-points` in
:doc:`../README`):

.. vocabulary:: observed_from
    :subsystem: swarm

An expectation about the API of any node of a Swarm lists ``api:mgr, api:wkr``. It does
not list ``api``, which also covers a daemon that is not in a Swarm. An expectation
whose outcome is the response to :api-op:`POST /swarm/init` or :api-op:`POST
/swarm/join` is observed from ``api:solo``.

.. limit::

An expectation about a request about a node-local object
(:ref:`swarm-readme-terms-of-a-swarm`), or about a :cli:`docker` command that sends such
a request, is about the request sent to the API of the node that has the object. The
expectation states nothing about such a request sent to another node, such as a manager
that does not have the object.

The vantage points of an expectation whose *Applies to* paragraph says "any node" or
"every node" (:ref:`swarm-readme-terms-of-a-swarm`) together observe each node.

.. _swarm-readme-host-requirements:

*******************
 Host requirements
*******************

The host requirements of the Swarm specs can also use these settings
(:ref:`readme-host-requirements` in :doc:`../README`):

.. vocabulary:: when
    :subsystem: swarm

The tags of the host requirements of the Swarm specs (:ref:`readme-host-requirements` in
:doc:`../README`) are these:

.. vocabulary:: hostreq_tags
    :subsystem: swarm

.. toctree::
    :maxdepth: 2

    network/README
