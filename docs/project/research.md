# Research

Dune supports the study *Mitigação de Movimento Lateral entre
Microsserviços por meio de uma Arquitetura Zero Trust* by Gustavo Dias de
Almeida. The study describes the threat model, scenarios and observation
criteria in sections 3 and 4 of the TCC.

## Question

How much can service identity and request authorization limit lateral
movement after compromise of a low criticality service? The experiment
compares access beyond the legitimate call graph and the events that remain
observable.

## Scenarios

| Scenario | Controls | Expected distinction |
| --- | --- | --- |
| C1 | Kubernetes baseline without Istio or native NetworkPolicy | Internal reachability has no mesh authorization. |
| C2 | Istio Ambient, strict mTLS and L4 identity policies | Connections are constrained by workload identity. HTTP methods and paths are not enforced at L4. |
| C3 | L4 identity policies and L7 waypoint policies | Protected services require waypoint identity. The billing waypoint checks the caller, JWT claims, method and path. |

The scenarios retain the same business application and logical call graph.
The table describes configured controls and expectations. Actual outcomes
must be established by the research campaign. See the
[scenario guides](../../scenarios/README.md) for deployment and access.

## Observations

Record the scenario, revision, source identity, target, policy layer, outcome
and relevant logs or traces for each observation. The TCC distinguishes
blocked, partially contained and successful outcomes by whether the
sensitive service was reached. Reconnaissance and traffic readability have
their own measures. A lack of evidence can leave an observation inconclusive.

An allowed call made with the compromised service's legitimate identity is
a residual risk. The [service classification](services.md) explains why
billing and customer are sensitive in this experiment. The
[validation flows](flows.md) describe the normal application path and the
limits of the current Hurl checks.

The campaign is tracked in [issue 13](https://github.com/charmingruby/dune/issues/13)
and the analysis in [issue 14](https://github.com/charmingruby/dune/issues/14).
