# Service criticality

Criticality describes the impact of a service being compromised in the
experiment. It reflects the data and operations the service owns, its role
in the call graph and the privileges it holds. It is a qualitative
classification for Dune, rather than a universal rating of these service
names.

| Service | Criticality | Responsibility | Rationale |
| --- | --- | --- | --- |
| `ticket` | Low business criticality, with a sensitive capability | Owns lot prices and the reservation, payment and confirmation state | It is the entry point selected for the compromise scenario. It holds a token that permits charge creation at billing, so its compromise can still have financial consequences. |
| `notification` | Low, intermediate in the call graph | Registers a confirmation and stores a snapshot of the customer's name and email | It bridges ticket and customer. It handles personal data and can read a customer record, but does not own the customer registry or financial operations. |
| `customer` | High | Owns customer names, emails and documents | Unauthorized reads expose personal information. Notification needs a narrow lookup to build a confirmation. |
| `billing` | High | Owns charges and refunds | Unauthorized financial operations can change payment state. Ticket needs charge creation only; refund and charge reads are outside its granted capability. |

## Supporting components

The JWT issuer and its signing key are security sensitive infrastructure.
A compromised signing key would undermine the trust placed in issued tokens.
The issuer is outside the four business services rated above. Each service's
PostgreSQL instance contains data belonging to that service and should be
protected according to that data's sensitivity.

The `threat` application is currently a scaffold. It is not the service
selected as the initial compromised workload for the primary experiment.

## Residual risk

A compromised ticket process can use permissions it already holds. In C3,
the billing policy permits a correctly identified ticket caller with a valid
JWT for `charge:create` to submit `POST /v1/charges`. That permission does
not grant refunds or charge reads. Service identity and method restrictions
alone cannot establish whether an otherwise permitted purchase was intended
by a real customer.
