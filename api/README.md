# HTTP API calls

Each Hurl file documents one operation on a local Dune business service. The
request defines its service URL and inputs in `[Options]`. Open the file and
replace sample IDs with IDs from your local data when needed.

| Service | Default URL | Calls and prerequisites |
| --- | --- | --- |
| Ticket | `http://localhost:4000` | [Calls](ticket/) · [setup and checkout prerequisites](../docs/services/ticket.md) |
| Billing | `http://localhost:4001` | [Calls](billing/) · [setup and charge prerequisites](../docs/services/billing.md) |
| Customer | `http://localhost:4002` | [Calls](customer/) · [setup and customer prerequisites](../docs/services/customer.md) |
| Notification | `http://localhost:4003` | [Calls](notification/) · [setup and customer prerequisites](../docs/services/notification.md) |

From the repository root, install Hurl and hurlfmt, start the required services
as described in their guides, and run the call you want.

```sh
hurl api/customer/get-customer-v1.hurl
task api:check
```

The calls use local service URLs. For Kubernetes deployments, follow the
configured access policies and use the [scenario documentation](../scenarios/README.md).
Scenario requests cover end-to-end flows with their own setup and checks.

Update the matching Hurl file when an HTTP contract changes. Keep each file
independent, with a single request and local inputs. Put setup and prerequisites
in the service guide. Never store credentials in examples.
