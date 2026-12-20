# Service criticality

Dune rates each business service by the impact of its compromise. The
rating considers the data it owns, the operations it performs and the
permissions it holds in the experiment.

| Service | Criticality | Reason |
| --- | --- | --- |
| `ticket` | Low business criticality | It owns lot prices and ticket state. The experiment uses it as the initial compromised service. Its billing token permits charge creation, so compromise can still have financial consequences. |
| `notification` | Low, intermediate in the call graph | It reads a customer record and stores the name and email with the confirmation. It has access to personal data but owns neither the customer registry nor charges. |
| `customer` | High | It owns customer names, emails and documents. Unauthorized reads can expose personal information. |
| `billing` | High | It owns charges and refunds. Unauthorized operations can change payment state. Ticket has permission to create charges and lacks permission to read charges or issue refunds. |

## Supporting components

The JWT issuer and its signing key are sensitive infrastructure. The key
signs the tokens that billing trusts. Each PostgreSQL instance contains
the data of its corresponding service.

The `threat` application is currently a scaffold. The primary experiment
uses ticket as the initial compromised workload.

## Residual risk

In C3, billing accepts charge creation from the ticket identity with a
valid JWT carrying `charge:create`. A compromised ticket process can
make that permitted request. The policy cannot establish whether a real
customer intended the purchase.
