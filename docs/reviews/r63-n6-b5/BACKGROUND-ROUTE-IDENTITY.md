# N-6 B-5 background route identity audit

Audit anchor: `866d4c5a` (implementation) plus `f1aedbc8` (permanent regression). Source identity means an authenticated Agent ID, not an `Envelope.From` string or a current endpoint lookup.

| Producer / route family | Identity source or reason it does not apply |
| --- | --- |
| `handleSessionEventEnvelopeContext` → `ingestWithSourceAgentID` → AMR worker → failure notice | Authenticated `sessionClient.metricsAgentID` captured on ingress and frozen in `amrRouteJob`; carried through worker context. Exact key/session binding is checked in `routeToSession`; no endpoint re-lookup. |
| `serveSession` normal WS envelope, `routeL2Target`, legacy dispatch, security operations, mirror commands, selector routes | Authenticated live `sessionClient` context; `routeToSession` resolves the client from that context and validates source binding. |
| IPC send body in `routeIPCSendBodyAMR` | Synchronous call on the authenticated WS handler context; same client context remains available. |
| `handleConfirmedOutbound` and `handleRecoverableOutbound` receipts/recovery | Authenticated sending `sessionClient`; recovery additionally carries durable outbound intent sender ID. |
| `routeSubAgentEnvelope` | Authenticated sub-agent context plus negotiated root identity; `routeToSession` uses the established root route identity and generation checks. |
| `HandleTaskBlockers` and task dispatch/lock/blocker notification workers | Blocker credential is authenticated for inbound Agent actions. Hub-generated wake/notice envelopes have no Agent author, so Agent source identity is not applicable. |
| Console spec agent review, inference assist, PM flow, and presplit | Console principal is the actor; routed request is Hub-authored (`systemAddress`). Agent source identity is not applicable; result callbacks enter via authenticated Agent session context. |
| Coordinate review | Hub review-service response is Hub-authored; no authenticated Agent sender exists. Agent source identity is not applicable. |
| Feishu sticky and Feishu sync selectors | Feishu sender is an external channel identity, not an Agent identity; no Agent source ID applies. |
| Capability-pending expiry / `finishCapabilityPendingDelivery` | Hub-generated delivery status. The original sender is stored as delivery correlation data, but the status event is system-authored; no Agent source identity applies. |
| Terminal input, resize, refresh and view-service input | Authenticated view principal / terminal capability authorizes the action. The envelope is Hub-authored and represents a human/view action, not an Agent-authored message. |
| View mention route | Authenticated console principal is retained in request metadata; the Hub authors the routed mention. No Agent sender identity applies. |
| Internal view retry | Reconstructs the persisted original delivery under the authenticated internal service request; its source metadata comes from the durable original envelope, not a same-name endpoint lookup. |
| Admin session mirror control (`internal/admin/admin.go`) | Authenticated administrator control action; Hub-authored control envelope, so Agent source identity is not applicable. |
| File relay | No file-relay path calls `RouteEnvelope` or `routeToSession`; file transfer uses its dedicated authenticated session/file service path. |
| MCP / IPC producers | IPC Agent sends are covered by the authenticated synchronous WS context above. MCP service-generated routes are Hub-authored; no Agent source identity applies unless the request enters through an authenticated Agent session, in which case the live client context is retained. |

The audit found no other worker-created context that needs an Agent source ID. In particular, the AMR queue was the only authenticated Agent-origin path that crossed into a background worker and then created a fresh context before routing. The permanent regression exercises replacement at both queue-to-terminal-ACK and notice-to-history-projection boundaries. Its missing-ingress-identity mutation fails both business assertions; restoring the captured identity passes both.
