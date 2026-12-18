# Dune

Dune is a controlled, reproducible research environment for studying how
Zero Trust controls can limit lateral movement between microservices on
Kubernetes. Lateral movement happens when an attacker compromises one service
and uses its access to reach other services or data.

The experiment starts with a compromised service of low criticality. It
examines how much access the attacker retains as controls are added through
Istio. Zero Trust means that a service's presence inside the network does
not automatically grant it access to other services. Each interaction is
subject to explicit access rules.

The research compares a Kubernetes baseline with controls based on service
identity at the connection level (L4), then adds rules for individual HTTP
requests, such as their method and path (L7). A further scenario examines
whether direct access to a service can bypass those request-level rules.

Dune supports repeatable attacks to compare which attempts are blocked, how
far an attacker can reach, what activity can be observed, and which gaps
remain. The goal is to measure the contribution and limits of each control
under the same experimental conditions.

## HTTP contracts

The Go module in [api/](api/go.mod) contains the shared request and response
types. The OpenAPI documents are in [api/openapi/](api/openapi/). Each service
imports `github.com/chairmanruby/dune/api` through a local module replacement.

## Local cluster

With Docker, Kind, kubectl, Task, OpenSSL and Istio 1.31.0 installed, run
`task up` to provision the complete stack. Use `task status` to inspect it
and `task down` to delete the cluster and its data. See [infrastructure](k8s/README.md)
for the startup sequence and token refresh.
