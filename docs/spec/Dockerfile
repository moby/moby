# syntax=docker/dockerfile:1

# Toolchain for building, checking and formatting the behavior specs.
#
# The base image is pinned by digest, and the Debian packages come from the Debian snapshot that
# the base image was built from (its /etc/apt/sources.list.d/debian.sources names it), so that a
# rebuild gives the same toolchain. Update PYTHON_DIGEST and DEBIAN_SNAPSHOT together, and the
# package versions with them.

ARG PYTHON_VERSION=3.13
ARG BASE_DEBIAN_DISTRO=trixie
ARG PYTHON_DIGEST=sha256:168d3a5d10f2152f8e8d77b6843ac82c22a846cfefeef7afdf9aa630404e82a7
ARG DEBIAN_SNAPSHOT=20261123T000000Z
ARG GIT_VERSION=1:2.47.3-0+deb13u1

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
WORKDIR /src
