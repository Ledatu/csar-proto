## Ordered account admission policy — source only

`csar/config/v1.AccountScopeAnyOf` carries explicit policy_version1 and an ordered
scope list for account admission. CSAR owns bounded validation, exact issuer echo
checks and coordinator/router preservation capability; message/unknown-field
retention alone is not semantic compatibility. It creates no permission or
resource authority, has no application scope/profile/URL defaults, and does not
alter earlier wire fields. Compatible receivers must precede policy activation.

# csar-proto Agent Summary

## W1 audit identity wire (source only)

AuditEvent fields 15–19 add optional caller/origin identity and operation/trace
correlation. Fields 1–14 and Actor remain unchanged. Upgrade receivers/storage
before producers; protobuf unknown-field preservation alone does not upgrade
old service adapters. Legacy events keep absent identity rather than guessing it.

## Role In Prod
`csar-proto` is the source of truth for CSAR gRPC API definitions and generated Go stubs. In prod today it backs the authz service/authn client path and carries the forward-compatible notify ingest contract. It is the only place where new gRPC contracts should live.

## Runtime Entry Points
- `csar/authz/v1/*.proto` defines the authz service and messages.
- `csar/notify/v1/*.proto` defines the notification ingest service and messages.
- Generated Go code under the matching package paths is consumed by downstream services.
- `buf generate` is the canonical regeneration path.

## Trust And Auth Model
- This repo does not run a service by itself; it defines wire contracts for shared gRPC APIs.
- Any authn/authz behavior changes here are security-sensitive because they change the on-wire API used by the router and downstream services.

## Critical Flows
- `csar/credential/v1` defines trusted-router upstream-401 reports with exact ref,
  opaque version and value fingerprint. No token is included; servers must enforce
  router authentication and rotation ordering. Reports do not authorize replay
  or credential generation.
- `CheckAccess` request/response contracts.
- Role, permission, and assignment management RPC shapes.
- Forward-compatible notify ingest request/response contracts.
- Generated client/server stubs that downstream modules compile against.
- `csar/audit/v1/AuditEvent.id` is additive field 14 carrying a stable event UUID;
  omitted by legacy producers. Consumers must upgrade before relying on replay
  deduplication; earlier consumers do not persist this field.

## Dependencies
- `buf` for linting and generation.
- `protoc` with Go and gRPC plugins if generation is done manually.
- Downstream consumers: `csar-authz` server, `csar-authn` client, notify producers/consumers as they adopt gRPC, and any future service that calls shared proto APIs.

## Config And Secrets
- No runtime config or secrets live here.
- Schema changes are the sensitive artifact; they must be coordinated with downstream consumers and router config expectations.

## Audit Hotspots
- A proto change is a blast-radius event: downstream modules may need regeneration and retesting.
- Do not duplicate authz proto definitions in service repos; keep the contract centralized here.

## First Files To Read
- `README.md`
- `csar/authz/v1/authz.proto`
- `csar/notify/v1/notify.proto`
- Any generated Go package under `csar/authz/v1`
- Any generated Go package under `csar/notify/v1`
- `buf.yaml` and `buf.gen.yaml` if regeneration behavior needs to change

## DRY / Extraction Candidates
- All new gRPC API definitions for the ecosystem belong here, not in service repos.
- Shared message shapes should be consolidated here before being copied into application code.

## Required Quality Gates
- `buf lint`
- `buf generate`

`csar/throttle/v1.RequestQuota` defines rolling request caps for coordinator
traffic policies. CSAR owns enforcement and capability negotiation; workers use
its retry headers. Limits, scope keys and windows survive configuration transport.

## Explicit response-compression policy (source only)

csar/config/v1.ResponseCompression carries passthrough/gzip plus a bounded gzip
decision prefix. Absent messages inherit receiver configuration; an existing
encoded upstream body is never recompressed. Receivers validate and advertise
preservation capability before coordinators send an explicit policy. This adds
no RPC or client-protocol version and changes no request/retry behavior.
