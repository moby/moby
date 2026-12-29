<!-- Code generated from src/api/api-common.rst by "make md". DO NOT EDIT. -->

# Engine API behavior of every request

Scope: the behavior of the Engine API that is the same for every request, such as the
status of a refused request.

This document is not yet complete.

<a id="api-common-requirements"></a>

## Requirements

<a id="REQ-API-ERROR-STATUS"></a>

**Requirement REQ-API-ERROR-STATUS**: A refused request responds with a 4xx status

*Source kind:* api · *Source:* api/openapi.yaml: the 4xx responses of every operation; https://docs.docker.com/reference/api/engine/version-history/#v131-api-changes; https://docs.docker.com/engine/release-notes/prior-releases/#1120-2016-07-28; https://docs.docker.com/engine/release-notes/18.09/#18091; https://docs.docker.com/engine/release-notes/19.03/#19033; https://docs.docker.com/engine/release-notes/25.0/#2500; https://docs.docker.com/engine/release-notes/25.0/#2501; https://docs.docker.com/engine/release-notes/28/#2800

*Refined by:* [NET-API-CREATE-DUPLICATE-NAME](../network/network-common.md#NET-API-CREATE-DUPLICATE-NAME), [SWARM-INGRESS-ABSENT-PUBLISH](../swarm/network/swarm-networking.md#SWARM-INGRESS-ABSENT-PUBLISH), [SWARM-INGRESS-DUPLICATE](../swarm/network/swarm-networking.md#SWARM-INGRESS-DUPLICATE), [SWARM-SCOPED-NAME-CONFLICT](../swarm/network/swarm-networking.md#SWARM-SCOPED-NAME-CONFLICT) · *Violated by:* [IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500](../network/ipvlan-networking.md#IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500), [SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-CHURN-DELETE-CTR-START-REFUSED-HTTP500), [SWARM-OVL-ATTACH-FAILURE-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-OVL-ATTACH-FAILURE-TIMEOUT), [SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-IN-USE-HTTP500), [SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED](../swarm/network/swarm-networking.md#SWARM-OVL-STATIC-ADDRESS-OUTSIDE-UNATTACHED), [SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500](../swarm/network/swarm-lifecycle.md#SWARM-SCALE-UNALLOCATABLE-CTR-START-HTTP500), [SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT](../swarm/network/swarm-networking.md#SWARM-SCOPED-ATTACH-HOST-DRIVER-TIMEOUT)

A request that the daemon refuses, because of its parameters or the state of the
objects that it names, responds with a 4xx status. The exception is a refusal that
another requirement promises status 501 for, such as an ingress network with a
multi-host driver other than overlay.

*End of requirement REQ-API-ERROR-STATUS*
