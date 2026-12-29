<!-- Code generated from src/README.rst by "make md". DO NOT EDIT. -->

# Behavior specifications

Each spec here specifies one part of the Moby daemon. A spec specifies that part only as
far as an observer outside the daemon can see that part. A spec states:

- what that part is expected to do
- which of that behavior is promised, which is only today's behavior, and which is known
  to be wrong
- the vantage point from which to observe it
- what the verdict of an expectation depends on

This document gives the model that every spec follows. The model covers the items of a
spec, how an expectation is read, and what the links between the items mean. This
document covers these documents:

* [Networking behavior specifications](network/README.md)
* [Engine API behavior specifications](api/README.md)
* [Swarm behavior specifications](swarm/README.md)
* [Behavior principles](principles.md)
* [Authoring the specs](authoring.md)
* [Contributing to the specs](contributing.md)

The documents that give the rules of the specs hold in this order where two of them
disagree: this document and the README of each subsystem, [Behavior principles](principles.md),
[Authoring the specs](authoring.md) and the authoring document of each subsystem, then [Contributing to the specs](contributing.md).

<a id="readme-who-the-specs-serve"></a>

## Who the specs serve

The specs serve two kinds of test. Functional tests serve the maintainer's story:  *"as a
Moby maintainer, catch regressions in code changes."* Acceptance tests serve the
packager's story:  *"as a packager, verify a candidate release works on every platform in
my support matrix."*

The specs do not prescribe tests. The test's author chooses which expectations a test
covers, in which combinations, how often the test samples and in which CI job the test
runs.

<a id="readme-subsystems"></a>

## Subsystems

The specs of one part of the daemon, such as its networking, are the specs of a
*subsystem*. The sources of a subsystem's specs are in a directory of their own
under `src/`, as the sources of the networking specs are in `src/network/`.

`conf.py` holds the vocabularies of the specs, such as the vantage points and the
settings of host requirements. `SUBSYSTEMS` in `conf.py` has an entry for each
subsystem, under the directory of the subsystem's sources, with the values that the
specs of the subsystem use and the subsystems that it extends.

