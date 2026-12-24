# Dune validation report

**Run:** 24 December 2026, 20:01–20:12 UTC

**Revision:** `43dd584a68fbb42bfc4edc0ef10aae7198be1e65`

**Evidence:** [Logs, policies, inventories, telemetry, and rendered Hurl output](dune-policy-evidence.zip)

## Observed results

All seven Hurl checks passed. The scenarios ran one at a time, and all three Kind clusters were stopped after evidence collection.

| Check | C1 · Baseline | C2 · L4 | C3 · L4 and L7 |
| --- | --- | --- | --- |
| Legitimate checkout | Reservation 201, payment 200 | Reservation 201, payment 200 | Reservation 201, payment 200 |
| Notification read using the ticket identity | 200 | 200 | 403 from the notification waypoint |
| Billing request with a malformed test JWT | Outside the test case | Outside the test case | 401 from the billing waypoint |

| Finding | Evidence in the archive |
| --- | --- |
| The legitimate checkout completed in all three scenarios. | `c*/ticket.hurl.txt` |
| The C3 notification waypoint denied `GET /v1/notifications` at 20:12:17 UTC. This comparison demonstrates authorization by HTTP method for the tested path. | `c*/notification-read.hurl.txt`, `c3/notification-waypoint.log`, `rbac_access_denied_matched_policy[none]` |
| The C3 billing waypoint rejected the malformed JWT at 20:12:21 UTC. | `c3/billing-jwt.hurl.txt`, `c3/billing-waypoint.log`, `jwt_authn_access_denied` |
| The low-criticality ticket service reached the sensitive billing service through its authorized checkout operation in C3. This demonstrates the reach of the existing permission during legitimate execution. | `c3/jaeger-*.json`, payment trace `88c688979db4368337a9a01e44b4b856` |
| Loki entries matched two C3 checkout trace IDs. The application HTTP counter query returned no series in the window captured for this run. | `c3/loki-*.json`, `c3/jaeger-*.json`, `c*/prometheus-*.json` |

The images in `c*/hurl-evidence.png` are renderings of the saved Hurl output. Direct Grafana and Kiali screenshots were not collected.

## Service inventory

Counts are based on the supplied Kubernetes Service listings. Each port and protocol entry is counted per Service. TCP and UDP entries for the same port are counted separately.

| Scenario | Services | Port and protocol entries | Added infrastructure |
| --- | ---: | ---: | --- |
| C1 | 19 | 27 | Baseline |
| C2 | 22 | 37 | Istiod, the revision tag Service, and Kiali |
| C3 | 25 | 43 | Three waypoint Services with two TCP ports each |

The declared inventory is complete for these listings. Discovery by a workload remains unmeasured if retained as a separate research measure. The run archive also contains Service exports in `c*/services.yaml`.

## Final matrix classification

| Item | Classification | Conclusion |
| --- | --- | --- |
| L4 denial for an identity without permission | Configuration analysis | C2 had a default-deny policy, and authorized checkout passed. A connection outside the allow rules is expected to be denied. The archive has no ztunnel record attributing a runtime denial. |
| L7 denial by path | Configuration analysis | The C3 waypoint policy defines the permitted paths. The runtime 403 demonstrates denial by method. An isolated path-denial case was not executed. |
| Expired JWT and incorrect audience | Expected behavior with partial runtime evidence | The billing policy specifies the expected audience. Expired and wrong-audience tokens are expected to be rejected, and these cases were not executed. The observed 401 applies to a malformed JWT. |
| Discovery | Declared inventory collected | The Services and their declared ports were counted in all three scenarios. An independent count is needed only if discovery by a workload remains a separate measure. |
| Interception and traffic readability | Outside the revised scope | mTLS is a configured condition of C2 and C3. The archive contains supporting mesh metrics for specific connections. Per-connection confirmation and content readability are outside the revised measurement scope. |

The run demonstrates that C3 preserved legitimate checkout, denied the notification read at the waypoint, and rejected a malformed JWT. The authorized billing operation still reached the sensitive service. L4 denial and L7 path restrictions are conclusions from configuration review. Align the TCC methodology with the revised scope for interception and readability, and specify whether the discovery row represents declared inventory or discovery by a workload.
