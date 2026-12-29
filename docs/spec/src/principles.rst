#####################
 Behavior principles
#####################

This document states each principle after the principles that it refines or that its
text names. :ref:`readme-requirements-principles-and-rationales` in :doc:`README` says
what a principle is. :ref:`authoring-link-rules` in :doc:`authoring` says which
expectations refine a principle.

The :dfn:`daemon's interfaces` are each of these:

- each version of the Engine API that the daemon supports
- the CLI
- the daemon's configuration
- what each version of the Engine API that the daemon supports, the CLI and the daemon's
  configuration make observable in containers and in the traffic that containers send
  and receive
- the plugin protocols that the daemon defines
- what the daemon creates or does on a host that a source promises, reliance included,
  such as the anchors that a spec names (:ref:`readme-requirements` and
  :ref:`readme-anchors` in :doc:`README`)

.. principle:: What worked with a release keeps working with later minor releases
    :id: PRIN-COMPATIBLE

    A minor release keeps working with what worked with the previous release under the
    same configuration: the clients of the daemon's interfaces, the workloads that the
    daemon runs, and the services outside the daemon that it uses, such as registries,
    logging receivers and nameservers. Toward a service outside the daemon, only the
    working is kept: the form of the daemon's requests to the service can change within
    the service's protocol. A service that its provider shuts down, or an API version
    that its provider withdraws, no longer works with the previous release either, so
    this principle keeps nothing toward it.

    A change that stops something working needs one of these:

    - a major release
    - an option that brings back what worked
    - a deprecation: a release that still has the behavior marks it deprecated in the
      deprecation list (:repo-path:`docs/deprecated.md`), and a later major or minor
      release removes it

    A patch release removes nothing that worked.

.. principle:: What a release does, later minor releases keep doing
    :id: PRIN-STABLE
    :refines: PRIN-COMPATIBLE

    What a release does at the daemon's interfaces, later minor releases keep doing. A
    change to that behavior needs what :need:`PRIN-COMPATIBLE` asks of a change that
    stops something working. A change that only a new version of the Engine API makes
    adds an interface and changes none. Removing a version of the Engine API needs a
    major release. The introduction of this document lists the daemon's interfaces.

    Everything else that the daemon creates on a host, such as its firewall rules,
    network interfaces, namespaces and files, and their names, content and order, is how
    the daemon brings the behavior of the daemon's interfaces about, and a minor release
    can change any of it.

.. principle:: Security that a user enables is not weakened
    :id: PRIN-SECURITY-NOT-WEAKENED
    :refines: PRIN-STABLE

    When a user enables a security feature, such as encryption of a network, a later
    minor release does not give weaker protection. The protection includes the
    parameters that a security review of a deployment records. Examples are the
    algorithms, the key lengths and the longest time that a key is used. An expectation
    about such a parameter states the parameter as a bound that a stronger value also
    meets. A weakening needs a major release even when an option brings back the earlier
    protection. A major release that weakens the protection of a security feature that a
    user enables states that weakening in its release notes.

.. principle:: A request does what it asks, or nothing
    :id: PRIN-FAITHFUL

    The daemon does what a request asks, or nothing. The daemon does not apply something
    other than what the request asks. The daemon does not act on objects that the
    request did not name unambiguously.

    Configuration that a request sets on an object can apply to something that the
    object does not have and that a later request can give the object. Such
    configuration asks for its effect only while the object has that thing. While the
    object does not have that thing, the request does what it asks without that effect.
    An example is a port binding of a container that has no network that gives the
    container a default route. A later connect can give the container such a network.
    The daemon then publishes the port.

.. principle:: Bad configuration fails closed
    :id: PRIN-FAILS-CLOSED
    :refines: PRIN-FAITHFUL

    A request whose configuration the daemon or a driver cannot apply is refused. The
    daemon does not start with a daemon setting whose configuration the daemon or a
    driver cannot apply. The daemon does not go on with that configuration ignored, or
    with another value in its place.

.. principle:: A request by an ambiguous name or ID prefix is refused
    :id: PRIN-AMBIGUITY-NOT-DESTRUCTIVE
    :refines: PRIN-FAITHFUL

    A request's reference to an object (:ref:`readme-terms-and-outcomes` in
    :doc:`README`) matches the object by its full ID, then by its name, then by a prefix
    of its ID. The first of these that matches decides. A request whose reference
    matches more than one object at that rank is refused. The request changes and
    deletes none of the objects that the reference matches.

