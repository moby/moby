######################################
 Engine API behavior of every request
######################################

.. scope::
    :incomplete:

    the behavior of the Engine API that is the same for every request, such as the
    status of a refused request.

.. _api-common-requirements:

**************
 Requirements
**************

.. req:: A refused request responds with a 4xx status
    :id: REQ-API-ERROR-STATUS
    :source_kind: api
    :source: api/openapi.yaml: the 4xx responses of every operation, https://docs.docker.com/reference/api/engine/version-history/#v131-api-changes, https://docs.docker.com/engine/release-notes/prior-releases/#1120-2016-07-28, https://docs.docker.com/engine/release-notes/18.09/#18091, https://docs.docker.com/engine/release-notes/19.03/#19033, https://docs.docker.com/engine/release-notes/25.0/#2500, https://docs.docker.com/engine/release-notes/25.0/#2501, https://docs.docker.com/engine/release-notes/28/#2800

    A request that the daemon refuses, because of its parameters or the state of the
    objects that it names, responds with a 4xx status. The exception is a refusal that
    another requirement promises status 501 for, such as an ingress network with a
    multi-host driver other than overlay.
