# syntax=docker/dockerfile:1

# Toolchain for building, checking and formatting the behavior specs.
#
# The base image is pinned by digest, and the Debian packages come from the Debian snapshot that
# the base image was built from (its /etc/apt/sources.list.d/debian.sources names it), so that a
# rebuild gives the same toolchain. Update PYTHON_DIGEST and DEBIAN_SNAPSHOT together, and the
# package versions with them. GO_VERSION is the Go version of the repository's Dockerfile, and
# GOLANG_DIGEST the digest of its golang image: update them together. make test fails when
# GO_VERSION differs from the repository Dockerfile's, and the go-sources stage fails when the Go of
# the GOLANG_DIGEST image is not GO_VERSION (the digest, not the tag, selects the image).

ARG PYTHON_VERSION=3.13
ARG BASE_DEBIAN_DISTRO=trixie
ARG PYTHON_DIGEST=sha256:168d3a5d10f2152f8e8d77b6843ac82c22a846cfefeef7afdf9aa630404e82a7
ARG DEBIAN_SNAPSHOT=20261123T000000Z
ARG GIT_VERSION=1:2.47.3-0+deb13u1
ARG GO_VERSION=1.27.5
ARG GOLANG_DIGEST=sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c

# tools/go-sources, which reads the daemon's Go sources for ext/go_sources.py: the fields of its
# structs, the flags of dockerd, the iptables and nftables names that libnetwork creates, and its
# string literals.
FROM golang:${GO_VERSION}-${BASE_DEBIAN_DISTRO}@${GOLANG_DIGEST} AS go-sources
ARG GO_VERSION
WORKDIR /go-sources
COPY tools/go-sources/ .
RUN { test "$(go env GOVERSION)" = "go${GO_VERSION}" \
        || { echo "GOLANG_DIGEST gives $(go env GOVERSION), not go${GO_VERSION}: update it" >&2; exit 1; }; } \
    && test -z "$(gofmt -l .)" && go vet ./... && CGO_ENABLED=0 go build -trimpath -o /spec-go-sources .

# The base, with the Debian packages: requirements.txt is generated in it.
FROM python:${PYTHON_VERSION}-slim-${BASE_DEBIAN_DISTRO}@${PYTHON_DIGEST} AS base
ARG DEBIAN_SNAPSHOT
ARG GIT_VERSION
# A snapshot's Release files expire: their date is the snapshot's, not today's.
RUN printf 'APT::Snapshot "%s";\nAcquire::Check-Valid-Until "false";\n' "${DEBIAN_SNAPSHOT}" \
        > /etc/apt/apt.conf.d/50snapshot \
    && apt-get update \
    && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends "git=${GIT_VERSION}" \
    && rm -rf /var/lib/apt/lists/*

FROM base
COPY requirements.txt /tmp/requirements.txt
RUN pip install --no-cache-dir -r /tmp/requirements.txt
COPY --from=go-sources /spec-go-sources /usr/local/bin/spec-go-sources
WORKDIR /src