.. principle:: The outcome of a request does not depend on internal ordering
    :id: PRIN-REPEATABLE
    :refines: PRIN-FAITHFUL

    The outcome of a request depends only on the request, on the state that the daemon
    reports, and on the state of the host outside the daemon's process. An order that
    the daemon chooses internally is not such state. A value that the request leaves to
    the daemon to choose, such as the name of a container that the request does not
    name, is not part of that outcome.

.. principle:: The daemon keeps the user informed
    :id: PRIN-USER-INFORMED

    The daemon keeps the user informed. It reports a problem with a request at the
    earliest point it can, in terms the user can act on. It never leaves the user to
    discover from later behavior that a request did not do what the user asked.

.. principle:: A request that asks what the daemon cannot do is refused as early as it can be
    :id: PRIN-FAIL-FAST
    :refines: PRIN-USER-INFORMED

    When the daemon cannot do what a request asks (:need:`PRIN-FAITHFUL`) because of
    what the request asks, given the properties that the objects it names keep for as
    long as they exist, the daemon refuses, with an error response, the earliest request
    at which the daemon can detect the problem. That request can be an earlier request
    than the one that asks what the daemon cannot do.

.. principle:: Errors say what to change
    :id: PRIN-ERRORS-ACTIONABLE
    :refines: PRIN-USER-INFORMED

    An error response, a task error or a log entry tells the user what to change when it
    reports a refused request, or a failure that the user's setting, option or object
    causes. The report names the setting, option or object at fault, and why, in the
    terms that the user used. It does not report internal state, such as a file path or
    a context deadline, in place of the cause.

.. principle:: Foreseeable failures are reported when the request is accepted
    :id: PRIN-WARN-AHEAD
    :refines: PRIN-USER-INFORMED

    When the daemon accepts a request with configuration that state the daemon holds
    will make the daemon refuse a later request, or make the tasks of a service fail,
    the daemon says so in the warnings of that request's response. A report when the
    daemon refuses the later request, or when the tasks fail, does not replace that
    warning. That state can change before the later request: whether an object exists,
    what holds a resource that the configuration asks for, and the configuration of the
    daemon and the host. The user can then change the configuration or the state. The
    node-local networks and volumes of other nodes are examples of state that the daemon
    does not hold.

.. principle:: The daemon manages only what it creates
    :id: PRIN-OWNS-ONLY-ITS-OWN

    The daemon manages only what it creates. It does not remove or change what it did
    not create. A change in the position of the daemon's own state relative to state
    that others add does not change what others created. An example of that position is
    the order of rules in a chain that both the daemon and others use.
    :need:`PRIN-STABLE` says when that position is promised.

.. principle:: The daemon leaves nothing behind
    :id: PRIN-NO-LEAKS
    :refines: PRIN-OWNS-ONLY-ITS-OWN

    What the daemon creates for an object that it manages does not outlive that object.
    Examples of such an object are a network, an endpoint, a container, a sandbox, a
    service, a volume and an image. Examples of what the daemon creates for such an
    object are network namespaces, interfaces, firewall rules, kernel state for
    encryption, mounts and the daemon's records of the object. After the daemon restarts
    following a crash, or after an upgrade, nothing that the earlier daemon created
    still exists unless the daemon still uses it for an object that exists. An operation
    on the object that fails leaves nothing of what the operation created.

.. principle:: A node-local object is a resource of its node
    :id: PRIN-NODE-LOCAL

    A node-local object (:ref:`readme-terms-and-outcomes` in :doc:`README`) is a
    resource of the node that has it. On that node, whether something uses a node-local
    object depends only on the objects that exist on that node. A Swarm object that
    names a node-local object, such as a Swarm-scoped network created with
    :api-field:`ConfigFrom`, uses the node-local object on a node only from when a task
    or a container of the node, or the node itself, uses the Swarm object until none of
    them uses the Swarm object and the node has removed what it set up for the Swarm
    object. Whether a Swarm object can use a node's local resources is for the
    orchestrator to decide, as it decides where tasks run.

.. principle:: The daemon grants no access the user did not ask for
    :id: PRIN-LEAST-ACCESS

    The daemon grants no access the user did not ask for. A request asks for the access
    that the options and objects it chooses exist to give. For example, a request that
    chooses a network that is not internal asks for egress. A request that mounts a
    volume into a container asks for access to the volume's content. A request that
    publishes a port without a host address asks for the port to be published on every
    address. A request does not ask for access that a default gives when the request
    chooses nothing in its place, such as the attachment of a container to the default
    bridge network. A request also does not ask for access that comes as a side effect
    of what the request chooses, such as the access of an internal network to services
    of the host.