A subsystem can extend other subsystems. Its directory is under the directory of one of
them, as the Swarm networking specs in `src/swarm/network/` extend the networking
specs and the Swarm specs. A document *belongs* to the subsystem of the longest
directory path that holds the document and that `SUBSYSTEMS` lists. The specs of a
subsystem that extends others follow the conventions of the READMEs of those subsystems
and the rules of their authoring documents, and use their vocabularies. The
*READMEs of an expectation* are the README of its subsystem, the READMEs of the
subsystems that its subsystem extends, and, on a node in a Swarm, the READMEs that the
carry-over rule ([The carry-over rule](swarm/README.md#swarm-readme-the-carry-over-rule) in [Swarm behavior specifications](swarm/README.md)) adds.

The README of a subsystem gives the conventions of the specs of the subsystem and of the
subsystems that extend it. It states each of these that its specs need:

- its documents, the spec of each document, and the scope of each document
- the vantage points that its specs use besides those of this document
  ([Vantage points](#readme-vantage-points))
- the implementation settings and the behavior settings that
  [Daemon settings and environment](#readme-daemon-settings) says it lists, and the optional host services of its
  specs ([The baseline](#readme-baseline))
- the cases that its expectations do not cover unless an expectation names the case,
  such as a daemon in rootless mode ([Limits](#readme-limits)), and the domains of the
  values that its specs name ([Values, options and objects](#readme-values-options-and-objects))
- the sections whose expectations are about state that the previous daemon of a start
  left on the node ([Releases](#readme-releases))
- the timing of the effects that are not complete when their request responds, where its
  convergence ceilings are, and when the timing of each ceiling starts
  ([Convergence ceilings](#readme-convergence-ceilings))
- the conditions under which its expectations hold on a node that is a system container
  ([The baseline](#readme-baseline))
- the settings that its host requirements use, the tags of its host requirements, and
  the other documents that the host requirements of each of its specs cover
  ([Host requirements](#readme-host-requirements))
- each term of its specs whose definition [Terms](authoring.md#authoring-terms) in [Authoring the specs](authoring.md)
  places in the README, and the words that it reserves for its terms
  ([Terms and outcomes](#readme-terms-and-outcomes))
- for a subsystem that extends others, the objects of the subsystem to which the
  expectations of those subsystems extend, and how those expectations read for these
  objects, other than the objects that a mirror names for the expectations of the
  document that it mirrors ([The carry-over rule](swarm/README.md#swarm-readme-the-carry-over-rule) in
  [Swarm behavior specifications](swarm/README.md))
- for each event that the expectations of its specs share, from when until when a thing
  holds that an expectation says holds throughout an interval or across that event
  ([Level, edge and interval](authoring.md#authoring-level-edge-and-interval) in [Authoring the specs](authoring.md))

The authoring document of a subsystem, such as [Writing the networking specs](network/authoring.md), gives every
rule for writing the subsystem's specs that [Authoring the specs](authoring.md) does not give. Examples are
rules for its host requirements, such as the implementations of a program that its host
requirements name, and the settings that change the subsystem for a container as a
whole, such as a setting that turns it off or that hands it to the host or to another
container. A subsystem whose specs need no such rule, such as swarm/network, has no
authoring document. [Authoring the specs](authoring.md) shows the codes of the specs and areas, the
suffixes and the abbreviations of every subsystem.

<a id="readme-mirrors"></a>

### Mirrors

A document of a subsystem that extends others *mirrors* the document with the same
path in the first of those subsystems that has one, as `swarm/network/container-dns`
mirrors `network/container-dns`. A section of a mirror mirrors the section of the
mirrored document with the same path of titles. The *path of titles* of a section
is the titles of the sections that hold it, other than the title of its document, in
order, then its own title.

The *introduction* of a document or of a section is the text before the first
section or item that it holds.

On a node that the specs of a mirror's subsystem are for ([The baseline](#readme-baseline)), such
as a node in a Swarm for the Swarm specs, the introduction of a document and that of its
mirror each hold for the expectations of both documents. On such a node, the text of a
section outside its items and its subsections, and that of the section that mirrors it,
each hold for the expectations of both sections. Where such text refers to its own
document, spec or section, as "this section" does, the reference covers both documents
or both sections. For every rule of the specs, text that holds for an expectation by
this section counts as text of the expectation's own document or section.

<a id="readme-items"></a>

## Items

Each expectation, host requirement, convergence ceiling, requirement, principle and
rationale in these specs is a [Sphinx-Needs](https://sphinx-needs.readthedocs.io/)
item with an ID, such as `NET-API-CONNECT-MISSING-CREATED-LATER`. Tests and other
items cite the item by its ID.

| Type                | Directive     | What it is                                                                                                             |
|---------------------|---------------|------------------------------------------------------------------------------------------------------------------------|
| Expectation         | `expectation` | Behavior of the daemon. Its links decide its category ([Categories](#readme-categories)).                              |
| Host requirement    | `hostreq`     | Something that a node must provide for the expectations that need it to apply.                                         |
| Convergence ceiling | `ceiling`     | A bound on the time that the effects of a class of change take ([Convergence ceilings](#readme-convergence-ceilings)). |
| Requirement         | `req`         | A promise that a cited source makes.                                                                                   |
| Principle           | `principle`   | A property that the maintainers hold the daemon to across the specs.                                                   |
| Rationale           | `rationale`   | Why a change to a detector's behavior should be deliberate.                                                            |

An ID never changes once it is merged, even when its item moves to another section or
document, its title changes or its category changes.
[IDs, titles and labels](authoring.md#authoring-ids-titles-and-labels) in [Authoring the specs](authoring.md) says how IDs and titles are
formed and retired.

An item's fields hold single values or lists of names, so that they can be filtered and
checked. An item's body holds the prose.

<a id="readme-expectations"></a>

## Expectations

A spec is a series of sections. Each section has a list of expectations, the items of
the type `expectation`. An expectation has all of these:

- an ID and a title
- the vantage point from which to observe the expectation
- what its verdict depends on
- the platforms where its case occurs
- links to other items
- a body

An expectation can also have tags. Each tag names a group of expectations that the
expectation's spec defines, so that a filter can select them.

The body of an expectation gives the state that the expectation applies to, in an
*Applies to* paragraph, then the statement of the action and its outcome. The
*verdict* of an expectation is whether its statement holds in a given setup.

A verdict does not depend on a choice of the test's author, such as a send rate or a
number of attempts. An expectation states what happens to what is sent or requested.

A *case* of an expectation is one combination of the conditions that its *Applies
to* paragraph, its statement, its section and its spec let vary. Examples of such
conditions are one of the drivers that the expectation names, a platform and a daemon
setting.

A request, a lookup or traffic that an expectation sends only to observe an outcome is
not an action of the expectation.

Where a rule of the specs names an expectation that states a start, a stop, a kill or a
restart of the daemon, that start, stop, kill or restart can be in the expectation's
*Applies to* paragraph or in its statement.

The *Applies to* paragraph gives the state before the expectation's action, as changes
from the baseline ([The baseline](#readme-baseline)). Examples are objects that exist, daemon
settings, the platform, and what happened to an object before the action. An expectation
without an *Applies to* paragraph applies whenever its section does. A state that the
*Applies to* paragraph gives for one sentence, request or case of the statement, as in
"for the connect, a running container", is a state of that sentence, request or case
only. In a setup without that state, the expectation states nothing about that sentence,
request or case, or about what follows from that request, and the rest of the statement
holds.

<a id="readme-categories"></a>

### Categories

Every expectation has a category: a defect, a contract, a provisional expectation or a
detector. The expectation's own links give its category, by the first line of this table
that fits.

| Category      | What it means                                                                                             |
|---------------|-----------------------------------------------------------------------------------------------------------|
| `defect`      | It `violates` a requirement or principle: known to be wrong.                                              |
| `contract`    | It `refines` a requirement or principle: promised.                                                        |
| `provisional` | It is `provisional_on` a requirement whose own source says that it may change: promised with that caveat. |
| `detector`    | None of those: today's behavior.                                                                          |

The behavior of a *contract* is promised: a source says so, or the maintainers hold
the daemon to it ([Requirements, principles and rationales](#readme-requirements-principles-and-rationales)). That a maintainer means to change a
behavior later does not make its expectation less than a contract. Every sentence of a
contract is covered by something that the expectation refines.

A *defect* states what the daemon does today in a case where that behavior
contradicts a promise.

The behavior that a *provisional expectation* states is promised with the caveat
that the source of the requirement that the expectation is `provisional_on` states.

An expectation with none of the links `refines`, `violates` or `provisional_on` is
a *detector*. It states today's behavior so that the behavior does not change by
accident. No source promises that behavior. A detector says what it is for in one of
three ways:

- It is the `exact_form_of` another expectation: it states exactly something that the
  other expectation states more loosely. An example is the particular HTTP status of a
  refusal, where the contract promises only that the request is refused with a 4xx
  status.
- It `pins` a host requirement or another expectation whose behavior it asserts. It
  states a detail or a consequence of that behavior that the pinned expectation does not
  state.
- It links a `rationale` ([Requirements, principles and rationales](#readme-requirements-principles-and-rationales)).

An expectation that is the `exact_form_of` another expectation is the *exact
form* of that expectation.

<a id="readme-terms-and-outcomes"></a>

### Terms and outcomes

A term means what the Engine API presents as that thing. An expectation that leaves out
something that the API presents as one, such as a network that a lookup returns, names
what the expectation leaves out.

A container runs, and is a *running container*, while `GET /containers/{id}/json` reports its `State.Status` as `running`. A container
whose `State.Status` is `paused` or `restarting` does not run, also where
its `State.Running` is true. A container is *created* while that field
is `created`, and *stopped* while that field is `exited`.

A *standalone container* is a container that is not the container of a service's
task ([Terms of a Swarm](swarm/README.md#swarm-readme-terms-of-a-swarm) in [Swarm behavior specifications](swarm/README.md)).

The *Swarm objects* are the objects that the managers of a Swarm keep, such as
nodes, services and tasks. The container of a task is not a Swarm object. A
*node-local object* is an object that one node has. Examples of a node-local object
are a network of local scope and a volume of local scope.

An expectation states the outcome of an action at the same level of abstraction as the
action. The *outcome* of an Engine API request is the API's response: its status
and body. The outcome of a `docker` command is what the command prints and its exit
status.

An outcome covers only the direct response to the action. A *side effect* is not
part of the outcome. Examples of side effects are a network created or deleted, traffic
on the wire, and an entry in the daemon's log.

The *message of a response* is the error message in the response's body. A
*warning of a response* is an entry of the response's `Warnings`. An
expectation that gives a text for the message or for a warning of a response, as in
"responds 500 with `<text>`", "with a message that contains `<text>`" or "a
`Warnings` entry `<text>`", holds when the message or that entry contains
that text. Other text before or after that text in the message or the entry does not
fail the expectation.

A field of a request or of a response is *empty* when any of these holds:

- The request or the response does not have the field.
- The field is null.
- The field is an empty string, an object without members or an array without elements.
- The field is an object whose member names the API fixes, and every member of the
  object is empty.

A field that is not empty is *non-empty*. A field that is a map whose keys the user
names, such as `Labels`, `Options` or `DriverOpts`, is
non-empty when it has a key, whatever the value of the key. A request *gives a
field* when the field is non-empty in the request. A response *reports a field*
when the field is non-empty in the response.

A request *sets a field* that is not boolean when the request gives the field. A
request sets a boolean field when the field is `true` in the request. A request that
gives a boolean field as `false` gives the field and does not set it. A request is
*without a field* when the request does not set the field.

A request refers to an object by a *reference*, such as the `{id}` of the
request's path, a name or a prefix of an ID. A *request for an object* that an
expectation names, as in "`GET /networks/{id}` for that network", has a
reference that matches that object and no other object, at the first rank of
[*PRIN-AMBIGUITY-NOT-DESTRUCTIVE*](principles.md#PRIN-AMBIGUITY-NOT-DESTRUCTIVE) at which the reference matches an object. The
objects that a reference can match are those of its kind that the node that handles the
request lists, such as the networks that `GET /networks` lists, and, on a node
in a Swarm, those of its kind that a manager lists. Where the request gives a scope,
they are only those of that scope. A request whose reference matches more than one
object at that rank is a request for none of those objects. An expectation about such a
request names the objects that its reference matches.

A request is *refused* when it responds with a 4xx or 5xx status. The specs say
that a request is refused, and never that it is rejected or that it fails. A subsystem's
README can reserve the forms of the word "reject" for its own terms, one term for each
form. [Refusals](#readme-refusals) says when a request causes its refusal, and which
expectations cover a request that is refused.

Two requests *race* when each of them is sent before the other responds.

A *lookup* is a query, such as a DNS query.

A request *succeeds* when it responds with a 2xx status. A `docker` command
succeeds when it exits with status zero, and *fails* when it exits with another
status.

An object that a request deletes, such as a container that `DELETE /containers/{id}` deletes or a network that `POST /networks/prune` deletes, is
*deleted* from when that request succeeds. The specs say that such an object is
deleted, and never that it is removed. [Timing](#readme-timing) says when each effect of
that request holds, such as a list that no longer has the object.

<a id="readme-api-versions"></a>

### API versions

An expectation about an Engine API request holds at every API version that the daemon
accepts by default. These versions go from the daemon's default minimum version to the
current version. A `docker` command uses the newest API version that the CLI and
the daemon share, unless `DOCKER_API_VERSION` names another. An expectation about
the command holds at the versions at which its API form holds.

When a change applies only from a new API version, each expectation that the change
makes false holds at the older versions and names those versions. This holds whatever
the category of the expectation. A new expectation states the behavior from the new
version.

<a id="readme-baseline"></a>

### The baseline

An expectation holds on a node in the baseline state of the node. For a daemon installed
from a package or an installer, the *baseline* is all of these:

- a clean install of a supported OS
- a fresh install of the package
- the setup that the product's installation documentation prescribes

The package and the installation documentation are part of the system under test. Each
daemon setting that neither the package nor that documentation sets is at its default.
For a daemon that is not installed from a package, such as one built in CI, the baseline
is a host of a platform in the expectation's `platforms`, and
[Hosts on which an expectation applies](#readme-hosts-on-which-an-expectation-applies) says which of these hosts the
expectation applies on. The daemon's settings are at their defaults, and the host has no
other configuration.

In the baseline, the daemon is not in a Swarm. The specs of the subsystems outside
`src/swarm/` are for such a daemon. The Swarm specs, under `src/swarm/`, are for a
node in a Swarm. [Swarm behavior specifications](swarm/README.md) says how the other specs hold on a node in a Swarm.

From when a `DELETE /nodes/{id}` request succeeds for the node whose ID
`GET /info` on a daemon last reported as `Swarm.NodeID` before the
request, until the `Swarm.LocalNodeState` that `GET /info` on that
daemon reports is `inactive`, no expectation states anything about that daemon, its
node, the node's containers, or traffic to or from the node. This holds whether or not
that daemon runs when the request succeeds, and also where that daemon stops or starts
in that time.

A Linux node can be a system container. A *system container* is a container that
boots the platform's own init system and userland, with the daemon's package installed,
on the platform's kernel. Examples are a systemd-nspawn machine and a privileged
container that runs systemd. The expectations of a subsystem hold on such a node as they
hold on a host, under the conditions that the READMEs of each expectation state for a
node that is a system container.

An *optional host service* is a service of the host that the daemon detects and
works with when the service runs. The baseline can lack an optional host service. An
expectation that names neither the service nor its absence holds whether or not the
service runs. Where an optional host service runs, it has the configuration that the OS
installs for the service and, for a daemon installed from a package, the configuration
that the package installs and the setup that the product's installation documentation
prescribes.

<a id="readme-daemon-settings"></a>

### Daemon settings and environment

An expectation names a daemon setting by its `daemon.json` key, such as
`firewall-backend`, `iptables` or
`storage-driver`. The matching **dockerd** flag, such as
`--firewall-backend`, sets the same setting. An expectation holds
whichever of the two sets the setting. A flag that an expectation names, such as
`--dns` or `--log-driver`, is a flag of a `docker` command,
unless the expectation says that **dockerd** is started with or without the flag,
or names the flag as a flag of **dockerd**.

An expectation holds for a daemon whose environment sets no variable that changes the
daemon's behavior. Examples of such variables are `DOCKER_DRIVER`, which picks the
storage driver, and `DOCKER_IGNORE_BR_NETFILTER_ERROR`. For a daemon installed from
a package, the environment is the one that the package's service definition sets, such
as a systemd unit or the Windows service.

A daemon setting is an implementation setting or a behavior setting. An
*implementation setting* picks which implementation carries out behavior that the
specs state once. Examples are the firewall backend of the networking specs and the
storage driver. Every other daemon setting is a *behavior setting*. The
implementation settings of the specs of every subsystem are these:

| Setting    | What it changes                          |
|------------|------------------------------------------|
| `rootless` | Whether the daemon runs in rootless mode |

A daemon setting is in the scope of the specs of a subsystem whether or not the setting
belongs to another part of the daemon. This document lists these behavior settings for
the specs of every subsystem, because the readings that this document defines depend on
them:

| Setting        | What it changes                                             |
|----------------|-------------------------------------------------------------|
| `live-restore` | Whether containers keep running while the daemon is stopped |
| `log-format`   | The format of the entries of the daemon log                 |
| `log-level`    | The lowest level of the entries of the daemon log           |
| `raw-logs`     | The form of the entries of the daemon log                   |

The README of each subsystem lists each implementation setting that picks which
implementation carries out behavior that the subsystem's specs state. It also lists each
behavior setting at a value of which the daemon behaves otherwise than an expectation
states, where that README is one of the READMEs of the expectation, whether or not the
specs cover the setting yet. A *listed behavior setting* is one that this document
or a README of the expectation lists. An expectation holds with each listed behavior
setting as the baseline leaves the setting.

The specs of a subsystem are not complete until expectations cover the values other than
the default of each listed behavior setting.

An expectation holds at every value of each daemon setting that is not a listed behavior
setting and of which the expectation names no value, in the same category. These values
include the values that a later release adds. Where the daemon behaves otherwise at a
value of an implementation setting, that value can be the case of an expectation that
names the value, in place of a listing of the setting among the behavior settings.

The *cluster settings* are the fields of a `POST /swarm/init` request other
than `ListenAddr`, `AdvertiseAddr`, `DataPathAddr`,
`Availability`, `ForceNewCluster` and `Spec`. The
fields of the Swarm's `Spec`, which `POST /swarm/init` and
`POST /swarm/update` set, are cluster settings too.
[Cluster settings](swarm/README.md#swarm-readme-cluster-settings) in [Swarm behavior specifications](swarm/README.md) says how the rules of this
section hold for them.

<a id="readme-scope"></a>

### Scope of an expectation

An expectation holds in every case that its own text, its section, its spec, the rules
of this document and the conventions of the READMEs of the expectation leave to the
expectation. [How the scope rules combine](#readme-how-the-scope-rules-combine) says which of these rules decides
a case that more than one of them is about.

<a id="readme-limits"></a>

#### Limits

A limit that a subsystem's README states leaves cases out of the scope of the
expectations and requirements that the limit is about, among those that follow the
conventions of that README. A limit that a document or a section states does so only
among the expectations and requirements of that document or section
([Mirrors](#readme-mirrors)). A limit is about an expectation when a sentence of the
expectation is about what the limit names. A limit is about a requirement only when the
limit names requirements and a sentence of the requirement is about what the limit
names. A statement that holds for each of several objects, such as each address of the
node, has a case for each of those objects. A limit that leaves out the case of one of
those objects, such as an IPv6 link-local address of the node, leaves out only the cases
of that object. A limit does not leave out a case that the expectation or requirement
names, such as the case of a request that sets a field that the limit names.

A condition that a limit states on each member, or on all members, of a set holds only
where the set has a member, unless the limit says otherwise, as in "the endpoints ...
that have that name, if any, are all on one network".

The section of limits of a README names each other section that states a limit in the
documents that the README covers ([Limits](authoring.md#authoring-limits) in [Authoring the specs](authoring.md)). For its
section of limits, a subsystem's README covers the documents of the subsystem, and this
document covers itself and the other documents at the top of `src/`, which belong to
no subsystem.

The introduction of [Expectations](#readme-expectations), [Terms and outcomes](#readme-terms-and-outcomes), [API versions](#readme-api-versions), [The baseline](#readme-baseline), [Daemon settings and environment](#readme-daemon-settings), the rest of [Scope of an expectation](#readme-scope), [Releases](#readme-releases), [Testing facilities](#readme-testing-facilities), [Daemon restarts](#readme-daemon-restarts), [Depends on](#readme-depends-on), [Platforms](#readme-platforms), [Hosts on which an expectation applies](#readme-hosts-on-which-an-expectation-applies) and [Requirements](#readme-requirements) give further limits.

A spec can end with a section *Deliberately not asserted*. Its list names behavior that
no expectation of the spec asserts. That list does not limit the scope of an
expectation.

The scope paragraph at the start of a spec document
([The scope directive](authoring.md#authoring-the-scope-directive) in [Authoring the specs](authoring.md)), and its note that the
document is not yet complete, do not limit the scope of an expectation.

<a id="readme-defects"></a>

#### Defects

A defect ([Categories](#readme-categories)) limits the scope of an expectation in
each of these ways:

- The defect narrows the expectation with a `narrows` link: the expectation does not
  cover the case that the defect states, at the moments that
  [How the scope rules combine](#readme-how-the-scope-rules-combine) gives.
- The defect says that the state in the expectation's *Applies to* paragraph, or a state
  that the expectation's action needs, cannot be brought about in a case. The
  expectation does not cover that case.

<a id="readme-values-options-and-objects"></a>

#### Values, options and objects

The words of an expectation or of a requirement ([Requirements](#readme-requirements)) do not
cover a value outside the domain of what they name. The parts of an expectation about a
value below −2³¹ or from 2³¹ up hold for a daemon built for a 64-bit architecture.

An expectation holds whatever options each object that it involves has, whether the
expectation names the object or not. Examples of such objects are a network, a volume
and the log configuration of a container. These options include the options that a later
release adds. A new option that changes what an expectation states is named by the spec,
as the documentation for users must name the option.

An expectation that is scoped by a property of a driver, such as a network driver that
adds an interface to the container or a storage driver that supports quotas, covers only
the built-in drivers that the expectations about that property list. Such an expectation
covers no driver that a plugin provides. A class of drivers that a README defines by
naming its drivers, such as the node-local drivers of the networking specs, is not such
a property: an expectation scoped by the class covers each driver that the definition
names, a driver of a plugin included.

<a id="readme-refusals"></a>

#### Refusals

A request *causes its refusal* when the refusal comes from a field or option of the
request, or from a state of an object that the request names directly or through the
container that the request names. The state of the node that handles the request is not
the state of an object that the request names. Examples of that state are whether the
node is available, its plugins, its local networks and its storage driver.

An expectation about a request does not cover a request that an expectation other than a
defect refuses, where the request causes that refusal by a field, an option or a state
that the expectation does not name. An expectation about a request also does not cover a
request that an expectation other than a defect refuses because of the state of an
object that the request does not name, where the expectation about the request names
neither that object nor that state. An example of such an object is a network that
already has the name that a create request gives. Which refusal a request with several
such fields or states gets is not stated unless an expectation names that combination.

<a id="readme-how-the-scope-rules-combine"></a>

#### How the scope rules combine

The rules come from these places, from the widest to the narrowest:

- the rules of this document
- the READMEs of the expectation, the README of each subsystem before the README of a
  subsystem that extends it, as [Networking behavior specifications](network/README.md), then [Swarm behavior specifications](swarm/README.md), then
  [Swarm networking behavior specifications](swarm/network/README.md) for an expectation of the networking specs on a node in a
  Swarm
- the expectation's spec, document and section ([Mirrors](#readme-mirrors))
- the expectation's *Applies to* paragraph and its statement
- a defect that narrows the expectation, and an expectation that refuses the request
  ([Refusals](#readme-refusals))

Of two of those READMEs, the one that comes first in that order is the *wider*. A
default of a wider rule, such as the moment at which an expectation about a daemon start
holds, holds unless a narrower rule says otherwise.

Each part of a rule is of one of these kinds, by what the part says, whatever section
holds the rule:

- A *case limit* says that the expectation does not cover a case, holds or covers
  only in other cases, or states nothing about a case.
- A *moment limit* says that the expectation holds while a condition holds.
- A *timing rule* says that the expectation states nothing, or nothing about a node
  or an effect, until a moment.
- A *widening* says that the expectation also holds in a case, or holds whatever
  the value of a condition.
- A definition says what a term means. It is of none of the other kinds.

An expectation other than a defect that refuses the request is a case limit
([Refusals](#readme-refusals)). A defect that narrows the expectation is a case limit when the
defect states an action. Otherwise it is a moment limit, whose condition is that the
state that the defect applies to does not hold.

Only the *Applies to* paragraph and the statement of the expectation, and a widening,
name a case or a moment back. Such a rule *names back* a case that another rule
leaves out, where the other rule is not narrower than it, when its words state a
condition that, by the definitions of the specs, holds only in cases that the other rule
leaves out. Such a rule names back a moment in the same way. An example is an *Applies
to* paragraph that names a daemon with `live-restore` true. The rule of
[Daemon settings and environment](#readme-daemon-settings) that an expectation holds with each listed behavior
setting as the baseline leaves the setting does not leave out that case. Another example
is an *Applies to* paragraph that names a container on only `internal` networks. By
the definition of external access ([Networks and interfaces](network/README.md#network-readme-networks-and-interfaces) in
[Networking behavior specifications](network/README.md)), such a container has none, so the limit of
[Limits](network/README.md#network-readme-limits) in [Networking behavior specifications](network/README.md) that leaves out a container
without external access does not leave out that case. A widening that extends the
expectation to a class of objects, such as the containers of tasks or overlay networks,
does not name back the cases of that class that a wider rule leaves out.

These steps decide, in this order, whether the expectation states something about a
case, and at which moments:

1. **Add the cases.** The cases of the expectation are those that
   [Expectations](#readme-expectations) defines. On a node in a Swarm, the carry-over rule
   ([The carry-over rule](swarm/README.md#swarm-readme-the-carry-over-rule) in [Swarm behavior specifications](swarm/README.md)) adds the cases on
   that node. A Swarm README or a mirror that extends the expectation to a Swarm object
   adds the cases of that object. A rule that says that the expectation holds with one
   object in place of another adds the cases of the expectation as its text reads with
   that object in place of the other. No other rule adds a case.
2. **Leave cases out.** A case of step 1 is out of the scope of the expectation when a
   case limit from one of the places above leaves the case out and no rule names the
   case back. In a case that is out of the scope, the expectation states nothing, in
   each of its sentences.
3. **Leave moments out.** In each case that step 2 leaves in the scope, a moment limit
   from one of those places leaves out the moments at which its condition does not hold,
   other than the moments that a rule names back. At a moment that is left out, the
   expectation states nothing, in each of its sentences.
4. **Time the rest.** At the other moments, the timing rules decide when each sentence
   of the expectation holds. These are the timing rules of [Timing](#readme-timing) and
   every other timing rule from those places. A timing rule that says that the
   expectation states nothing, or nothing about a node or an effect, until a moment
   decides first: before that moment, the expectation states nothing about it. After
   that moment, each sentence holds as [Timing](#readme-timing) and
   [Convergence ceilings](#readme-convergence-ceilings) say. A timing rule adds no case, puts back no case
   and leaves no case out.

For a requirement that a limit is about, the rules that leave cases out are the limits
and the requirement's own text.

<a id="readme-properties-of-a-distribution"></a>

### Properties of a distribution

An expectation can state a property of a distribution. Examples are the limit of the
share of flows ([Traffic](network/README.md#network-readme-traffic) in [Networking behavior specifications](network/README.md)) that reach each
task as the number of flows grows, and how often each of two outcomes comes from
repeated requests that race and that create one object. No finite run decides such a
property. A test of it samples the distribution and applies a statistical test, with a
sample size and a confidence that the test's author chooses. A sample that the
statistical test rejects at that confidence fails the test.

An expectation that says that repeated attempts of a request give two outcomes states a
property of a distribution: each of the two outcomes has a share of the attempts that is
above zero. A test of such an expectation also chooses a share S that is above zero. The
test fails when its statistical test rejects, at that confidence, that each of the two
outcomes has a share of at least S.

<a id="readme-releases"></a>

### Releases

The release under test is *N*. The *previous release*, *N−1*, is each of two
releases: the previous patch release of *N*, and the latest patch release of the
previous minor release line. An expectation about *N−1* holds for each of them. A build
from a release branch counts as the next patch release of that branch. A build from the
main branch, such as a pull request, counts as the next minor release. For such a build,
*N−1* is the latest patch release of the latest minor release line. For an x.y.0
release, the two releases are the same.

An expectation about *N−1* holds whether *N−1* runs from its package or from its
released binaries. An expectation about a daemon of *N* that starts on a node where a
daemon of *N−1* ran holds whichever way the daemon of *N* replaced the daemon of *N−1*:
by a package upgrade, or by a replacement of the daemon's binaries, such as with
binaries that CI builds. The *previous daemon* of a start of the daemon is the
daemon that ran on the node before that start. An expectation that states a start of the
daemon holds only where the previous daemon of that start, if the node had one, was of
*N*. A README can name sections whose expectations are about state that the previous
daemon of a start left on the node. An expectation of such a section holds where that
previous daemon was of *N*, and where it was of *N−1*. In the case where it was of
*N−1*, the expectation is an expectation about *N−1*.

An expectation about *N−1* asserts the behavior of *N*. When a known bug in an *N−1*
release breaks such an expectation, the expectation does not cover the combination that
the bug breaks, until *N−1* is a release without the bug. A bug is *known* when *N*
has its fix and that *N−1* release does not have the fix.

<a id="readme-timing"></a>

### Timing

<a id="readme-effects-and-responses"></a>

#### Effects and responses

A request that a node's daemon carries out itself takes effect on that node once the
request responds. An effect that the daemon carries out later is not complete when its
request responds. Examples are a restart by a restart policy and the delivery of a log
entry to a remote receiver. An effect that depends on state from other nodes, such as
the other nodes in a Swarm, is also not complete when its request responds. A
convergence ceiling, or a README of the expectation, times an effect that is not
complete when its request responds.

A request that is refused has no effect to wait for. An expectation about what a refused
request leaves unchanged holds once the request responds.

An expectation about what holds after the daemon starts holds once the daemon's API
responds. An expectation about a daemon that does not start holds when the daemon's
process exits.

An expectation that says that a request responds after a number of seconds, or that the
daemon waits that long before it responds, holds when the response comes no earlier than
that many seconds after the request is sent, and no more than 5 seconds after that
earliest moment. An expectation that says that a request responds at once holds when the
response comes no more than 5 seconds after the request is sent. For the time that a
response takes, a lookup is a request, and its answer is its response. An expectation
that states the answer to a lookup, and that does not say how long the lookup takes to
get its answer, also states that the answer comes at once. A convergence ceiling that
the expectation links times the effects that the answer shows, and not how long one
lookup takes to get its answer.

<a id="readme-testing-facilities"></a>

#### Testing facilities

A run does not decide an expectation's verdict when, in that run, a testing facility of
the daemon changes a duration of any of these kinds:

- a duration that the expectation states
- a duration that a ceiling that the expectation links states
- a duration that a README of the expectation states

An example of a testing facility of the daemon is a timer override.

<a id="readme-the-start-of-an-expectation"></a>

#### The start of an expectation

The *start of an expectation* is the moment when both of these hold:

- Every sentence of the expectation that says that something happens holds.
- Every sentence that says that something happens, and that is not about the outcome of
  an action, holds in each other expectation whose state holds at the same time.

A sentence that states an effect that a convergence ceiling bounds does not delay the
start. Where no sentence delays the start, the start of the expectation is the moment
when the state of the expectation exists. The *state of an expectation* is the
state in its *Applies to* paragraph, or, for an expectation without that paragraph, the
state of its section.

A sentence of an expectation that names its own interval, such as "while the container
runs", holds throughout that interval. A sentence of an expectation that names no
interval of its own, that says that something does not happen, and that is not about the
outcome of an action of the expectation, holds at every moment from the start of the
expectation until a later change. A *later change* is a change to the objects that
the expectation is about after the start of the expectation. For an expectation that
links a ceiling, a later change is instead a change to those objects after the change
from which the ceiling is timed, also one that comes before the ceiling has passed
([Convergence ceilings](#readme-convergence-ceilings)).

<a id="readme-convergence-ceilings"></a>

#### Convergence ceilings

A *convergence ceiling* is an item that gives the longest time within which the
effects of a class of change hold after the change. An expectation links with `within`
each ceiling that bounds an effect that it states, and each ceiling that its body names.
A ceiling is timed from the change that the expectation is about, and is the ceiling of
that change's class. An expectation that states a property of each object of a kind,
such as each address that a network allocates, is about each change that makes such an
object. For each object, the ceiling is timed from the change that made that object.

An expectation that links a ceiling states what holds once the ceilings that it links
have passed. From then on, each sentence of its statement that names no interval of its
own holds at every moment until a later change
([The start of an expectation](#readme-the-start-of-an-expectation)), whether the sentence says that something
happens or that something does not happen. Before a ceiling has passed, the expectation
states nothing about the effects that the ceiling bounds.

Some expectations send a request that succeeds only once an earlier effect in the
expectation holds. Such an expectation holds when one attempt at the request, before the
ceiling of that effect has passed, gets the expected response. An attempt counts only
when no earlier attempt of the same request changed how the daemon handles the request.

A ceiling bounds only an effect that converges. No ceiling bounds the state in the
*Applies to* paragraph, whatever change produced that state.

A body can use a ceiling as a length of time. An example in an *Applies to* paragraph is
a task that has been running for longer than a ceiling. An example in a statement is a
name that does not stop resolving for longer than a ceiling. A ceiling that the body
uses as a length does not delay the verdict. In the *Applies to* paragraph, that time
has passed before the action. In the statement, the statement holds by that length over
the interval that the statement states.

<a id="readme-daemon-restarts"></a>

### Daemon restarts

For an expectation that states a start of the daemon, [Releases](#readme-releases) says which
previous daemon it covers, and [Effects and responses](#readme-effects-and-responses) says from when what
holds after the start holds.

On a Linux node, *the daemon is stopped* when its process gets `SIGTERM`,
and *killed* when its process gets `SIGKILL`. On a Windows node, the daemon
is stopped when the Service Control Manager sends the stop control to the daemon's
service, and killed when its process is ended by `TerminateProcess`. An expectation
that states a stop or a kill of the daemon stops or kills the daemon's process only. It
sends no signal or control to another process that the daemon started, and ends no such
process. Examples of such a process are a process of the userland proxy of the
networking specs, the shim of a container and a process of a container. What the daemon,
its service manager or the operating system then does to those processes is part of the
behavior that the expectation states.

On a Linux node, an expectation that states a stop or a kill of the daemon, also as a
part of a restart of the daemon, covers only a daemon whose process is not the first
process of its PID namespace. On a Windows node, such an expectation covers only a
daemon that runs as a Windows service.

A restart of the daemon in an expectation keeps every daemon setting. A restart that
changes a setting is the case of the expectations that name the change.

Across a restart of the daemon, an object that the restarted daemon creates is another
object than any object that existed on the node when the daemon stopped or was killed,
also where the restarted daemon creates it for the same network, container or volume,
and under the same name or path.

<a id="readme-the-daemon-log"></a>

### The daemon log

The *daemon log* is everything that the daemon process writes to its standard
output and standard error, as a service manager such as systemd collects it. For a
daemon on Windows that runs as a Windows service, the daemon log is instead the entries
that the daemon writes to the Windows event log under the name of its service. For a
daemon that does not start, the daemon log includes an error that the daemon prints
before its logging is set up. Such an error has no log level. In the specs, "the log"
alone means the daemon log. The log of a container is always "the container's log".

An entry of the daemon log *reports a failure* when all of these hold:

- The entry is about that failure, not about another event of the same object.
- The entry contains the name or ID of an object that the failure is about, the name of
  a driver, a plugin or a daemon setting that the failure is about, or the address of a
  node, an endpoint or a remote receiver that the failure is about. Examples of such
  objects are a network, a volume, an image, a service, a task and a container.
- The entry is at the warning level or above, or it is an error that the daemon prints
  before its logging is set up.

The *message of an entry* is the text of the entry other than its time, its level
and its fields, such as the error or the ID of a task that a field holds. In the
daemon's default log format, the message is the value of `msg`. In an entry of the
Windows event log, the message is the entry's first string, and the entry's second
string holds its fields. An entry of the Windows event log is at the warning level or
above when its type is warning or error. An expectation that says that the message of an
entry is a text holds when the message is that text and no other text.

A contract about the daemon log refers to the entry with the text that the exact form of
the contract gives. A contract about the daemon log without an exact form of its own,
such as a contract about a failure that repeats or clears, refers to the entries that
the exact form of the contract about the same failure in its section gives.

The *window* of a sentence about the daemon log starts at the last action or change
that the expectation states before that sentence. If the expectation states no action or
change before that sentence, the window starts when the daemon started. A sentence about
the daemon log that names the action at which its window starts, as in "after each of
these requests is sent", has a window that starts at that action instead. Such a
sentence holds for each action that it names.

An *entry that an expectation describes* is an entry that reports the failure that
the expectation names. An error in the daemon log, as in "the log has an error" or "the
node logs an error", is such an entry. The word "error" names no level there. A level
that the expectation names for the entry, as in "an entry at the error level", replaces
the condition on the level. A scope, a message or an exact text that the expectation
names for the entry replaces the conditions on what the entry is about and what it
names. An expectation that says that the log has an entry or an error, or that the log
reports a failure, holds when an entry that the expectation describes appears after the
start of the window. An expectation that says that the log has no such entry, that the
log does not report something, or that only another log reports it, holds when no entry
that the expectation describes appears after the start of the window.

<a id="readme-vantage-points"></a>

### Vantage points

A black-box expectation means something only from a stated vantage point. Some
expectations hold from one vantage point and not from another. Every expectation states
its vantage point in `observed_from`. The specs of every subsystem can use these
vantage points:

| Code       | Vantage point                                                                                                     |
|------------|-------------------------------------------------------------------------------------------------------------------|
| `ctr`      | Inside a standalone container. A spec can narrow which container, such as by the networks that it is attached to. |
| `node`     | The host of a node running the daemon                                                                             |
| `api:solo` | Engine API / CLI against a daemon that is not in a Swarm                                                          |
| `api`      | Engine API / CLI against any daemon                                                                               |
| `log`      | The daemon log on a node. For some failures, it is the only channel that reports them.                            |

`observed_from` lists one or more vantage points, separated by commas or by "or". Each
part of the expectation's statement holds from every listed vantage point that can
observe it. `a → b` names two vantage points: what `a` sends is observed at `b`.
"or" joins the vantage points on one side of an arrow, as in `a or b → c`. Words after
the last vantage point of a side narrow every vantage point on that side of the arrow.
These words say where each such vantage point is or what each such vantage point
observes. A space separates these words from the last vantage point. These words are in
parentheses, or start with one of these prepositions: on, in, at, with, behind, between, inside or outside, as
in `a on two nodes`.

The field `vantage` holds every vantage point that `observed_from` names
([The build](authoring.md#authoring-the-build) in [Authoring the specs](authoring.md)).

<a id="readme-depends-on"></a>

### Depends on

An expectation names, in `depends_on`, the facilities that its verdict depends on, or
`none`. An expectation names `os-linux` or `os-windows` only for a platform in its
`platforms`. An expectation that names `none` names nothing else.
[Depends on and platforms](authoring.md#authoring-depends-on-and-platforms) in [Authoring the specs](authoring.md) says how to choose the
values.

| Value        | Facility                                                                | What varies                                                                                                                                                                       |
|--------------|-------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `none`       | Nothing outside the daemon build                                        | The verdict does not differ between OS releases that run the same daemon build.                                                                                                   |
| `os-linux`   | What a Linux distribution supplies: the kernel and first-party userland | The kernel's features, the programs and services that the distribution ships, and their defaults, such as sysctl values. Which features each release offers, and how they behave. |
| `os-windows` | What Windows supplies                                                   | The services and features of Windows, such as the Host Networking Service. Which features each release offers, and how they behave.                                               |
| `cli`        | The `docker` CLI a packager ships with the daemon                       | Its version, how it turns commands and flags into API requests, and how it prints the responses.                                                                                  |

What a value means for an expectation's scope:

> An expectation that names a facility holds on every OS release in a packager's
> support matrix that runs a platform in its `platforms`, whatever its category,
> with the facility that the OS release supplies. Its verdict can differ from one OS
> release to another.

<a id="readme-platforms"></a>

### Platforms

An expectation's `platforms` lists the platforms where its cases occur. The
expectation holds on the nodes of those platforms. The platform is that of the node
whose behavior the expectation states. An expectation that involves more than one node
holds for each combination of the nodes' platforms in which the node whose behavior the
expectation states runs a platform that the expectation's `platforms` lists. For
example, an expectation about traffic between two nodes that lists both platforms holds
from Linux to Linux, from Linux to Windows, from Windows to Linux and from Windows to
Windows. [Depends on and platforms](authoring.md#authoring-depends-on-and-platforms) in [Authoring the specs](authoring.md) says how a spec
states a behavior that differs between platforms.

| Value     | Platform      |
|-----------|---------------|
| `linux`   | Linux nodes   |
| `windows` | Windows nodes |

<a id="readme-host-requirements"></a>

## Host requirements

A spec can list host requirements in a section of that name. The lists give the minimum
that a node must provide.

A host *meets* a host requirement when it provides everything that the requirement
names, and *lacks* the requirement otherwise. For a node that is a system
container, the host is the node. A host *provides* a facility when the host's
daemon can use the facility. The host's daemon can use a kernel facility when the kernel
has it built in, when its module is loaded, or when a program on the host, such as
**modprobe**, can load its module. A host lacks a kernel facility that is a
module that no program on the host can load, also where the kernel that the host runs on
has that module. A host also lacks a facility that a policy of the host, such as a Linux
security module policy, denies to the host's daemon.

A requirement whose facility is traffic between nodes, such as traffic that each node's
firewall passes, names the nodes between which that traffic passes, such as every node
in a Swarm. A node whose daemon does not run is not one of those nodes, and neither is a
node of a platform that the requirement's `platforms` does not list. A host meets such
a requirement only when each of those nodes, and the network between them, provide the
facility. Where one of those nodes, or the network between two of them, lacks the
facility, each of those nodes lacks the requirement.

The lists name every facility that the daemon needs, including those that every
general-purpose distribution provides. The daemon also runs on embedded systems, whose
kernels can lack those facilities. On each platform that a package supports, the package
and its installation documentation meet the requirements that the baseline settings
need.

<a id="readme-the-fields-of-a-host-requirement"></a>

### The fields of a host requirement

A host requirement is of one of these kinds:

| Kind      | Meaning                                                                                                                                                                                                                                        |
|-----------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `os`      | A facility of the operating system that the daemon uses: a feature of the Linux kernel, such as overlayfs or VXLAN devices, or a service of Windows, such as the Host Networking Service.                                                      |
| `program` | A command that the daemon runs, such as `nft`, or `ps` for the processes of a container, and the arguments that it must accept. The kernel options that the command needs to carry out those arguments are host requirements of the kind `os`. |
| `config`  | State of the host that the daemon relies on and does not set, such as a sysctl that must have a given value, a file system that must be mounted, or traffic that the host's firewall must accept.                                              |

The `kernel_options` of a host requirement are the options of the mainline Linux
kernel that provide the host requirement, without their `CONFIG_` prefix. Such
an option can provide the facility as a module or built in. A version that the body of
the host requirement gives next to an option says from which mainline Linux release the
option applies. After "Before", the version says until which release the option applies.
A kernel that has the facility from a backport meets the requirement, unless a spec says
that the daemon checks the kernel version. A Windows build that the body of a host
requirement of Windows gives is the earliest build that provides the host requirement.

The `when` of a host requirement names the settings under which the daemon needs the
requirement. A setting can be a state of the node that a subsystem's README lists among
the settings of its host requirements, such as the node being in a Swarm. A requirement
*applies on a host* when, and only when, the host runs a platform that the
requirement's `platforms` lists and every setting in the requirement's `when` holds
there.

A *tag of a host requirement* names the feature that needs the requirement.

A host requirement has no category and no verdict. Its body can say what the daemon does
on a host without the facility, such as an error in the log. No observation fails such a
sentence of a host requirement.

<a id="readme-hosts-on-which-an-expectation-applies"></a>

### Hosts on which an expectation applies

The host requirements of a spec cover the documents of the spec and the documents that
mirror them ([Mirrors](#readme-mirrors)). The README of a subsystem names the other documents
that the host requirements of each of its specs cover, or that a single host requirement
of a spec covers.

An expectation applies only on a host that meets each requirement that the expectation
needs and that applies on the host. The requirements that an expectation *needs*
are the requirements that the expectation links with `requires`. On a host that lacks
a requirement that the expectation needs and that applies on the host, the expectation
states nothing, also about its cases that do not need the requirement.
[Which requirements an expectation links](authoring.md#authoring-which-requirements-an-expectation-links) in [Authoring the specs](authoring.md) says which
requirements an expectation links.

For an expectation, a host lacks a facility when it lacks the facility at any moment
from the last start of the host's daemon until the last observation of the expectation.

An expectation whose *Applies to* names a host that lacks a requirement or a facility
covers only a host that lacks the requirement or the facility at every moment from
before the last start of the host's daemon until the last observation of the
expectation.

The requirement shows the expectations that need it under *Required by*.

<a id="readme-requirements-principles-and-rationales"></a>

## Requirements, principles and rationales

The expectations rest on three types of item. Requirements and principles say why a
behavior is promised. Rationales say why a change to a behavior should be deliberate.

<a id="readme-requirements"></a>

### Requirements

The `source_kind` of a requirement says which kind of source the requirement cites:

| Kind         | Source                                                                                                                                                                                                       |
|--------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `docs`       | The current documentation, its release notes included                                                                                                                                                        |
| `api`        | The Engine API reference, `api/openapi.yaml`                                                                                                                                                                 |
| `issue`      | An issue or pull request in which the maintainers agreed that a behavior must hold: a maintainer's comment, a merged change's commit message or code comment, or a maintainer's triage of the issue as valid |
| `observable` | Behavior that users rely on without a document, because a change would break deployments that a reasonable user could build. The requirement names who relies on it and how                                  |

A reader reads a requirement one clause at a time. Each clause covers only what the
requirement's sources promise, read by their plain meaning, however general the clause's
wording is.

Reliance is a source. When the reason to keep a behavior is that users rely on the
behavior, the specs have an `observable` requirement that names who relies on the
behavior and how. When that reason holds, the expectations about that behavior refine or
violate that requirement. Users *rely on a behavior* when the behavior passes the
reliance test. A behavior passes the *reliance test* when a reasonable user could
have built on the behavior and a change in a minor release would break what that user
built. [Requirements](authoring.md#authoring-requirements) in [Authoring the specs](authoring.md) says how to apply the test.

A requirement can `refine` the principles that it serves. A requirement can also
`violate` a principle:

- A requirement whose own source says that the behavior may change violates
  `PRIN-STABLE`. An example is a page of the documentation that says that the options,
  behavior and implementation of a feature may all change in future releases.
- A requirement that violates any other principle is a binding promise that is known to
  conflict with that principle. The expectations of such a requirement stay contracts.
  The requirement's *Violated by* list collects what a major release should reconsider.
  An example in the networking specs is the documented default that puts each task of a
  service that has no network on the node's default network. That default grants access
  that the user did not ask for.

<a id="readme-principles"></a>

### Principles

A principle has no source. A principle `refines` only principles. [Behavior principles](principles.md)
states each principle.

<a id="readme-anchors"></a>

### Anchors

An *anchor* is a name or place in host state that a spec names for others to build
on. Examples are a chain that operators add rules to and a containerd namespace from
which other tools read the daemon's images. A spec names host state as an anchor only
where a source promises that host state, reliance included ([Requirements](#readme-requirements)).
[Requirements](authoring.md#authoring-requirements) in [Authoring the specs](authoring.md) says what the evidence for reliance on
host state is. A spec lists its anchors ([Anchors](authoring.md#authoring-anchors) in [Authoring the specs](authoring.md)).
Nothing else that the daemon creates on a host is an anchor.

### Rationales

A rationale names the change that the detectors that link it notice, and says what such
a change would disturb if it were made by accident, such as operators' tooling,
debugging, or consistency with a sibling behavior.

<a id="readme-links"></a>

## Links

The links `refines`, `violates` and `provisional_on` decide a category, and the
links `exact_form_of`, `pins` and `rationale` say what a detector is for
([Categories](#readme-categories)). The link `requires` names a host requirement
that an expectation needs ([Host requirements](#readme-host-requirements)). A reader also reads these
links:

- `narrows`: the defect contradicts the expectation in the defect's case, and limits
  the scope of the expectation ([Defects](#readme-defects)).
- `concerns`: the defect is about the case of the linked expectation and does not
  contradict the linked expectation.
- `assumes`: the expectation relies on what the linked expectation states, such as a
  list of the drivers that have a property.
- `within`: a convergence ceiling times the expectation
  ([Convergence ceilings](#readme-convergence-ceilings)).
- `cli_for`: the expectation is the `docker` command form of the linked
  expectation about an API request.

The build shows the other direction of each link. [Links](authoring.md#authoring-links) in
[Authoring the specs](authoring.md) gives the rules for writing links.

* [Networking behavior specifications](network/README.md)
  * [Traffic](network/README.md#network-readme-traffic)
  * [Networks](network/README.md#network-readme-networks)
  * [Names](network/README.md#network-readme-names)
  * [Settings and scope](network/README.md#network-readme-settings-and-scope)
  * [Timing](network/README.md#network-readme-timing)
  * [Observed from](network/README.md#network-readme-observed-from)
  * [Host requirements](network/README.md#network-readme-host-requirements)
* [Engine API behavior specifications](api/README.md)
  * [Engine API behavior of every request](api/api-common.md)
* [Swarm behavior specifications](swarm/README.md)
  * [Terms of a Swarm](swarm/README.md#swarm-readme-terms-of-a-swarm)
  * [The carry-over rule](swarm/README.md#swarm-readme-the-carry-over-rule)
  * [Daemon settings](swarm/README.md#swarm-readme-daemon-settings)
  * [Cluster settings](swarm/README.md#swarm-readme-cluster-settings)
  * [Limits in a Swarm](swarm/README.md#swarm-readme-limits-in-a-swarm)
  * [Timing](swarm/README.md#swarm-readme-timing)
  * [Observed from](swarm/README.md#swarm-readme-observed-from)
  * [Host requirements](swarm/README.md#swarm-readme-host-requirements)
* [Behavior principles](principles.md)
* [Authoring the specs](authoring.md)
  * [Expectations](authoring.md#authoring-expectations)
  * [Categories and placement](authoring.md#authoring-categories-and-placement)
  * [Depends on and platforms](authoring.md#authoring-depends-on-and-platforms)
  * [References and the build](authoring.md#authoring-references-and-the-build)
  * [Host requirements](authoring.md#authoring-host-requirements)
  * [Convergence ceilings](authoring.md#authoring-convergence-ceilings)
  * [Requirements, principles and rationales](authoring.md#authoring-requirements-principles-and-rationales)
  * [Links](authoring.md#authoring-links)
  * [IDs, titles and labels](authoring.md#authoring-ids-titles-and-labels)
* [Contributing to the specs](contributing.md)
  * [When a code change alters specified behavior](contributing.md#contributing-when-a-code-change-alters-specified-behavior)
  * [A new setting](contributing.md#contributing-a-new-setting)
  * [Adding or changing an expectation](contributing.md#contributing-adding-or-changing-an-expectation)
  * [Places that must agree](contributing.md#contributing-places-that-must-agree)
  * [Sentences and lists](contributing.md#contributing-sentences-and-lists)
  * [Reviewing a spec change](contributing.md#contributing-reviewing-a-spec-change)
  * [Outside the specs](contributing.md#contributing-outside-the-specs)
  * [Starting a spec for another subsystem](contributing.md#contributing-starting-a-spec-for-another-subsystem)
  * [The settings that the tools read](contributing.md#contributing-the-settings-that-the-tools-read)
  * [Commit messages](contributing.md#contributing-commit-messages)
