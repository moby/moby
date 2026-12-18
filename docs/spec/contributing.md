<!-- Code generated from src/contributing.rst by "make md". DO NOT EDIT. -->

# Contributing to the specs

This document is for anyone who changes behavior that a spec states, or who writes,
edits or reviews a spec. The model that every spec follows, as a reader reads it, is in
[README.rst](README.md). [Subsystems](README.md#readme-subsystems) in [README.rst](README.md) says
what the README and the authoring document of a subsystem hold. The rules for writing
items are in [authoring.rst](authoring.md). The principles are in
[principles.rst](principles.md). [README.rst](README.md) says which document holds
where two documents disagree. The change that finds a disagreement fixes the document
that is lower in that order.

<a id="contributing-when-a-code-change-alters-specified-behavior"></a>

## When a code change alters specified behavior

A pull request that changes behavior that a spec states updates the spec in the same
pull request. To find the expectations that a change affects, search the sources for the
API operations, fields, options and settings that the change touches. For a change that
applies only from a new API version, [API versions](README.md#readme-api-versions) in [README.rst](README.md) says what the change does to each expectation that it makes false. For every
other change, what the change needs depends on the category of each expectation that it
makes false ([Categories](README.md#readme-categories) in [README.rst](README.md)):

- **A contract.** The pull request says how the change meets `PRIN-STABLE`. Where the
  contract refines a principle that asks for more, the pull request also says how the
  change meets that principle. An example of such a principle is
  `PRIN-SECURITY-NOT-WEAKENED`. A change to the Engine API also has an entry in
  `api/docs/CHANGELOG.md`. A contract is not loosened to make the contract
  pass. A contract that fails is how the specs show a change to the behavior that the
  contract states.
- **A defect.** The pull request says whether the change is a fix, or a break for the
  users who met the old behavior. The change that applies a fix as a deliberate break
  states the reason for the break. The defect is replaced by the contract that the
  daemon now meets, or removed.
- **A provisional expectation or a detector.** The pull request weighs the change
  against the caveat of the requirement's source, or against the rationale. The change
  then updates the expectation.
- **An expectation that pins a host requirement,** because the daemon no longer needs
  the requirement. The change updates the requirement too.

The ID of a merged item that the change removes goes into `retired-ids.txt`
([Stability](authoring.md#authoring-stability) in [authoring.rst](authoring.md)).

<a id="contributing-a-new-setting"></a>

## A new setting

This section applies to every change that adds, removes or renames a daemon setting or a
cluster setting, whether or not the change alters behavior that a spec states.

A change that adds a daemon setting, a key of `daemon.json`, or a cluster setting
([Daemon settings and environment](README.md#readme-daemon-settings) in [README.rst](README.md)) classifies the setting in
`conf.py`, in one of these ways:

- The change adds the setting to `DAEMON_SETTINGS` or `CLUSTER_SETTINGS`, with a
  description that says what the setting is and what it changes, and not why a subsystem
  lists the setting. The change also adds the setting to the entry of `SUBSYSTEMS` of
  each subsystem whose README is to list the setting, or to the entry `SHARED` where
  [README.rst](README.md) is to list it, by [Daemon settings and environment](README.md#readme-daemon-settings) in
  [README.rst](README.md) or [Cluster settings](swarm/README.md#swarm-readme-cluster-settings) in
  [Swarm behavior specifications](swarm/README.md): an implementation setting to its `implementation_settings`, a
  behavior setting to its `behavior_settings`, and a cluster setting to its
  `cluster_settings`.
- The change adds the setting to `UNRELATED_SETTINGS`, when neither [README.rst](README.md) nor the README of a subsystem is to list the setting by
  [Daemon settings and environment](README.md#readme-daemon-settings) in [README.rst](README.md) or
  [Cluster settings](swarm/README.md#swarm-readme-cluster-settings) in [Swarm behavior specifications](swarm/README.md).

Because `make validate` checks the classification ([The build](authoring.md#authoring-the-build) in
[authoring.rst](authoring.md)), a change that removes or renames a setting removes or
renames it in `conf.py`. [Daemon settings and environment](README.md#readme-daemon-settings) in [README.rst](README.md)
says when the specs of a subsystem that lists a setting are complete.

<a id="contributing-adding-or-changing-an-expectation"></a>

## Adding or changing an expectation

Follow these steps in this order:

1. **Establish the behavior.** An expectation states behavior that has been observed.
   Look for the behavior in the code on the main branch and in the documentation. Where
   the code and the documentation leave the outcome open, run a daemon. Note the version
   that you ran. A run shows today's behavior on one setup. A run does not show that the
   behavior is promised. The sources and the reliance test decide whether the behavior
   is promised. Where a daemon setting or the API version could change the outcome, run
   those cases too, or narrow the expectation to the cases that you ran. Narrow an
   expectation to one platform only as [Depends on and platforms](authoring.md#authoring-depends-on-and-platforms) in
   [authoring.rst](authoring.md) says. Do not leave out an expectation that needs a
   facility that a run or a test lacks. Examples of such a facility are a program, a
   kernel facility and a fault. The facility can be built.
2. **Find its place.** Choose the spec, the section and the place in the section, by
   [Placement](authoring.md#authoring-placement) in [authoring.rst](authoring.md) and the authoring
   document of its subsystem.
3. **Decide what backs it.** Look for a requirement or a principle that covers the
   behavior first ([Requirements, principles and rationales](authoring.md#authoring-requirements-principles-and-rationales) in
   [authoring.rst](authoring.md)). Add a requirement only with a source that can be
   cited, and a rationale only as [Rationales](authoring.md#authoring-rationales) in [authoring.rst](authoring.md) says. A behavior that nothing can back as [Categories](README.md#readme-categories) in [README.rst](README.md) says does not belong in a spec.
   Apply the reliance test as [Requirements](authoring.md#authoring-requirements) in [authoring.rst](authoring.md) says.
4. **Write the expectation** by [Expectations](authoring.md#authoring-expectations) in [authoring.rst](authoring.md) and the authoring document of its subsystem. Its sentences follow
   [Sentences and lists](#contributing-sentences-and-lists).
5. **Fill in its fields and links.** The fields are `observed_from`, `depends_on`,
   `platforms`, and `key` where [Expectations](authoring.md#authoring-expectations) in [authoring.rst](authoring.md) calls for it. The links are `refines`, `violates` or
   `provisional_on` for what backs the expectation (step 3), and every other link that
   [Link rules](authoring.md#authoring-link-rules) in [authoring.rst](authoring.md) calls for.
6. **Give it an ID** by [IDs, titles and labels](authoring.md#authoring-ids-titles-and-labels) in [authoring.rst](authoring.md) and the authoring document of its subsystem.
7. **Build it** with `make -C docs/spec fmt md validate`. When the change edits the
   tooling ([Reviewing a spec change](#contributing-reviewing-a-spec-change)), also run `make -C docs/spec test`. The build finishes without warnings. [The build](authoring.md#authoring-the-build) in
   [authoring.rst](authoring.md) lists what the build checks. Commit the generated
   Markdown with the sources.
8. **Write the commit message** ([Commit messages](#contributing-commit-messages)).

<a id="contributing-a-large-change"></a>

### A large change

`make -C docs/spec diff DIFF_FLAGS=--effort` prints the review effort of each item
that a change adds, and the total, instead of the report that
[Reviewing a spec change](#contributing-reviewing-a-spec-change) names. The report states the effort of an
expectation that a reviewer reads on its own. The effort of an expectation that a
reviewer reads beside another added item is less. The effort of a requirement or a
principle is more. Use the effort to split a large change into pull requests that a
reviewer can each review in one sitting.

A reader who knows the reasoning behind an expectation fills the gaps of the expectation
without noticing them. Before you ask for a review of a large change, give its generated
Markdown to someone who did not write the change. That person reads only the Markdown,
as the author of a test would. That person reports each expectation whose verdict that
person cannot decide, or can decide two ways.

<a id="contributing-places-that-must-agree"></a>

## Places that must agree

Where two places in the specs must agree, the build renders one of them from the other.
Nobody keeps a second copy by hand. Examples of such places are a list that names every
value of a kind, a value that two places state, and a table that restates a directive.
The `vocabulary` directive renders such a list from `conf.py`. The
`spec-documents` directive renders, in a README's table of documents, each document of
the README's toctree that has a `scope` directive, with the scope that the directive
gives. With the option `no-scope`, it lists each document of the toctree. The
`limits` directive renders the list of the sections that state a limit from the
`limit` directive in each of them. The `documents-mirroring-none` directive renders,
in the README of a subsystem, the list of the subsystem's spec documents that mirror no
document ([Mirrors](README.md#readme-mirrors) in [README.rst](README.md)), from `SUBSYSTEMS`. The
`hostreq-coverage` directive renders, in the README of a subsystem, the documents that
the host requirements of its specs cover besides the documents of their spec and the
documents that mirror them ([Host requirements](README.md#readme-host-requirements) in [README.rst](README.md)). It renders them from `hostreqs_cover` in the entry of the subsystem in
`SUBSYSTEMS`, from which the build also sets `covered_by`
([needextend directives](authoring.md#authoring-needextend-directives) in [authoring.rst](authoring.md)).

<a id="contributing-sentences-and-lists"></a>

## Sentences and lists

Every sentence of the specs has one reading, so that a test author never has to guess
what the sentence means. These rules hold for all the prose of the specs, not only for
expectations. These rules come from the structural rules of Simplified Technical English
(ASD-STE100).

These rules always hold:

- A sentence makes one claim, with every condition that limits it.
- A sentence contains no semicolon. The build reports each semicolon in prose.
- A term has one meaning, and a concept has one term. A change that replaces a phrase
  with a defined term adds the phrase to `spec_retired_phrases` in `conf.py`, and
  the build reports each document that uses the phrase. The build also reports a string
  of `conf.py` that uses the phrase, other than the strings of the
  `spec_retired_phrases` statement, which it does not search. The build reports a use
  in a string of `conf.py` at the line where the string starts. The `allow` list of
  the phrase's entry names the documents that still use the phrase until a later change
  rewrites them, each by its path under `src`, and names `conf.py` as `conf.py`.
  The build reports each document of the list that does not use the phrase.
- A pronoun that could refer to more than one noun becomes the noun.
- A reference to other text names its target: an item by its ID, or a claim by its
  content. A reference never names a position, such as "the previous two sentences".
- A name of an API field, flag, `daemon.json` key, option or other thing that a
  role names is written exactly, with the role that says what the name refers to, such
  as `:api-field:`, `:dockerd-flag:`, `:daemon-json:` or `:drvopt:`. `ROLES`
  in `ext/spec_roles.py` lists the roles. A bare value or a placeholder is a plain
  literal.
- An abbreviation that a domain uses as a name, such as the name of a protocol, a header
  field, a record type or a kernel subsystem, is written as the domain writes it, in
  prose and in IDs. Examples are DNS, TTL, PTR, NAT, DSR, VXLAN, XFRM, ESP, HNS, FDB,
  IPSEC, AAAA, OCI and GELF.
- The specs write "at once" only of a response ([Effects and responses](README.md#readme-effects-and-responses) in
  [README.rst](README.md)). A period that starts at an event is written from that
  event, as in "within 30 seconds of the leave". Two things that happen together are
  written to happen "at the same time", not "at once".

These rules are the default:

- A sentence of 25 words or fewer is the aim. A longer sentence is better than an
  invented shorthand term.
- A sentence that names an actor is in the active voice. A sentence about an observable
  state can leave the actor out where naming the actor would say more than a test can
  observe.
- A verb is in a simple tense. The present perfect stays where the current state
  matters.
- An action is a one-word verb where one has the same meaning. A domain's own term
  stays, such as "look up" for a DNS query.
- A noun phrase stacks at most three nouns, unless it is a name, such as an API field.

A sentence breaks a default rule only where the rule would give the sentence a second
reading, or would lose a condition, a scope or a hedge. The sentence then breaks the
rule as little as possible.

Lists:

- Three or more conditions, steps or cases that each need a test of their own are a
  list. A short series of names, such as "TCP, UDP or SCTP", stays in the sentence.
- The sentence before a list says how its items combine: "when all of these hold:",
  "when any of these holds:", "for each of these:" or "in this order:".
- A numbered list is for steps in order. A bulleted list says nothing about order.
- A list holds items of one kind: all conditions, all effects or all steps. A fact that
  the claim states stays in the sentence before the list.
- The sentence after a list names its subject and the limits that still apply. That
  sentence is not part of the last item.
- A list is not nested.

<a id="contributing-reviewing-a-spec-change"></a>

## Reviewing a spec change

A reviewer checks a spec change against the code, and against the rules of the READMEs
and the authoring documents. A reviewer does not check the change against how the
expectations read.

`make -C docs/spec diff` reports the items that the commits of a change add, remove,
rename or change. For each changed field, the report shows a word diff. For each change,
the report lists the items that the change can affect: the linked items, the items that
its text names or whose text names it, and the expectations that refuse a request that
the item names or that name a request that it refuses ([Refusals](README.md#readme-refusals) in
[Behavior specifications](README.md)). The report also shows the change of the prose of each section: its text
outside its items and its subsections, such as a limit, a definition or an introduction.
A change of the structure of the prose counts where its words stay, such as a value that
moves to another cell of a table or a case that moves into another list. It lists each
item under that section, and under the section that mirrors it or that it mirrors, as
changed. For the prose of a README, it names, in place of their items, the documents
with an item that has the README among its READMEs ([Subsystems](README.md#readme-subsystems) in
[Behavior specifications](README.md)), since such prose is a rule for every item of those documents. It also
lists an item as changed when the prose of a section narrows it at one revision only, as
when the title of a mirrored section changes. `DIFF_FLAGS=--summary` prints only the
list of items. CI shows the same report on a pull request. The report compares commits,
so it shows a change only after the change is committed. The report starts from the
commit `BASE` when you set it. Otherwise it starts from the merge base of `HEAD`
with `BASE_BRANCH`. `BASE_BRANCH` is the local `master` unless you set it, as in
`BASE_BRANCH=upstream/master`.

For each new or changed item:

- **Behavior.** Does the code on the main branch do what the expectation says, in every
  case of its scope? Does the code do so under every daemon setting that the expectation
  holds under, and on every platform in its `platforms`? Does it do so for each value
  of each setting, option, field or mode that the code reads between the request and
  what the expectation observes, also a setting, option, field or mode that the
  expectation does not name?
- **Category.** Do its links give the category that the sources and the reliance test
  call for? Does a contract refine every requirement that covers the contract directly,
  and the most specific principles that cover it directly ([Link rules](authoring.md#authoring-link-rules))?
  Does a defect violate the most specific target that the defect contradicts directly?
- **Sources.** Does a new requirement say what its sources say, no more and no less? For
  each clause of the requirement, does some expectation refine the clause, or some
  defect violate the clause? If not, is some expectation `provisional_on` the
  requirement?
- **Scope.** Does the *Applies to* paragraph state the whole precondition? Does a defect
  narrow each expectation that the defect contradicts in the case of the defect? Would a
  daemon that does the opposite, or nothing, still pass? Does the expectation rely on a
  party outside the daemon that follows a protocol? If so, does a limit leave out the
  cases where the party breaks the protocol ([Expectations](authoring.md#authoring-expectations) in
  [authoring.rst](authoring.md))?
- **Duplicates.** Is the expectation a duplicate of another expectation, as
  [Duplicates](authoring.md#authoring-duplicates) in [authoring.rst](authoring.md) defines one? Search
  the sources for the observable that the expectation names, such as its error text, log
  message or API field.
- **Fields and wording.** Are `observed_from`, `depends_on`, `platforms`,
  `requires` and `within` right? Is every sentence falsifiable? Does the wording
  follow [Expectations](authoring.md#authoring-expectations) in [authoring.rst](authoring.md)?
- **Timing.** Does the expectation link the ceiling of each effect that has to converge
  and that the statement asserts? Does it link each other ceiling that its body names,
  and no other ceiling ([Convergence ceilings](README.md#readme-convergence-ceilings) in [README.rst](README.md))?
- **IDs.** Do new IDs follow [IDs, titles and labels](authoring.md#authoring-ids-titles-and-labels)? Are merged IDs
  unchanged? Is every removed merged ID in `retired-ids.txt`?
- **Build.** Does `make -C docs/spec validate` pass, with the generated Markdown
  committed?

For each change to prose, such as the text of a rule document, the introduction of a
section or the text between items:

- **Placement.** Is the text where [Subsystems](README.md#readme-subsystems) in [README.rst](README.md) and [Prose between items](authoring.md#authoring-prose-between-items) in [authoring.rst](authoring.md)
  put it?
- **Audience.** Is the text for the reader of its document: a reader or a test author
  for [README.rst](README.md), the README of a subsystem and a spec document, a spec
  author for an authoring document, and a contributor for this document? Remove text
  that serves another reader, that its reader already knows, that restates the titles of
  the subsections, or that no reader acts on. Move text that its reader needs but looks
  for in another document.
- **Generality.** Does a rule in a document for every subsystem fit every subsystem,
  such as storage drivers, logging drivers and the Windows container runtime? Does a
  rule in the document of one subsystem hold more widely?
- **Minimality.** Does a rule follow from a more general rule, restate a rule, or make a
  special case of what one general rule would state? Prefer an amendment of the general
  rule.
- **Structure.** Is every term, limit and referent stated before the text uses it? Where
  the title of a section does not say what the section covers, does its introduction say
  it? Does no introduction list the subsections that follow
  ([Introductions](authoring.md#authoring-introductions) in [authoring.rst](authoring.md))? Does each
  paragraph have one topic?
- **Sentences.** Does every sentence of each paragraph that the change edits follow
  [Sentences and lists](#contributing-sentences-and-lists)? This includes the sentences of that paragraph
  that the change does not change.

For each change to the tooling, which is `src/conf.py`, `src/ext/`, `tools/`, `tests/`, `Makefile`, `Dockerfile`, `pyproject.toml`, `requirements.in`, `requirements.txt` and the job `validate-specs` of `.github/workflows/test.yml`:

- **Rules.** Does the code do what the documents say that it checks or renders? Does
  each fact that the code and a document both state have one source, or a test that
  fails when the two differ?
- **Failures.** Does each check fail when its input is broken, missing or unreadable?
- **Tests.** Does `make -C docs/spec test` have a test that fails without the change?
  Does each new check have an item of the test fixture that breaks the check? `make test` fails for a statement of an extension that no test runs, unless the statement
  says why no test can run it, with `# pragma: no cover: <why>`.
- **Inputs that get past a check.** For each thing that an extension says that the build
  warns about, can an author write an input that gets past the check? Examples are a
  `needextend` that changes a field after a directive renders text from it, and an
  item that links to itself.
- **The model of the specs.** Does a tool that decides what a change touches, or what a
  reader needs, see everything that [README.rst](README.md) says narrows or defines
  an item? These are the item's links, the limits and introductions above it, and the
  READMEs that govern it.
- **Existing sources.** Does a new or stricter check come with a list in `conf.py` of
  each place that the check finds in the sources at that commit, as
  `spec_every_node_allowed` does? Does the build warn about each entry of that list
  that the check no longer finds, so that the fixes of the sources empty the list? Does
  a change to the syntax of the sources, or to what the build renders from them, change
  the affected `.rst` files in the same commit?

Do not hold a change for a problem in text that the change does not touch, when the
change does not make the problem worse. Report that problem for a later change.

<a id="contributing-document-review"></a>

### Document review

The review of a change reads the text that the change edits. A document review asks the
questions for a change to prose about every sentence of whole documents, at each of
these times:

- when the specs of a subsystem start
- before the first pull request of a spec document
- after a change to the structure of a rule document

<a id="contributing-outside-the-specs"></a>

## Outside the specs

This section says where a finding goes that a spec does not state.

- An unfixed security vulnerability is never described in a spec, a commit message, an
  issue or a pull request. Report the vulnerability as `SECURITY.md` says. An
  expectation can state the behavior once the process that `SECURITY.md`
  describes has made the vulnerability public.
- A bug in the daemon becomes a defect in the spec and an issue. The issue uses the
  terms of the repository that owns the code. For example, an issue about swarmkit or
  containerd reproduces with that component and uses the terms of that component.
- A page of the documentation that a later deliberate change made stale gets a fix in
  the docker/docs repository.
- A missing feature ([Defects](authoring.md#authoring-defects) in [authoring.rst](authoring.md)) gets
  a feature request.
- A behavior that a component outside the daemon decides, and that is known only from
  reading the code of that component, gets an issue, not an expectation.

<a id="contributing-starting-a-spec-for-another-subsystem"></a>

## Starting a spec for another subsystem

A spec for another part of the daemon, such as volumes, images or the container
lifecycle, is a spec of a subsystem ([Subsystems](README.md#readme-subsystems) in [README.rst](README.md)). Such a spec shares the model, the schema and the principles of the other
specs. The specs in `src/api/` are the smallest example: a README, one spec document,
and no conventions or rules of their own yet.

While the specs of a subsystem are written, the build relaxes some of its rules for the
documents that `LAX_DOCS` in `conf.py` lists. For such a document, the build does
not fail on any of these rules. Instead, the build reports what each of these rules
finds in `_build/needs/schema_violations.json`:

- a host requirement is needed by an expectation
- a detector is an exact form, pins something or links a rationale
- only a defect narrows or concerns an expectation

Every other rule in `conf.py` fails the build for every document.

In these steps, the *new subsystem* is the subsystem whose specs start. Follow
these steps in this order:

1. **Pick the codes.** Add the subsystem to `SUBSYSTEMS` in `conf.py`, under the
   directory of its specs. Give the code of each spec. For each document of the spec,
   give the code and the title of each area of the document. A code is short. A spec
   code differs from every existing spec code. `conf.py` builds the pattern of IDs
   from these codes. Add each suffix that only the subsystem uses to `SUFFIXES` in
   `conf.py`, with the name of the subsystem, and each abbreviation that only its
   slugs use to its `abbreviations`. [authoring.rst](authoring.md) shows them.
2. **Write the subsystem's authoring document** if its specs need rules that
   [authoring.rst](authoring.md) does not give: `src/<subsystem>/authoring.rst`, as
   [network/authoring.rst](network/authoring.md) does. It holds what
   [Subsystems](README.md#readme-subsystems) in [README.rst](README.md) says an authoring document
   holds, such as the settings that change the subsystem for a container as a whole
   ([Settings that change a container's networking as a whole](network/authoring.md#network-authoring-whole-container-settings) in [network/authoring.rst](network/authoring.md)). Add it to `spec_author_documents` in `conf.py`.
3. **Write the new subsystem's README,** `src/<subsystem>/README.rst`. It states the
   conventions that [Subsystems](README.md#readme-subsystems) in [README.rst](README.md) lists, where
   the subsystem's specs need them. A document shows a list of the subsystem's entry of
   `SUBSYSTEMS` with the `vocabulary` directive and its `subsystem` option, as
   [network/README.rst](network/README.md) does. The build checks that the README
   shows the settings, the vantage points, the `when` settings and the tags of host
   requirements. Add the README to the toctree of [README.rst](README.md). Add the
   authoring document, if there is one, to the toctree of the new subsystem's README.
   List the settings of the subsystem in its entry of `SUBSYSTEMS`, as
   [A new setting](#contributing-a-new-setting) says, and move each of them out of
   `UNRELATED_SETTINGS`.
4. **Choose the vocabularies.** The vantage points, the `when` settings and the tags
   of host requirements of the subsystem's specs come from `OBSERVED_FROM`, `WHEN`
   and `HOSTREQ_TAGS` in `conf.py`. Where no value fits, add one, worded for every
   subsystem. A vocabulary has no value that no spec uses. List the subsystem's values
   under `observed_from`, `when` and `hostreq_tags` in its entry of
   `SUBSYSTEMS`, in the order that its README gives them. Leave out each value that a
   subsystem that it extends lists
   ([The settings that the tools read](#contributing-the-settings-that-the-tools-read)).
5. **Add the documents** to the toctree of the new subsystem's README, from which the
   `spec-documents` directive lists them ([Places that must agree](#contributing-places-that-must-agree)),
   and to `LAX_DOCS`. Each spec document starts with a `scope` directive
   ([The scope directive](authoring.md#authoring-the-scope-directive) in [authoring.rst](authoring.md)). A
   document leaves `LAX_DOCS` once its items meet the rules that `LAX_DOCS` relaxes.
   `LAX_DOCS` is empty again when the pull requests that add the spec merge.
6. **Set up the subsystem's Swarm specs,** where a case of the subsystem needs a Swarm
   ([Cases that need a Swarm](authoring.md#authoring-cases-that-need-a-swarm) in [authoring.rst](authoring.md)). The
   Swarm specs of the subsystem are a subsystem of their own, in
   `src/swarm/<subsystem>/`. Follow steps 1 to 5 for them too. Their entry of
   `SUBSYSTEMS` is `swarm/<subsystem>`, its `extends` names the subsystem and
   `swarm`, and their README goes in the toctree of [Swarm behavior specifications](swarm/README.md) in place of
   that of [README.rst](README.md).
7. **Reuse the principles** ([Principles](authoring.md#authoring-principles) in [authoring.rst](authoring.md)).
8. **Source the requirements** ([Requirements](README.md#readme-requirements) in [README.rst](README.md)). [Requirements, principles and rationales](authoring.md#authoring-requirements-principles-and-rationales) in
   [authoring.rst](authoring.md) says where a requirement or a rationale sits, and
   how the clauses of a requirement are covered. [Link rules](authoring.md#authoring-link-rules) says which
   expectations refine a requirement.
9. **List the host requirements** that the subsystem needs, in full, by the rules of
   [Host requirements](README.md#readme-host-requirements) in the README and [Host requirements](authoring.md#authoring-host-requirements)
   in [authoring.rst](authoring.md). Where the README of the new subsystem is to name
   other documents that host requirements of a spec cover
   ([Hosts on which an expectation applies](README.md#readme-hosts-on-which-an-expectation-applies) in [README.rst](README.md)),
   list them in `hostreqs_cover` of the subsystem's entry of `SUBSYSTEMS`, as the
   comment of `SUBSYSTEMS` in `conf.py` says. A subsystem in the list stands for
   each spec document of the subsystem and of each subsystem whose directory is under
   its directory. Give each subsystem that such a list names a `specs_phrase`, the
   words that name its specs in text. Show the list in that README with the
   `hostreq-coverage` directive ([Places that must agree](#contributing-places-that-must-agree)).
10. **Add roles** to `ROLES` in `ext/spec_roles.py` for inline code that no role
    fits. Where the repository holds the source of truth for the names, add a check of
    them to that file too.
11. **Write the expectations** section by section, as
    [Adding or changing an expectation](#contributing-adding-or-changing-an-expectation) says.

<a id="contributing-the-settings-that-the-tools-read"></a>

## The settings that the tools read

The tools in `tools/` read these settings of `conf.py` without running `conf.py`:

- `READ_AGAINST_LINKS`: the links by which `make diff` lists an added item after
  another added item, in the order in which the links decide
- `INTENDED_PAIR_LINKS`: the links that make two expectations a pair that the rules
  intend, which `tools/redundancy.py` leaves out
- `FORM_LINKS`: the links that make an expectation a form of another, so that
  `tools/redundancy.py` leaves out two forms of one expectation
- `SETTINGS_SOURCES`: the Go packages and structs from which `tools/settings.py`
  reads the daemon settings and the cluster settings
- `SETTINGS_LISTS`, `SUBSYSTEMS` and `UNRELATED_SETTINGS`: how `conf.py`
  classifies each setting, which `tools/settings.py` checks
- `SHARED`: the entry of `SUBSYSTEMS` whose values [README.rst](README.md) lists
  for every subsystem
- `spec_subsystem_vocabulary_fields`: the lists of an entry of `SUBSYSTEMS` whose
  values `tools/settings.py` checks for repeats

`conf.py` assigns each of these settings at its top level, as a literal.
`READ_AGAINST_LINKS`, `INTENDED_PAIR_LINKS` and `FORM_LINKS` are lists of link
names. A tool fails when the value is not a literal, such as a list that `conf.py`
builds from another setting.

Every subsystem extends `SHARED`. An entry of `SUBSYSTEMS` lists no value, in any of
its lists of `SETTINGS_LISTS` or of `spec_subsystem_vocabulary_fields`, that it
lists already or that a subsystem that it extends, directly or not, lists. `make validate` fails (`tools/settings.py`) for such a value.

<a id="contributing-commit-messages"></a>

## Commit messages

The subject of a commit that changes the specs starts with `docs/spec:`. The body says
what the diff cannot: the kinds of change, the rules that the changes apply, and why.
The body states the rules and the reasons in the terms of the specs. The body does not
describe each changed item, since `make diff` lists the changed items for a reviewer.
The body can name an item as an example of a kind of change or of a reason. A large
change to the content of the specs keeps its message to a few paragraphs. The message
names the daemon version that settled a claim.
