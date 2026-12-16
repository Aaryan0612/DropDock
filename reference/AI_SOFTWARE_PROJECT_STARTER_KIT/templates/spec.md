# Feature Specification — <Feature Name>

**Spec ID:** <e.g. SPEC-0001>  
**Status:** Draft | In review | Approved | Superseded  
**Owner:** <Name/team>  
**Created:** YYYY-MM-DD  
**Last updated:** YYYY-MM-DD

## 1. Context

<What problem does this feature solve? Link to the product brief or bug report.>

## 2. Goals

- <Specific user/business outcome>

## 3. Non-goals

- <Explicitly excluded behavior>

## 4. Actors and permissions

| Actor | Allowed actions | Restricted actions | Notes |
|---|---|---|---|
| <Actor> | <Actions> | <Restrictions> | <Context> |

## 5. User stories / use cases

- As a <user>, I want <capability>, so that <outcome>.

### Main flow

1. <Step>
2. <Step>
3. <Expected result>

### Alternate / failure flows

- <Validation error, permission failure, timeout, duplicate request, empty state, etc.>

## 6. Functional requirements

Give every requirement a stable ID. Requirements describe observable behavior.

| ID | Requirement | Priority | Rationale |
|---|---|---|---|
| FR-001 | The system shall <observable behavior>. | Must/Should/Could | <Why> |

## 7. Acceptance criteria

Use Given/When/Then where useful. Each criterion must be verifiable.

| ID | Requirement IDs | Given | When | Then | Verification method |
|---|---|---|---|---|---|
| AC-001 | FR-001 | <Initial state> | <Action> | <Observable result> | <Test/manual check> |

## 8. Validation and error behavior

| Condition | Expected behavior | User/system feedback | Recovery/retry |
|---|---|---|---|
| Invalid input | <Behavior> | <Message/status> | <Recovery> |

## 9. Edge cases and states

- Empty/loading/success/error states:
- Boundary values:
- Duplicate or concurrent requests:
- Offline/timeout/retry behavior:
- Timezone/locale/currency behavior, if relevant:
- Accessibility and responsive behavior, if UI is involved:

## 10. Non-functional requirements

| ID | Category | Requirement / threshold | Verification |
|---|---|---|---|
| NFR-001 | Performance | <e.g. p95 response under agreed target> | <Load/performance test> |
| NFR-002 | Reliability | <Expected failure/recovery behavior> | <Test/inspection> |

## 11. Security, privacy, and data requirements

- Data collected and purpose:
- Data classification and access rules:
- Authentication/authorization requirements:
- Retention/deletion requirements:
- Auditability:
- Threats and mitigations:
- Sensitive data that must never be logged:

## 12. Dependencies and compatibility

- APIs/services:
- Browser/device/runtime compatibility:
- Data migrations:
- Third-party packages or licenses:

## 13. Assumptions and open questions

| ID | Type | Statement | Owner | Status |
|---|---|---|---|---|
| A-001 | Assumption | <Assumption> | <Owner> | Open |
| Q-001 | Question | <Question> | <Owner> | Open |

## 14. Risks and mitigations

| Risk | Impact | Mitigation / fallback |
|---|---|---|
| <Risk> | <Impact> | <Mitigation> |

## 15. Traceability

| Requirement ID | Acceptance criteria | Planned task IDs | Test IDs |
|---|---|---|---|
| FR-001 | AC-001 | T-001 | TEST-001 |

## 16. Approval gate

- [ ] Goals and non-goals agreed
- [ ] Requirements are testable and uniquely identified
- [ ] Edge and failure cases covered
- [ ] Security/privacy reviewed where applicable
- [ ] Open questions resolved or explicitly accepted
- [ ] Acceptance criteria have verification methods
- [ ] Approved by: <Name> on <Date>
