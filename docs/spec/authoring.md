<!-- Code generated from src/authoring.rst by "make md". DO NOT EDIT. -->

# Authoring the specs

This document gives the rules for writing the items of a spec. What the items mean to a
reader is in [README.rst](README.md). [README.rst](README.md) says which document
holds where two documents disagree. [Subsystems](README.md#readme-subsystems) in [README.rst](README.md) says what the authoring document of a subsystem holds. The workflow of a
change, and the rules for the sentences and lists of all the prose of the specs, are in
[contributing.rst](contributing.md) ([Sentences and lists](contributing.md#contributing-sentences-and-lists)).

<a id="authoring-expectations"></a>

## Expectations

Every sentence of a statement is *falsifiable*: the sentence says what the daemon
does, so that an observation can contradict the sentence. A statement does not say what
can or may happen, or what is not guaranteed.

An expectation does not limit its statement by what other expectations state. An example
of such a limit is "responds 200, unless an expectation states that the node refuses the
request". An expectation names the case that it leaves out, in its *Applies to*
paragraph or in its statement. An example of such a case is a state of the node that
handles the request, such as whether the node has a plugin. [Scope of an expectation](README.md#readme-scope) in
[README.rst](README.md) says what else limits an expectation.

A spec states the behavior of its own part of the daemon. Where an expectation relies on
the behavior of another part, its *Applies to* paragraph gives what that part did as
state. An example is a networking spec that relies on the scheduling of a Swarm's tasks.
Where an expectation relies on the behavior of another part, its statement gives only
what its own part does.

Expectations can rely on a party outside the daemon that follows a protocol, such as a
DNS server that keeps its answer over UDP within the size that the query advertises.
Where such a party breaks the protocol and the daemon then does something else, a limit
of the document or of the section leaves out that case. The expectations do not name
that case. The limit says what the party does. A case that the daemon handles on purpose
is not such a case, also where the party breaks a protocol. An expectation states what
the daemon does in that case. An example is an answer over UDP that is longer than 512
bytes, to a query without an EDNS0 OPT record.

An expectation in a section about a list of names, such as the options of a driver, has
the field `key`. The field `key` holds the names that the expectation is about.

<a id="authoring-register"></a>

### Register

An expectation is in the present tense, about what the daemon does now.

### *Applies to*

- The *Applies to* paragraph is a noun phrase: "A Swarm with a service that publishes a
  port in ingress mode". With three or more conditions, the noun phrase can end in a
  list of noun phrases: "A Swarm with all of these:".
- The *Applies to* paragraph never names the action of the expectation. A request, a
  command, an update or a restart that the expectation is about goes in the statement.
  An event that the expectation's own request causes goes in the statement too.
- A state that holds through the observation, such as "while X", goes in *Applies to*.
- Each state in the *Applies to* paragraph is one that every sentence of the statement
  needs, unless the paragraph names the sentence, request or case that the state is for,
  as in "for the connect, a running container" ([Expectations](README.md#readme-expectations) in
  [README.rst](README.md)). Where the sentences need different objects, the paragraph
  names the sentence, request or case of each, or each becomes an expectation of its
  own.
- An absence is attached to something that exists: "A Swarm with an ingress network,
  where no service publishes a port". An absence is not an item of its own.
- *Applies to* holds the state of the system, never a bare value. A value that the
  request supplies is stated in the request. A value that something holds is stated
  through its holder: "A daemon configured with an `mtu` of …".
- Every object that the expectation's request names has a precondition, in an
  expectation about a `docker` command too. The object that the request creates has
  none: the request is the subject.
- A trailing "this holds when X" that narrows a statement, or adds a case with another
  starting state, is a precondition. X moves to *Applies to*, or the case becomes an
  expectation of its own. A quantifier that says that a condition does not matter, such
  as "whether or not" or "for TCP and UDP", stays in the statement.

<a id="authoring-a-case-that-tells-the-outcomes-apart"></a>

### A case that tells the outcomes apart

Every statement is checked the same way: would a daemon that does the opposite, or
nothing, still pass? The case that the expectation names rules that daemon out.
Examples:

- An expectation that a request that changes state succeeds names the side effect that
  shows that the request took effect. An expectation that a request that reads state
  succeeds names what the response reports, in a case where a daemon that reports
  nothing would fail.
- An expectation that a named volume keeps its content after a container that used the
  volume exits and is deleted names a file that the container wrote to the volume.
- An expectation that the daemon leaves something unchanged, or does not do something,
  names a case in which the opposite would show. Where the baseline state cannot show
  the opposite, the case names a state that can show it, such as a device that exists
  beforehand with a value other than the default.
- An expectation that the daemon sets something to a value that the baseline state can
  already have names a case in which the thing has another value before the action.

<a id="authoring-duplicates"></a>

### Duplicates

Two expectations are *duplicates* when one of them asserts nothing that the other
does not, and the other is not the `exact_form_of` that one. The spec keeps only one
of two duplicates. An exact form that is not a duplicate states a detail of what the
other expectation states, such as the value, the mechanism or the timing.

<a id="authoring-one-expectation-for-several-cases"></a>

### One expectation for several cases

An expectation holds in each case that it names ([Scope of an expectation](README.md#readme-scope) in [README.rst](README.md)). One expectation can state a rule for several cases, naming each case, when
the cases have the same category, links, ceilings, host requirements, vantage points,
`depends_on` and platforms.

An expectation can state the behavior of each of several drivers or implementations that
the expectation names, such as which of them have a property. Such an expectation can
name each driver or implementation as a case, also where the drivers or implementations
need different host requirements or occur on different platforms. Examples are network
drivers, volume drivers, storage drivers, and the Linux and Windows container runtimes.
An expectation about every member of a class of drivers or options is such an
expectation without naming each case. Examples of such a class are every attachable
Swarm-scoped network and every storage driver that supports quotas. Such an expectation
links the host requirements of its cases by
[Which requirements an expectation links](#authoring-which-requirements-an-expectation-links).

### Requests and outcomes

- The object and the parameters come with the request, before the status: "`<request>`
  for \<object>, with \<parameter>, responds \<status>".
- A request about a container that is not running names the states that it covers, such
  as "a created or stopped container". Such a request names "a created container" alone
  only when the outcome says that the container stays created. Where the request behaves
  differently on a running container, or on a paused or a restarting container, that
  case is an expectation of its own.

<a id="authoring-level-edge-and-interval"></a>

### Level, edge and interval

- An expectation about the level of a condition states what holds while the condition
  persists. An expectation about the edge of a condition states what happens when the
  condition starts, timed from that start, and keeps the start as its "when". A contract
  about the level and a detector about the edge can both state the same observable.
- An expectation that something holds throughout an interval, or that nothing interrupts
  that thing across events, says, for each event, from when until when that thing holds.
  A subsystem's README can set that bound.

<a id="authoring-categories-and-placement"></a>

## Categories and placement

<a id="authoring-categories"></a>

### Categories

An expectation is about one behavior. When nothing that a contract refines covers a
sentence of the contract, that sentence moves to a separate detector
([Categories](README.md#readme-categories) in [README.rst](README.md)).

<a id="authoring-what-holds-across-changes"></a>

#### What holds across changes

A contract states what holds whichever way the daemon makes a choice that the contract's
sources leave open. A contract also states what holds whether or not a known defect is
fixed. Other items state only the rest of the behavior: a detector for today's choice,
where a change to the choice should be deliberate, or a defect for the part that
contradicts a promise.

For example, the daemon truncates an overlay network's `vxlanid_list` that has more
VNIs than the network has subnets. A later release could refuse such a list instead. "A
network reserves only the VNIs that network inspect reports" holds either way, so it is
the contract. In another example, the Engine API reference does not say in which order
`GET /containers/json` lists containers. The daemon lists the newest container
first. "The response lists each running container" holds in every order, so it is the
contract. A detector can state today's order. In a third example, the daemon accepts a
request with a setting and then ignores the setting. A defect states that the setting
has no effect. "The request is accepted" holds whether or not that defect is fixed, so
it is the contract.

<a id="authoring-defects"></a>

#### Defects

<a id="authoring-anchoring-a-defect"></a>

When no expectation states the outcome that a defect contradicts, widen the defect's
case to the scope over which a principle that the defect violates states its outcome.
Write a contract for that scope. The contract refines the principle. The contract states
the outcome in the form that the principle allows, such as "publishes the port or
responds with a 4xx or 5xx status". The contract holds in at least one case of its
scope. The defect narrows the contract. A contract that refines a principle in this way
makes no new commitment, because the principle already makes it. An example is
`NET-DRVPROP-PUBLISHED-PORT`, which the defects for `macvlan` and
`ipvlan` narrow.

A behavior that users need and that the daemon has no supported way to provide is a
*missing feature*, not a defect ([Outside the specs](contributing.md#contributing-outside-the-specs) in
[contributing.rst](contributing.md)).

A response that breaks a principle is a defect also where the fix needs a field that the
response does not have, such as a warning. A new API version can add the field
([API versions](README.md#readme-api-versions) in [README.rst](README.md)).

A defect states the behavior of at most one request in each of its cases, except a
defect whose violated principle is about a later outcome of a request that the daemon
accepts, such as `PRIN-WARN-AHEAD`, `PRIN-FAIL-FAST` and `PRIN-FAILS-CLOSED`. Such
a defect states the response of the accepted request and the later outcome that the
principle is about. Examples of that later outcome are the failure of a later request,
the failure of the tasks of a service, and a port that does not answer after a later
start. Where a violation also involves an earlier request that the defect does not
state, that part is a defect of its own.

A defect whose outcome depends on an order that the daemon picks says that repeated
attempts of the same request give both outcomes
([Properties of a distribution](README.md#readme-properties-of-a-distribution) in [README.rst](README.md)).

<a id="authoring-placement"></a>

### Placement

An expectation sits in the spec and the section whose scope covers its behavior. For
example, the status of a refused request, which is the same for every request in the
scope of [Engine API behavior of every request](api/api-common.md), sits in that document. An expectation about a side
effect ([Terms and outcomes](README.md#readme-terms-and-outcomes) in [README.rst](README.md)) sits in the spec
and the section whose scope covers the side effect, whatever action causes the side
effect. Where a requirement or a rationale sits is in
[Requirements, principles and rationales](#authoring-requirements-principles-and-rationales).

<a id="authoring-exact-forms-and-cli-forms"></a>

#### Exact forms and CLI forms

An expectation other than a defect that is the `cli_for` or the `exact_form_of`
another expectation of the same spec sits next to that expectation, or with only other
forms of that expectation and defects between them.

An exact form or a CLI form of an expectation of another spec sits in its own spec, in
the section of its area. Review checks the place of a form that is not a defect.

<a id="authoring-where-a-defect-sits"></a>

#### Where a defect sits

A defect sits in the section that holds most of the expectations that the defect narrows
or concerns. A defect that narrows and concerns no expectation sits in the section that
holds most of the expectations that pin the defect. When one of these expectations sits
in the defect's document, directly under the same heading as the defect, the defect sits
directly before or directly after one of these expectations, or with only other defects
between the defect and one of them:

- an expectation that the defect narrows or concerns, or that pins the defect
- an exact form or a CLI form of an expectation that the defect narrows or concerns
- the expectation that the defect is the exact form or the CLI form of, or an exact form
  or a CLI form of the defect

Review checks the place of a defect that is the exact form of an expectation of another
spec. The build checks the place of every other defect, and fails for a defect that this
rule does not place.

<a id="authoring-cases-that-need-a-swarm"></a>

#### Cases that need a Swarm

The specs of a subsystem outside `src/swarm/` are for a daemon that is not in a Swarm
([The baseline](README.md#readme-baseline) in [README.rst](README.md)). An expectation or a defect whose
every case needs a Swarm sits in the Swarm specs of its subsystem, under
`src/swarm/<subsystem>/`. A case *needs a Swarm* when it has a node in a Swarm or
a Swarm object ([Terms and outcomes](README.md#readme-terms-and-outcomes) in [README.rst](README.md)). An
expectation about the subject of a section of a document of the subsystem sits in the
mirror of that document ([Mirrors](README.md#readme-mirrors) in [README.rst](README.md)), in the
section with the same path of titles. An expectation about another subject sits in a
Swarm document of its own. These rules apply to such cases:

- A Swarm item that gives another outcome for a case of an expectation of the subsystem
  is a defect that narrows that expectation.
- Where the outcome on a node in a Swarm differs and neither outcome is a defect, the
  expectation of the subsystem names a node that is not in a Swarm in its *Applies to*
  paragraph. A Swarm expectation states the outcome on a node in a Swarm.

<a id="authoring-prose-between-items"></a>

#### Prose between items

<a id="authoring-terms"></a>

##### Terms

Every term that an item relies on is defined before the item, in one of these: a README,
the introduction of the item's document, or the introduction of the item's section or of
a section that holds that section ([Mirrors](README.md#readme-mirrors) in [README.rst](README.md)).
Examples of such terms are "auto-assigned port", "resolves" and "anonymous volume". The
definition of every term marks the term with the `:dfn:` role, once, where it defines
the term, as in ``A :dfn:`flow` is a TCP connection``. A term is defined in the
narrowest of these whose scope covers every use of the term. The uses of a term are
those in every document of the specs, in items and in the prose between items, other
than those that `spec_term_allowed` lists.

A *term of the model of a subsystem* is a term for a kind of object that the README
of the subsystem names, for a state or an event of such an object, or for what tells
such objects apart across a restart of the daemon where their name or path does not
([Daemon restarts](README.md#readme-daemon-restarts) in [README.rst](README.md)), for which all of these
hold:

- A spec of the subsystem can involve that object, state or event, whatever the subject
  of the spec.
- The definition of the term uses no term or ceiling that only a spec document, a
  section, or the README of a subsystem that the subsystem does not extend defines.
- The term is not for a value, or for a state that one option gives an object.

A term of the model of a subsystem is the exception: it is defined in the README of that
subsystem, also where only the items of one section, or only those of a subsystem that
extends it, use the term. Examples of terms of the model of the Swarm specs are "the
running tasks of a service" and "a task that shuts down gracefully"
([Swarm behavior specifications](swarm/README.md)). "A valid `ndots`" and "an endpoint that requests an
interface name" are not terms of the model of the networking specs: the first is a
value, and the second is a state that one option gives an endpoint. `spec_model_terms`
in `conf.py` lists each term of the model of a subsystem, with the reason.
`spec_term_wider` in `conf.py` lists each term that a wider place defines because
the items of a change under review that builds on the current tree use the term there,
with the reason. The build checks the place of no term that either list names, and it
warns about an entry of `spec_term_wider` once the uses in the specs need the wider
place.

The build warns about a term that is not in the narrowest place that this section gives
it, about a term that no document uses and that neither list names, about a use of a
term outside the scope of its definition, and about a use of a term in a document whose
subsystem neither is the subsystem of the term's document nor extends it. Every document
can use a term that a document of no subsystem, such as README.rst, defines. A document
of no subsystem can use only such terms. `ext/terms.py` says how the build finds the
uses of a term. A word of a term has no use in its plain English sense where the build
counts the uses of the term: such a use is reworded, or the term becomes a phrase of its
own. A use in an example that names the definition, in a document that cannot use the
term, has an entry in `spec_term_allowed` in `conf.py` that names the document, the
term and the reason.

<a id="authoring-limits"></a>

##### Limits

A section, or the introduction of a document, that states a limit ([Limits](README.md#readme-limits)
in [README.rst](README.md)) holds a `limit` directive
([Places that must agree](contributing.md#contributing-places-that-must-agree) in [contributing.rst](contributing.md)).
Where only the introduction of a section states a limit, the directive has the flag
`introduction`, and it then covers only that introduction ([Mirrors](README.md#readme-mirrors) in
[README.rst](README.md)). The build warns about a paragraph outside an item that has
the wording of a limit and that no `limit` directive covers, in a document that a
README with a `limits` directive covers ([Limits](README.md#readme-limits) in [README.rst](README.md)). It does not check a document for authors that `spec_author_documents` in
`conf.py` lists. A paragraph that has that wording but states no limit, such as one
that only widens, defines or gives a timing rule, takes a comment before it that starts
with `not a limit`, as in `.. not a limit: defines a term`. Such a comment before a
bulleted or numbered list covers the paragraphs of the list's items, those of its nested
lists included. Outside an item, the build warns about such a comment before a paragraph
without the wording of a limit, before a list whose items hold no paragraph with that
wording, before anything other than a paragraph or a bulleted or numbered list, and with
nothing after it. No `limit` directive covers text of a document that comes after the
document's introduction and that no section of the document holds, other than the
section of the document's title.

<a id="authoring-the-scope-directive"></a>

##### The scope directive

Each spec document starts with a `scope` directive: one paragraph that says what the
document covers. The directive has the flag `incomplete` while the expectations of the
document do not cover everything that the paragraph names.

<a id="authoring-introductions"></a>

##### Introductions

A section whose title names what it covers can have no introduction, or an introduction
that holds only definitions and limits. Every other introduction of a section has a
sentence that says what the section covers and that does not start with a reference. The
build warns about an introduction that holds only paragraphs and whose every sentence
starts with a reference. An introduction does not list the subsections that follow:
their titles do.

<a id="authoring-text-that-is-an-item"></a>

##### Text that is an item

Behavior of the daemon that a test can check is an item, not prose between items. A
rule, other than the definition of a term, that only one or two items need is part of
those items.

<a id="authoring-depends-on-and-platforms"></a>

## Depends on and platforms

These rules choose the values of `depends_on` and `platforms`, whose meaning
[Depends on](README.md#readme-depends-on) and [Platforms](README.md#readme-platforms) in [README.rst](README.md) give.

An expectation names the operating system of a platform in its `platforms` when, on
that platform, a test reads the expectation's verdict from state that the daemon sets
through an interface of the operating system and that the operating system or another
service can change. Examples of such state are interface names, addresses, routes,
firewall rules, mounts and their options, and cgroup settings. An expectation also names
the operating system when the operating system carries out what the expectation states
on state that the daemon set up. Examples are forwarding, translating, load balancing or
filtering traffic, and reading or writing a mounted file system. An expectation names
`none` when the expectation is about the daemon's own logic. The Engine API, a DNS
answer, the log or the content of a file that the daemon writes shows that logic. How a
test brings about an expectation's case, with the real facility, a failpoint or a stub,
does not change what the expectation names.

A host requirement that an expectation needs
([Which requirements an expectation links](#authoring-which-requirements-an-expectation-links)), or a state of the host that
fixes how a facility behaves, is not by itself a reason to name the operating system.
Examples of such a state are a host that lacks XFRM ([Host requirements](README.md#readme-host-requirements) in
[README.rst](README.md)), and a host whose kernel lacks the overlay file system, for
an expectation about which storage driver the daemon picks.

An expectation whose cases occur on Linux and on Windows lists only one platform in
`platforms` only on evidence that the other platform behaves differently. That
evidence is a published source, a run, or code in the daemon that fully decides the
behavior.

A platform's different behavior is its own expectation:

- When the whole case of an expectation differs on one platform, the expectation lists
  only the other platform. A separate expectation, which lists the platform where the
  case differs, states what the daemon does there.
- There is one such expectation for each behavior, not one for each expectation that it
  replaces.
- An expectation that a platform's behavior contradicts only in some case keeps both
  platforms. The defect that states the behavior `narrows` that expectation.

<a id="authoring-references-and-the-build"></a>

## References and the build

<a id="authoring-references"></a>

### References

A body refers to another item by its ID, with the `:need:` role. It refers to a
section by the section's label, with the `:ref:` role, and the role shows the
section's title. Nothing in the specs cites a section by number. A reference to a
section of another document names that document too, as in
`` :ref:`swarm-lifecycle-churn` in :doc:`swarm/network/swarm-lifecycle` ``. A `:doc:`
link in a spec has no text of its own, so it shows the document's title. Where the
sentence itself says what the section holds, the name of the document can carry the link
to the section instead. [Section labels](#authoring-section-labels) says how the label of a section
is formed.

Where the body of an item mentions a convergence ceiling, the body refers to the ceiling
item. The text then shows the ceiling's name and its seconds, as in "allocation ceiling
(30 s)". The body writes that reference as follows:

```rst
:need:`[[title|lower]] ceiling ([[seconds]] s) <SWARM-CEIL-ALLOCATION>`
```

<a id="authoring-the-build"></a>

### The build

The sources of the specs are the files in `src/`: the reStructuredText files,
`retired-ids.txt`, `conf.py`, and the extensions that `conf.py` loads. `make md`
generates the Markdown files in this directory and its subdirectories from the sources.
`make fmt` formats the sources, the Python code included. `make validate` checks
that all of these hold:

- The sources build without warnings.
- The sources are formatted.
- The Python code of `src/ext`, `conf.py`, `tests` and `tools` passes `ruff check` and `ruff format --check`, with the settings of `pyproject.toml`.
- The Markdown files match the sources.
- `conf.py` classifies each daemon setting and cluster setting of the daemon's
  sources, and only those ([A new setting](contributing.md#contributing-a-new-setting) in [contributing.rst](contributing.md)).
- No entry of `SUBSYSTEMS` repeats a value
  ([The settings that the tools read](contributing.md#contributing-the-settings-that-the-tools-read) in [contributing.rst](contributing.md)).

The build also checks that all of these hold:

- Every convergence ceiling bounds at least one expectation.
- Every rationale is linked by at least one expectation.
- Every host requirement is needed by at least one expectation.
- Every expectation of the platforms of a host requirement whose *Needed when* states no
  case, in the documents that the requirement covers, links the requirement with
  `requires`, directly or by a `needextend`, or pins it.
- Every requirement that does not violate `PRIN-STABLE` is refined by at least one
  expectation or violated by at least one defect.
- An expectation links with `within` each ceiling that its body names.
- Every ID matches the pattern in `conf.py`, is unique, and is not in
  `retired-ids.txt`.
- Every section label starts with the name of its document.
- Every `observed_from` follows the format rules for `observed_from`
  ([Vantage points](README.md#readme-vantage-points) in [README.rst](README.md)), and names only vantage
  points that README.rst, or the README of the expectation's subsystem or of a subsystem
  that it extends, lists.
- Every term is defined and used as [Terms](#authoring-terms) says.
- No source holds raw content, such as a `raw` directive, and every link to another
  site uses `https`: the HTML output would carry raw content, and a link of another
  scheme such as `javascript:`, as it is.

The build sets the fields `category`, `vantage`, `needed_when` and `covered_by`,
and fails for an item or a `needextend` directive that sets one of them. It also fails
for a `needextend` directive that changes the `when` of a host requirement, from
which the build renders *Needed when* before the needextend directives.

`conf.py` and the extensions that it loads also check rules that this list does not
name.

For a document that `LAX_DOCS` in `conf.py` lists, the build reports some rules
without failing ([Starting a spec for another subsystem](contributing.md#contributing-starting-a-spec-for-another-subsystem) in
[contributing.rst](contributing.md)).

CI runs `make test` and `make validate`.

<a id="authoring-host-requirements"></a>

## Host requirements

<a id="authoring-what-a-host-requirement-names"></a>

### What a host requirement names

A host requirement names what the daemon depends on, such as a program that accepts the
commands that the daemon gives it. A host requirement does not name how the host
provides what the daemon depends on, such as whichever implementation of a program the
host installs, unless its `when` names that implementation.

A facility or kernel options that only some cases call for are a host requirement of
their own, so that only the expectations about those cases need it. An example is the
kernel options that only one implementation of **iptables** needs. A host
requirement whose `when` names that implementation gives them. Another example is a
kernel facility that only one value of an implementation setting needs, such as the
overlay file system for one storage driver. A host requirement whose `when` names that
value gives it. A host requirement without such a setting gives the options that every
implementation needs.

<a id="authoring-which-requirements-an-expectation-links"></a>

### Which requirements an expectation links

A case of an expectation *calls for a host requirement* when the case uses the
requirement to bring about the state in the expectation's *Applies to* paragraph, or for
the expectation's verdict. An expectation links with `requires` each host requirement
that one of its cases calls for, under any of the settings under which the expectation
holds. It does not link a requirement that a `needextend` directive adds to it
([needextend directives](#authoring-needextend-directives)).

<a id="authoring-the-body-of-a-host-requirement"></a>

### The body of a host requirement

The body of a host requirement has one paragraph that starts with *Needed when:*. After
that label, the source states the case that calls for the requirement, where only some
expectations need it. The build renders the settings of the requirement's `when`
before that case ([Host requirements](README.md#readme-host-requirements) in [README.rst](README.md)), so the
case does not repeat a setting of `when`. For a requirement without `when`, the
build renders "Always." there. The case starts with "An expectation links it when", so
that the case does not read as a condition of where the requirement applies. The build
warns about a case that starts otherwise. Text about a host without the facility follows
the case. Where the paragraph states no case, the paragraph ends at the label, and that
text goes in a paragraph of its own after it. The build records the settings that it
renders in the field `needed_when` of the requirement.

A host requirement lists in `kernel_options` each option that provides it, and gives
in its body the releases of its options and the Windows build that
[The fields of a host requirement](README.md#readme-the-fields-of-a-host-requirement) in [README.rst](README.md) reads.

<a id="authoring-needextend-directives"></a>

### needextend directives

Where a filter can select the expectations that need a host requirement by any of these,
a `needextend` directive next to the requirement adds the requirement to their
`requires`:

- the documents that the requirement covers ([Host requirements](README.md#readme-host-requirements) in
  [README.rst](README.md))
- their section
- their vantage point
- their ID
- a tag that their spec defines
- a host requirement that they need

An example of a filter by the documents that the requirement covers is one that selects
every expectation of a spec. The directive adds the requirement only to those of the
selected expectations whose `platforms` include a platform that the requirement's
`platforms` list. A filter that selects by section names the title of the section, and
the build fails for a title that no section with an item has. A filter that selects by
document names the document's path under `src` without `.rst`, and the build fails
for a document that does not exist. The build reads a title or a document that the
filter compares with `==`, `!=`, `in` or `not in`, and not one in a substring
test, such as `"a/" in docname`. The build also fails for a filter that selects no
item.

The build sets the field `covered_by` of each expectation to the IDs of the host
requirements that cover the expectation's document. A filter that selects by the
documents that a requirement covers does so by the requirement's ID in `covered_by`,
as in `"DNS-HOST-IPTABLES-COMMAND" in covered_by`, and not by a list of those
documents. A filter can combine that test with the other ways of selecting, such as by
section. A needextend whose filter tests that an ID is in `covered_by` adds the
requirement with that ID, and the build fails for one that does not. A test that an ID
is not in `covered_by` can name any requirement. The build reads a test that an ID is
in `covered_by` as a test that the ID is not in `covered_by` when an odd number of
negations hold the test. A *negation* is each of these:

- `not`, `!=` and `not in`, as in `not ("A" in covered_by or "B" in covered_by)`
- a comparison with `False`, as in `("A" in covered_by) == False` or `("A" in covered_by) is not True`
- the condition of an if-expression that, under the negations that hold it, cannot be
  true when the condition holds, as in `False if "A" in covered_by else True`

The filter of a needextend leaves out the expectations that pin its requirement
([Link rules](#authoring-link-rules)).

<a id="authoring-convergence-ceilings"></a>

## Convergence ceilings

The value of a convergence ceiling encodes, by judgment, the time after which a human
would call the convergence broken. A measured convergence time does not lower a ceiling.
A ceiling bounds convergence that takes from seconds to minutes, or that never
completes.

<a id="authoring-requirements-principles-and-rationales"></a>

## Requirements, principles and rationales

The *first linking document* of a requirement or a rationale, among a set of
documents, is the first of those documents, in the order in which the table of contents
of README.rst and the tables of contents that it includes list them, whose items link or
name the requirement or rationale.

A requirement or a rationale sits at the start of its first linking document among the
documents of the spec that its ID names ([IDs, titles and labels](#authoring-ids-titles-and-labels)). When
no document of the spec links or names the requirement or rationale, it sits at the
start of the first document of the spec.

<a id="authoring-requirements"></a>

### Requirements

A requirement states the promise in the specs' own words, and cites its sources. Its
statement says what its sources promise, no more and no less, read by their plain
meaning.

Users can rely on a behavior without knowing that the daemon makes a choice, such as
which of two records with the same name a lookup returns. Exact error text, the order in
which the daemon allocates and the names of internal objects usually fail the reliance
test ([Requirements](README.md#readme-requirements) in [README.rst](README.md)), since a reasonable user
does not build on any of these. How the daemon interprets a value that it accepts
usually passes the test, odd values included. So does accepting the value at all:
refusing a value that a release accepts breaks the deployments that send the value.

For host state that the daemon creates, such as a firewall rule and its position, or a
containerd namespace from which other tools read the daemon's images, the evidence for
the reliance test is a search for users who build on that host state. The host state
passes the test where the search finds such users, and fails it where the search finds
none.

A statement that only a revision of the documentation that is no longer current makes,
and that was dropped without being withdrawn, is a promise when it passes the reliance
test. A sentence of a source is not part of the promise when it does nothing except one
or more of these:

- warning that a request can be refused
- explaining how the daemon brings about a promised outcome
- telling operators what to configure
- recommending or warning against a configuration

A sentence of a source that does any of these and also states what the daemon does gives
a promise for the part that states what the daemon does. Expectations state the behavior
that a warning is about. Host requirements state what a node must provide.

A defect is not a reason to reword a requirement.

Where two current sources disagree, the source that states a later change made on
purpose gives the promise. Examples of such a source are a release note and the commit
message of a merged change. The requirement cites both sources.

For each clause of a requirement's statement, at least one expectation refines that
clause or is `provisional_on` it. Different expectations can refine different clauses.
A clause that the daemon meets in no case today is covered instead by a defect that
violates it. The contract that refines that clause comes with the fix of the defect.

<a id="authoring-principles"></a>

### Principles

A new principle states a property that the maintainers hold the daemon to and that no
principle covers. A principle is about the daemon and not about one subsystem.

<a id="authoring-anchors"></a>

### Anchors

A spec that names anchors ([Anchors](README.md#readme-anchors) in [README.rst](README.md)) lists
the anchors in one section. The spec says, for each anchor, what others can build on the
anchor.

<a id="authoring-rationales"></a>

### Rationales

A new rationale ([Requirements, principles and rationales](README.md#readme-requirements-principles-and-rationales) in
[README.rst](README.md)) is added only for a detector that is not an exact form and
pins nothing.

<a id="authoring-links"></a>

## Links

<a id="authoring-link-rules"></a>

### Link rules

<a id="authoring-links-form-a-dag"></a>

A relation between two items is linked in one direction only, from the item that depends
on the other. For example, a detector pins a defect, and the defect does not name the
detector. The build fails on a cycle. The build names the items of the cycle. A reviewer
can read each item after every item that it links to.

The link rules are these:

- An expectation `refines` every requirement whose statement covers the expectation
  directly, whichever spec the requirement belongs to. An expectation also `refines`
  each principle whose statement covers the expectation directly, except a principle
  that another such principle refines, directly or through other principles. The
  `refines` links between principles supply the broader principles.
- An expectation is `provisional_on` a requirement that violates `PRIN-STABLE`. An
  expectation `refines` no such requirement.
- A requirement `refines` or `violates` principles as [Requirements](README.md#readme-requirements) in
  [README.rst](README.md) says.
- An expectation `violates` every requirement whose statement a sentence of the
  expectation contradicts directly. A requirement that only a reading of the expectation
  contradicts is not a target. [The target of violates](#authoring-the-target-of-violates) gives the rules
  for the target.
- A defect `narrows` the expectations that it contradicts in some case. A defect
  `concerns` the expectations whose case the defect is about without contradicting
  those expectations, other than an expectation that pins the defect. A defect narrows
  or concerns at least one expectation, or is pinned by one.
- An expectation is the `exact_form_of` at most one expectation.
- An expectation pins a host requirement when it states what the daemon does on a host
  that lacks the requirement, with that host named in its *Applies to*. An example of
  what the daemon does on such a host is an error that names the missing facility. A
  detector also pins a host requirement when it states host state that an operator can
  observe and that changes when the daemon stops needing the requirement. An example of
  host state that an operator can observe from `node` is a sysctl. A spec does not pin
  a requirement with an expectation about the daemon's internal plumbing, also where an
  operator can observe that plumbing. Examples of internal plumbing are which kind of
  interface the daemon creates, the rules that the daemon programs in a private network
  namespace, and the layout of the files in the daemon's data root.
- A detector links the `rationale` items that say why a change to the detector should
  be deliberate.
- An expectation links `requires` by
  [Which requirements an expectation links](#authoring-which-requirements-an-expectation-links), and `within` by
  [Convergence ceilings](README.md#readme-convergence-ceilings) in [README.rst](README.md). An expectation
  `assumes` the expectations whose properties it relies on.
- An expectation about a `docker` command is the `cli_for` the expectation about
  the API request that the command makes, when the specs have such an expectation. The
  expectation about the command names `cli` in its `depends_on`. The expectation
  about the API request does not name `cli` in its `depends_on`.

<a id="authoring-the-target-of-violates"></a>

### The target of violates

The rules for the target of `violates` are these:

- Among the requirements that a contract refines, a defect that negates the contract in
  the defect's case, and that narrows the contract, violates the requirement whose
  clause covers that case. This holds even when the requirement is worded in other
  terms. The contract is how the specs read that clause. A requirement that the contract
  refines is not a target when the defect's case falls under none of the requirement's
  clauses.
- For each of its sentences, a defect violates the most specific target that the
  sentence contradicts directly. Where a sentence contradicts no requirement directly,
  the first choice is a requirement whose statement can be extended to what the
  requirement's own sources say. The second choice is a new requirement with a source
  that can be cited. Only when there is neither is that sentence's target a principle.
- An exact form or a CLI form of a defect is a defect too. It violates what the defect
  that it details violates, or a more specific target that a sentence of it contradicts
  directly.
- A purpose clause of a requirement, such as "so that …", is never contradicted
  directly.
- Only a requirement that names a status promises a refusal that status, such as
  `REQ-API-ERROR-STATUS`, which promises a status in the 4xx range. A refusal with a
  500 status contradicts a requirement that promises a 4xx status directly only where
  the request causes the refusal ([Refusals](README.md#readme-refusals) in [README.rst](README.md)).

<a id="authoring-ids-titles-and-labels"></a>

## IDs, titles and labels

### IDs

#### Form

The type of an item gives the form of its ID.

| Item                           | Form                   | Example                                 |
|--------------------------------|------------------------|-----------------------------------------|
| Expectation, of every category | `<SPEC>-<AREA>-<SLUG>` | `NET-API-CONNECT-MISSING-CREATED-LATER` |
| Host requirement               | `<SPEC>-HOST-<SLUG>`   | `DNS-HOST-IPTABLES-COMMAND`             |
| Convergence ceiling            | `<SPEC>-CEIL-<SLUG>`   | `SWARM-CEIL-REASSIGNMENT`               |
| Requirement                    | `REQ-<SPEC>-<SLUG>`    | `REQ-API-ERROR-STATUS`                  |
| Rationale                      | `RAT-<SPEC>-<SLUG>`    | `RAT-SWARM-WORKER-HOLDS-WHAT-IT-USES`   |
| Principle                      | `PRIN-<SLUG>`          | `PRIN-FAIL-FAST`                        |
- **SPEC** names the spec, by its code ([Spec codes](#authoring-spec-codes)). A principle holds
  across the specs, so its ID has no spec code. A requirement or a rationale whose
  subject is what one spec covers has that spec's code. For example,
  `REQ-API-ERROR-STATUS` is about every request of the Engine API and has the code
  `API`. The spec of another requirement or rationale is the spec of its first linking
  document among all the documents when the requirement or rationale is added
  ([Requirements, principles and rationales](#authoring-requirements-principles-and-rationales)).
- **AREA** names the section that the expectation is written for, by the code that
  [Area codes](#authoring-area-codes) gives that section.
- **SLUG** names the item within its area, or within its spec for a requirement or a
  rationale: one to five words, separated by hyphens. Any suffixes from the table of
  suffixes under Slugs follow those words. Suffixes do not count toward the five.

An ID uses only `A`–`Z`, `0`–`9` and `-`. An ID is unique across all
specs. `conf.py` gives the pattern that every ID matches. The word `TEST` directly
after the spec code, or directly after `HOST`, `CEIL` or `PRIN`, is reserved for
the items of the tooling's tests. Examples are `NET-TEST-CONTRACT`,
`REQ-NET-TEST-PROMISE`, `NET-HOST-TEST-KERNEL`, `NET-CEIL-TEST` and
`PRIN-TEST-ROOT`.

<a id="authoring-spec-codes"></a>

#### Spec codes

`conf.py` lists the code of each spec, and the documents of the spec, in
`SUBSYSTEMS`. The specs are these:

| Code    | Subsystem     | Documents                                                                                          |
|---------|---------------|----------------------------------------------------------------------------------------------------|
| `NET`   | network       | network-common                                                                                     |
| `BR`    | network       | bridge-networking                                                                                  |
| `IPVL`  | network       | ipvlan-networking                                                                                  |
| `DNS`   | network       | container-dns                                                                                      |
| `SWARM` | swarm/network | swarm-networking, swarm-traffic, swarm-lifecycle, network-common, bridge-networking, container-dns |
| `API`   | api           | api-common                                                                                         |

<a id="authoring-area-codes"></a>

#### Area codes

An *area code* is a name of its own. It is not made from the section's title or
label, so a new title for a section changes no ID. A new section gets a new code. A code
is never renamed or reused. Areas are unique within a spec, not across specs. The SPEC
part keeps the IDs apart. `conf.py` lists the areas of each spec, by document, in
`SUBSYSTEMS`. The areas of every spec are these, by document:

##### [network/network-common](network/network-common.md)

| SPEC-AREA     | Section             |
|---------------|---------------------|
| `NET-API`     | Network API         |
| `NET-IFACE`   | Endpoint interfaces |
| `NET-MACVLAN` | The macvlan driver  |
| `NET-GW`      | Default gateway     |
| `NET-HOSTS`   | `/etc/hosts`        |
| `NET-DRVPROP` | Driver properties   |
| `NET-RESTART` | Daemon restart      |

##### [network/bridge-networking](network/bridge-networking.md)

| SPEC-AREA   | Section                        |
|-------------|--------------------------------|
| `BR-PRIO`   | Base-chain priorities          |
| `BR-USER`   | `DOCKER-USER`                  |
| `BR-CLEAN`  | Cross-generation cleanup       |
| `BR-FW`     | Firewall backend and firewalld |
| `BR-RULES`  | Rule content                   |
| `BR-OPT`    | Network and endpoint options   |
| `BR-ISO`    | Isolation                      |
| `BR-PUB`    | Port publishing                |
| `BR-EGRESS` | Egress                         |
| `BR-GWMODE` | Gateway modes                  |
| `BR-GW`     | Default gateway                |
| `BR-NOV6`   | Hosts without IPv6             |

##### [network/ipvlan-networking](network/ipvlan-networking.md)

| SPEC-AREA    | Section                 |
|--------------|-------------------------|
| `IPVL-OPT`   | Endpoint options        |
| `IPVL-NETIF` | Networks and interfaces |

##### [network/container-dns](network/container-dns.md)

| SPEC-AREA    | Section                  |
|--------------|--------------------------|
| `DNS-RESOLV` | `resolv.conf`            |
| `DNS-NAMES`  | Names and answers        |
| `DNS-FWD`    | Forwarding               |
| `DNS-PORT53` | Port 53 in the container |

##### [swarm/network/swarm-networking](swarm/network/swarm-networking.md)

| SPEC-AREA       | Section                      |
|-----------------|------------------------------|
| `SWARM-CLUSTER` | Cluster & node configuration |
| `SWARM-OVLOPT`  | Overlay driver options       |
| `SWARM-SCOPED`  | Swarm-scoped networks        |
| `SWARM-OVL`     | Overlay networks             |
| `SWARM-INGRESS` | The ingress network          |

##### [swarm/network/swarm-traffic](swarm/network/swarm-traffic.md)

| SPEC-AREA         | Section                             |
|-------------------|-------------------------------------|
| `SWARM-CTR`       | Observable state inside a container |
| `SWARM-EW`        | East-west reachability              |
| `SWARM-SD`        | Service discovery                   |
| `SWARM-LB`        | Load balancing (east-west VIP)      |
| `SWARM-LBDIST`    | Distribution                        |
| `SWARM-LBHEALTH`  | Health and drain                    |
| `SWARM-PUB`       | Published ports                     |
| `SWARM-HAIRPIN`   | Hairpin                             |
| `SWARM-INGPUB`    | `mode=ingress`                      |
| `SWARM-PORTALLOC` | Port allocation                     |
| `SWARM-HOSTPUB`   | `mode=host`                         |
| `SWARM-EGRESS`    | Egress & the gateway network        |
| `SWARM-GWNET`     | Gateway network                     |

##### [swarm/network/swarm-lifecycle](swarm/network/swarm-lifecycle.md)

| SPEC-AREA         | Section                     |
|-------------------|-----------------------------|
| `SWARM-ENC`       | Encryption                  |
| `SWARM-WIRE`      | All overlay networks        |
| `SWARM-WIRECLEAR` | Cleartext overlay networks  |
| `SWARM-WIREENC`   | Encrypted overlay networks  |
| `SWARM-RESTART`   | Restart and reclamation     |
| `SWARM-CONVERGE`  | Convergence                 |
| `SWARM-CHURN`     | Churn                       |
| `SWARM-SCALE`     | Scale and exhaustion        |
| `SWARM-BACKEND`   | Firewall-backend transition |
| `SWARM-FAILREP`   | Failure reporting           |
| `SWARM-NFT`       | nftables                    |
| `SWARM-IPT`       | iptables                    |
| `SWARM-CLEAN`     | Cross-generation cleanup    |

##### [swarm/network/network-common](swarm/network/network-common.md)

| SPEC-AREA       | Section           |
|-----------------|-------------------|
| `SWARM-NETAPI`  | Network API       |
| `SWARM-NETGW`   | Default gateway   |
| `SWARM-HOSTS`   | `/etc/hosts`      |
| `SWARM-DRVPROP` | Driver properties |

##### [swarm/network/bridge-networking](swarm/network/bridge-networking.md)

| SPEC-AREA       | Section      |
|-----------------|--------------|
| `SWARM-BRRULES` | Rule content |
| `SWARM-BRISO`   | Isolation    |

##### [swarm/network/container-dns](swarm/network/container-dns.md)

| SPEC-AREA        | Section           |
|------------------|-------------------|
| `SWARM-DNSNAMES` | Names and answers |
| `SWARM-DNSFWD`   | Forwarding        |

#### Slugs

A slug names what sets the item apart from the other items in its area. That is usually
the distinguishing case, and the observable where the case alone does not separate the
item. It does not restate the item's whole statement.

- **Noun first, then qualifiers**: `TASK-NAME-GLOBAL`, not `GLOBAL-TASK-NAME`.
  Related items then sort together.
- **A twin, partner or variant of another expectation extends that expectation's ID**
  with one suffix from this list. A *twin, partner or variant* is an expectation in
  one of the relations that this list names. A suffix of a subsystem is for the specs of
  that subsystem and of each subsystem that extends it. A suffix of every subsystem is
  for every spec. Use no other suffix for these relations. Suffixes can stack, as in
  `-MSG-LINUX`.

  | Suffix               | Subsystem   | Meaning                                                                                                                                                                                                                                                      |
  |----------------------|-------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
  | `-CLI`               | every       | The `docker` command form of an expectation about an API request. It extends the API expectation's ID without its `-HTTP<status>`, which the command does not show. An expectation about a `docker` command that no API expectation mirrors takes no suffix. |
  | `-HTTP<status>`      | every       | An expectation that states the exact status of a refusal, where the expectation that it extends states only that the request is refused. It can also state the exact message. A success status takes no suffix.                                              |
  | `-MSG`               | every       | An expectation that adds only the exact message to the expectation that it extends. It can restate the status that an `-HTTP<status>` expectation with the same base ID states.                                                                              |
  | `-WINDOWS`, `-LINUX` | every       | The platform variant of an expectation                                                                                                                                                                                                                       |
  | `-V4`, `-V6`         | network     | The IP-version variant of an expectation                                                                                                                                                                                                                     |
  | `-NFT`, `-IPT`       | network     | The firewall-backend variant of an expectation                                                                                                                                                                                                               |

  A symmetric pair without a base expectation gives both members a suffix, as in
  `-LINUX` and `-WINDOWS`. Every other related expectation takes a descriptive word
  instead. Examples of such expectations are another exact form, an edge case, a sibling
  defect and an expectation that pins the other one. An example of a descriptive word is
  the `GATEWAY` of `SWARM-OVL-IPRANGE-GATEWAY`, the exact form of
  `SWARM-OVL-IPRANGE`.

  A twin, partner or variant in another spec than the expectation that it extends has
  its own spec's code and area, followed by the other expectation's slug and the suffix.
  An example is `IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500`, the exact status of
  `NET-IFACE-MAC-ADDRESS-REFUSED-CONNECT`.
- **An expectation that is not such a variant does not end in one of these suffixes.**
  An HTTP status that is the subject of the expectation comes first in the slug, so that
  the status is not read as a suffix. An expectation about behavior that is found only
  on Windows, and that is not the variant of another expectation, starts its slug with
  `WINDOWS`, as in `NET-IFACE-WINDOWS-NAME-IGNORED`.
- **Defects**: the slug names the case and what the daemon does in it, as in
  `NET-API-CONNECT-MISSING-START-FAILS`.
- **Host requirements**: a program's host requirement ends in `-COMMAND`, as in
  `DNS-HOST-IPTABLES-COMMAND`. The host requirement for the kernel options that a
  program needs ends in `-KERNEL`, as in `SWARM-HOST-IPTABLES-KERNEL`. The kernel
  options that one implementation of the program needs name the implementation before
  `-KERNEL`, as in `SWARM-HOST-IPTABLES-LEGACY-KERNEL`.
- **Requirements**: the slug names the promise, as in `REQ-API-ERROR-STATUS`. It does
  not name the source, which can be replaced by another source for the same promise. It
  can start with an area code of its spec, as `REQ-NET-API-BACKWARD-COMPATIBLE` starts
  with `API`, so that it sorts with the expectations that it is mostly about. The area
  code is a name, not an abbreviation to spell out.
- **Rationales**: the slug names the reason, as in
  `RAT-SWARM-WORKER-HOLDS-WHAT-IT-USES`, and not an expectation that links the
  rationale. Several expectations can share one rationale. Its slug can start with an
  area code of its spec, as for a requirement.
- **Principles**: the slug names the property in one to five words, as in
  `PRIN-OWNS-ONLY-ITS-OWN`.
- **Abbreviations**: a slug can use those that a domain uses as a name
  ([Sentences and lists](contributing.md#contributing-sentences-and-lists) in [contributing.rst](contributing.md)),
  and those of this list. An abbreviation of a subsystem is for the specs of that
  subsystem and of each subsystem that extends it. An abbreviation of every subsystem is
  for every spec. Spell out every other word.

  | Abbreviation   | Subsystem     | Meaning                       |
  |----------------|---------------|-------------------------------|
  | `API`          | every         | Engine API                    |
  | `CLI`          | every         | `docker` command              |
  | `CTR`          | every         | container                     |
  | `MSG`          | every         | message                       |
  | `ICC`          | network       | inter-container communication |
  | `IFACE`        | network       | interface                     |
  | `IPT`          | network       | iptables                      |
  | `NFT`          | network       | nftables                      |
  | `NS`           | network       | namespace                     |
  | `V4`           | network       | IPv4                          |
  | `V6`           | network       | IPv6                          |
  | `GW`           | swarm/network | gateway                       |
  | `LB`           | swarm/network | load balancer                 |
- **Leave out**: the item's type and category, such as `BUG` or `BROKEN`, the title
  or position of its section, line or sequence numbers, and vague words such as
  `BASIC`, `MISC`, `WORKS`, `CHECK` or `TEST`.
- **Numbers** appear only as domain values: `MTU-ZERO`, `PORT53`. An HTTP status is
  always written `HTTP<status>`, as one word: `HTTP500`, `HTTP409`.

<a id="authoring-stability"></a>

#### Stability

When a merged item is removed, its ID is retired and listed in `retired-ids.txt`. A
retired ID is never reused.

### Titles

A title is a label for readers. A title can change at any time. A title is a short
statement of the item's behavior, in the present tense.

- **Name the outcome**, and the distinguishing case if the outcome alone is ambiguous:
  "Without XFRM netlink, a connect to an encrypted network times out".
- **One clause, sentence case, no final period.** A title of at most 72 characters fits
  everywhere that titles appear. A longer title is allowed where a shorter one would
  lose the distinguishing case.
- **No markup.** Titles appear in tables, diagrams, link text and GitHub's view of the
  source. Write identifiers plainly: tasks.\<service>, EHOSTUNREACH,
  allow-direct-routing.
- **An exact form states the exact fact**. Its title therefore reads differently from
  its partner's title: "An ipvlan connect with a MacAddress responds 500".
- **A title that names what a message or a log entry says** says it in a clause of its
  own after "says" or "logs that". An example is "The leader logs that it cannot
  allocate a labeled second ingress network". Message text does not follow a verb bare.
  The title of an expectation that states a message beside another outcome, such as a
  status, can name that outcome alone. The exact text is in the body. An expectation
  about a set of messages says how many there are instead.
- **Use the terms that README.rst, the README of the item's subsystem and the READMEs of
  the subsystems that it extends define** ([Sentences and lists](contributing.md#contributing-sentences-and-lists) in
  [contributing.rst](contributing.md)), such as "node", "container" and "task", and,
  in the networking specs, "client", "published port" and "the embedded resolver".
- **Leave out**: "Test that", "Should", "Verify", and the item's type and category. The
  title of a defect states what the daemon does, and not that the behavior is wrong, as
  in "A static address in use responds 500 after 20 seconds". A title does not list all
  of the expectation's preconditions. It names only those that distinguish the case.
- **Host requirement**: the title names the facility, program or configuration in a few
  words, such as "Netfilter hooks for bridged traffic".
- **Requirement**: the title states the promise: "Creating a network with an existing
  network's name is refused".
- **Principle**: the title states the property that the daemon is held to: "The daemon
  manages only what it creates".
- **Rationale**: the title states the reason why a change should be deliberate: "A
  worker is given only the cluster state that its own workloads use".
- **Convergence ceiling**: the title names the convergence class: "Allocation".

<a id="authoring-section-labels"></a>

### Section labels

The label of a section is the name of its document, then the words of its title, as in
`swarm-lifecycle-failure-reporting`. The *name of a document* is its file name
without `.rst`, in lowercase. The name of a README, and of a document whose file name
is also that of a document with fewer directories in its path, is its path, with `-`
in place of each `/`, so that the labels of the two documents differ. Examples of such
a document are a subsystem's README and its authoring document. An example of a label is
`network-readme-timing` in [network/README.rst](network/README.md). Every word of
the title is in the label, a leading "The" too, as in
`swarm-networking-the-ingress-network`. The name of a role in the title is a word of
the title, as in `network-common-file-etc-hosts` for `/etc/hosts`. Where two
sections of one document share a title, the label of each adds the words of its parent
section's title before its own. Where another document already uses that label, the
label adds a word that tells the two labels apart.
