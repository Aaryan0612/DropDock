# Technical Plan — <Feature Name>

**Spec:** <path>  
**Status:** Draft | In review | Approved  
**Owner:** <Name/team>  
**Last updated:** YYYY-MM-DD

## 1. Repository findings

- Relevant modules/files:
- Existing behavior and constraints:
- Existing conventions to preserve:
- Available commands and test coverage:

## 2. Proposed design

<Describe the smallest design that satisfies the approved spec.>

### Components and responsibilities

| Component | Responsibility | Inputs/outputs | Owner/files |
|---|---|---|---|
| <Component> | <Responsibility> | <Contract> | <Paths> |

### Data model and persistence

- Entities/tables/documents:
- Constraints and indexes:
- Migration/backfill approach:
- Rollback/recovery:

### Interfaces and contracts

Link or define API, event, schema, UI and integration contracts under `contracts/`.

- Authentication and authorization:
- Request/response or event shapes:
- Validation and error semantics:
- Idempotency, retries and timeouts:
- Versioning and compatibility:

## 3. Dependencies and versions

| Dependency | Why needed | Version/constraint | Official source checked |
|---|---|---|---|
| <Package/service> | <Reason> | <Version/range> | <URL/date> |

## 4. Security, privacy, and reliability

- Trust boundaries:
- Threats and mitigations:
- Secrets/configuration:
- Rate limits/abuse controls:
- Failure modes and degraded behavior:
- Logging/metrics/tracing:

## 5. Implementation sequence

1. <Foundation/contract>
2. <First vertical slice>
3. <Next slice>

## 6. Files/modules expected to change

- <Path> — <Reason>

## 7. Testing strategy

| Layer | Tests | Environment/fixtures | Command |
|---|---|---|---|
| Unit | <Cases> | <Fixture> | `<command>` |
| Integration | <Cases> | <Environment> | `<command>` |
| Contract | <Cases> | <Contract> | `<command>` |
| E2E | <Critical journeys> | <Environment> | `<command>` |
| Security/performance | <Applicable checks> | <Environment> | `<command>` |

## 8. Rollout and recovery

- Feature flag / staged rollout:
- Migration sequence:
- Monitoring and alerting:
- Rollback trigger:
- Recovery procedure:
- Human approvals required:

## 9. Alternatives and trade-offs

| Option | Benefits | Costs/risks | Decision |
|---|---|---|---|
| <Option> | <Benefits> | <Trade-offs> | Selected/Rejected |

## 10. Approval

- [ ] Design satisfies the spec without unnecessary scope
- [ ] Interfaces/contracts agreed before parallel work
- [ ] Security/privacy/reliability considered
- [ ] Test and verification plan is executable
- [ ] Rollout/recovery is defined where needed
- [ ] Approved by: <Name> on <Date>
