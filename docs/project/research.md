# Research

Dune supports Gustavo Dias de Almeida's study *Mitigação de Movimento
Lateral entre Microsserviços por meio de uma Arquitetura Zero Trust*.
Sections 3 and 4 of the TCC describe the objectives and experimental method.

## Research question

How much can service identity and HTTP authorization limit lateral
movement after an attacker gains control of a service with low business
criticality? The study compares the calls the attacker can make with the
[legitimate service dependencies](architecture.md).

## Scenarios

| Scenario | Controls | Expected behavior |
| --- | --- | --- |
| C1 | Kubernetes without Istio or native NetworkPolicy | The baseline has no mesh authorization for internal connections. |
| C2 | Istio Ambient with strict mutual TLS and layer 4 identity policies | The mesh limits connections by workload identity. Layer 4 policies do not check HTTP methods or paths. |
| C3 | Layer 4 identity policies and layer 7 waypoint policies | Protected workloads require waypoint identity. The billing waypoint checks the caller, JWT claims, HTTP method and path. |

All three scenarios use the same application and logical call graph.
The campaign must establish the observed outcomes for each scenario.

## Observations

For each observation, record the scenario, revision, source identity,
target, policy layer, outcome and relevant logs or traces. The TCC
classifies attempts as blocked, partially contained or successful based
on whether they reach the sensitive service. Reconnaissance measures
service and port discovery. Interception measures whether captured
traffic is readable. Mark an observation inconclusive when the available
evidence cannot establish the outcome.

A compromised service can still make calls that its identity permits.
[Service criticality](services.md) explains the impact of those calls.
[End to end flows](flows.md) describes the normal purchase and what the
Hurl checks cover.

The campaign is tracked in [issue 13](https://github.com/charmingruby/dune/issues/13)
and the analysis in [issue 14](https://github.com/charmingruby/dune/issues/14).
