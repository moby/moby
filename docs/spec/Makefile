# Build, check and format the behavior specifications.
#
# The specs are Sphinx-Needs documents in src/. The Markdown files in this
# directory and its subdirectories are generated from them, at the paths of
# their sources (src/network/x.rst gives network/x.md). Every target other than
# help and image runs in a container built from the Dockerfile in this
# directory, so that it uses the pinned toolchain.

DOCKER ?= docker
BUILDX ?= $(DOCKER) buildx

# The shell gives the path: $(abspath) splits a path that holds a space.
REPO_DIR := $(shell cd ../.. && pwd)
SPEC_PATH := docs/spec
# The repository's common Git directory. The Git directory that a linked worktree refers to is
# outside REPO_DIR, so it is mounted at its own path in the container: without it, git cannot read
# the checkout, and the build cannot tell which paths git tracks.
GIT_COMMON_DIR := $(shell git -C "$(REPO_DIR)" rev-parse --path-format=absolute --git-common-dir 2>/dev/null)
# The toolchain image of this checkout. Each checkout has its own, so that a run never uses the
# toolchain that another checkout, with other pins, built at the same time.
IMAGE := moby-specs-$(shell printf '%s' "$(REPO_DIR)" | cksum | cut -d ' ' -f 1)

BASE_BRANCH ?= master
HEAD_REV ?= HEAD
DIFF_FLAGS ?=

# --init forwards Ctrl-C to the command: a shell that runs as PID 1 ignores it.
# PYTHONDONTWRITEBYTECODE keeps the __pycache__ directories of src/ext and tools out of the checkout.
DOCKER_RUN_OPTS := --rm --init -u "$$(id -u):$$(id -g)" -e HOME=/tmp -e PYTHONDONTWRITEBYTECODE=1 \
	-e GIT_CONFIG_COUNT=1 -e GIT_CONFIG_KEY_0=safe.directory -e GIT_CONFIG_VALUE_0="*" \
	-v "$(REPO_DIR):/src" $(if $(GIT_COMMON_DIR),-v "$(GIT_COMMON_DIR):$(GIT_COMMON_DIR)") \
	-w /src/$(SPEC_PATH)
DOCKER_RUN := $(DOCKER) run $(DOCKER_RUN_OPTS) $(IMAGE)

SOURCES := $(shell find src -name "*.rst" | sort)
# -E reads every document again, so that each run repeats every warning.
SPHINX := sphinx-build -W --keep-going -E -q src
# The Python that make test and make validate lint, and that make fmt formats.
LINTED := src/ext src/conf.py tools tests

# Build the Markdown into _build/markdown.
MD_BUILD := $(SPHINX) -b markdown _build/markdown
# The generated Markdown files, in _build/markdown and in this directory.
MD_BUILT := cd _build/markdown && find . -name "*.md" | sort
# Only a file that starts with the comment that "make md" writes is generated: "make md" leaves
# other Markdown files alone. .gitattributes marks every Markdown file under docs/spec as
# generated, so hand-written Markdown does not belong here.
MD_HERE := find . -path ./_build -prune -o -path ./src -prune -o -path ./tests -prune -o -path "./.*" -prune -o -name "*.md" -print | \
	xargs -r awk "FNR == 1 && /^<!-- Code generated from src\// { print FILENAME } { nextfile }" | sort

.DEFAULT_GOAL := help

.PHONY: help
help: ## show this help
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-10s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: image
image: ## build the toolchain image
	$(BUILDX) build --load -t "$(IMAGE)" .

.PHONY: html
html: image ## build the HTML specs into _build/html
	$(DOCKER_RUN) $(SPHINX) -b html _build/html

.PHONY: test
test: image ## lint the tooling, and test it: that each check reports a broken item, the Markdown rendering, make diff's comparison, and that the tests run every statement of the extensions
	$(DOCKER_RUN) sh -c 'ruff check --no-cache $(LINTED) && export COVERAGE_FILE=$$(mktemp -d)/data && python3 -m coverage run -m unittest discover -s tests && python3 -m coverage combine -q && python3 -m coverage report'

.PHONY: golden
golden: image ## write the Markdown of the test fixture's tests/golden documents, which make test compares
	$(DOCKER_RUN) python3 tests/test_build.py --golden

.PHONY: needs
needs: image ## build _build/needs/needs.json
	$(DOCKER_RUN) $(SPHINX) -b needs _build/needs

.PHONY: fmt
fmt: image ## format the specs and the Python tooling in place
	$(DOCKER_RUN) sh -c 'docstrfmt -p pyproject.toml $(SOURCES) && ruff format --no-cache $(LINTED)'

.PHONY: md
md: image ## generate the Markdown specs in this directory and its subdirectories
	$(DOCKER_RUN) sh -c 'rm -rf _build/markdown && $(MD_BUILD) && \
		for f in $$($(MD_HERE)); do [ -e "_build/markdown/$$f" ] || rm "$$f"; done && \
		for f in $$($(MD_BUILT)); do mkdir -p "$$(dirname "$$f")" && cp "_build/markdown/$$f" "$$f" || exit 1; done'

.PHONY: validate
validate: image ## check that the specs build without warnings, are formatted, that the Python tooling passes ruff, match the Markdown, classify every setting, and list each vocabulary value of a subsystem once
	$(DOCKER_RUN) python3 tools/settings.py check; rc=$$?; [ $$rc -eq 0 ] || { [ $$rc -ne 1 ] || \
		echo "conf.py's classification of the daemon and cluster settings does not match the sources, or a subsystem lists a vocabulary value twice or again after a subsystem that it extends: see contributing.rst." >&2; exit 1; }
	$(DOCKER_RUN) sh -c 'rm -rf _build/markdown && $(MD_BUILD)' || \
		{ echo "The specs do not build without warnings: fix the warnings above." >&2; exit 1; }
	$(DOCKER_RUN) sh -c 'ruff check --no-cache $(LINTED) && ruff format --no-cache --check $(LINTED)' || \
		{ echo "The Python tooling does not pass ruff: fix what ruff check reports, and run ruff format." >&2; exit 1; }
	$(DOCKER_RUN) bash -c 'docstrfmt -p pyproject.toml --check $(SOURCES) && \
		diff -u <($(MD_HERE)) <($(MD_BUILT)) && \
		for f in $$($(MD_BUILT)); do diff -u "$$f" "_build/markdown/$$f" || exit 1; done' || \
		{ echo "The specs are not formatted, or the generated files are not up to date: run make fmt md and commit the result." >&2; exit 1; }

# make diff compares commits, so a change is reported once it is committed. BASE, HEAD_REV and
# DIFF_FLAGS are passed to needs_diff.py as arguments, which no shell in the container parses.
.PHONY: diff
diff: image ## report the items that changed between the commits BASE (default: the merge base of HEAD_REV with BASE_BRANCH, master) and HEAD_REV (default: HEAD)
	@base="$(BASE)"; [ -n "$$base" ] || base="$$(git -C "$(REPO_DIR)" merge-base "$(HEAD_REV)" "$(BASE_BRANCH)")" || exit 1; \
	$(DOCKER_RUN) python3 tools/needs_diff.py --repo /src --project $(SPEC_PATH)/src --sphinx-build sphinx-build \
		$(DIFF_FLAGS) -- "$$base" "$(HEAD_REV)"
