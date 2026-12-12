prefix = /usr/local
mandir = $(prefix)/man
INSTALL = install
INSTALL_DATA = ${INSTALL} -m 644

# By default, the man pages are generated using a copy of go-md2man built from
# the vendored sources in this directory. This behavior can be overridden by
# setting the GO_MD2MAN variable to the name/path of an existing go-md2man
# binary.
# Override GEN_MANPAGE to use a pre-built generator binary, or DOCKERD_REF to
# point to an alternate dockerd reference Markdown file.
GO_MD2MAN ?= .build/go-md2man
GEN_MANPAGE ?= .build/gen-manpage
DOCKERD_REF ?= ../docs/reference/dockerd.md

ALL_PAGES := $(wildcard *.*.md)

# Determine which manual sections we are generating pages for
# by isolating the last part of the filename before the extension
# and eliminating duplicates.
man_section = $(lastword $(subst ., ,$(1)))
sections := $(sort 8 $(foreach page,$(ALL_PAGES:.md=),$(call man_section,$(page))))

# Dynamically generate pattern rules for each manual section
# so make knows how to build a target like man8/dockerd.8.
define MANPAGE_template
man$(1)/%.$(1): %.$(1).md $(if $(filter .build/go-md2man,$(GO_MD2MAN)),.build/go-md2man) | man$(1)
	$(GO_MD2MAN) -in $$< -out $$@
endef
$(foreach sec,$(sections),$(eval $(call MANPAGE_template,$(sec))))

# Default target: build all man pages.
.PHONY: all
all: man8/dockerd.8 $(foreach page,$(ALL_PAGES:.md=),man$(call man_section,$(page))/$(page))

man8/dockerd.8: .build/dockerd.8.md $(if $(filter .build/go-md2man,$(GO_MD2MAN)),.build/go-md2man) | man8
	$(GO_MD2MAN) -in $< -out $@

.build/dockerd.8.md: $(DOCKERD_REF) $(if $(filter .build/gen-manpage,$(GEN_MANPAGE)),.build/gen-manpage) | .build
	$(GEN_MANPAGE) -in $(DOCKERD_REF) -out $@

# Target for creating the man{1..8} directories and .build directory as needed.
.PRECIOUS: man% .build
man%:
	mkdir -p $@
.build:
	mkdir -p $@

.PHONY: install
install: all
	@set -ex; \
	for sec in $(sections); do \
		$(INSTALL) -d $(DESTDIR)$(mandir)/man$$sec && \
		$(INSTALL_DATA) man$$sec/* $(DESTDIR)$(mandir)/man$$sec; \
	done

.PHONY: test
test:
	GO111MODULE=auto go test -mod=vendor -count=1 -v ./gen-manpage/...

.build/go-md2man: go.mod go.sum | .build
	GO111MODULE=auto go build -mod=vendor -o $@ github.com/cpuguy83/go-md2man/v2

.build/gen-manpage: $(filter-out %_test.go,$(wildcard gen-manpage/*.go)) go.mod go.sum | .build
	GO111MODULE=auto go build -mod=vendor -o $@ ./gen-manpage

.PHONY: clean
clean:
	rm -rf man* .build
