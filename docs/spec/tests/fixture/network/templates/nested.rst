###################
 A nested document
###################

A document in a subdirectory of a subsystem is a spec like any other, held to every rule unless
LAX_DOCS lists it.

.. expectation:: A detector in a nested document that does not say what it detects
    :id: NET-TEST-NESTED
    :observed_from: api
    :depends_on: none
    :platforms: linux

A :dfn:`fixture author word` is a word for the authors of the fixture.

A rule for authors: an expectation of a nested document holds only where its document says so. The
build does not check a document for authors for an unmarked limit.
