# Standards Check

## ISO/IEC/IEEE 29148 (requirements)
| Quality guidance | How the SRS applies it | Evidence |
|---|---|---|
| Unique identification | FR-xx / NFR-xx IDs, never reused | `srs.md` |
| Verifiable | Each requirement has an acceptance criterion or metric | `srs.md` AC lines, `verification-plan.md` |
| Unambiguous and singular | One obligation per requirement, numbers instead of "fast" | NFR-01, NFR-02 |
| Prioritised and traceable | MoSCoW, backlog, test mapping to IDs | `srs.md` sections 3-4 |
Not applied: full stakeholder requirements specification and formal baselining (disproportionate for a student project).

## ISO/IEC/IEEE 42010 (architecture description)
| Element | Where |
|---|---|
| Stakeholders and concerns | Customers (availability, correctness of charges), administrators (control), team (maintainability), assessors (traceability) - TODO expand |
| Viewpoints/views | context, use case, component (logical), sequence (behaviour), state, deployment |
| Decisions and rationale | `docs/adr/` |
| Correspondence between views | Requirements IDs referenced in diagram explanations and ADRs |

## National / domestic requirements (to agree with the supervisor)
The system stores personal data (names, emails) and processes payments. Check with the supervisor which national
personal-data and payment-related rules apply to a student prototype; record the outcome here. TODO.
