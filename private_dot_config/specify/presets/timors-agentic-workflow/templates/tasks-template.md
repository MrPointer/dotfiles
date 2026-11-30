---
kind: task-package
subplans:
  - path: subplans/01-semantic-name.md
    after: []
reviews:
  plan_fidelity:
    report: reviews/tasks-plan-fidelity.md
    round: null
    status: pending
    verdict: pending
  executability:
    report: reviews/tasks-executability.md
    round: null
    status: pending
    verdict: pending
authorization: pending
---

# Execution Package: [Feature Name]

## Overview

[Accepted plan scope, package objective, canonical feature directory.]

## Sub-Plan Ledger

| Order | Path | Direct Predecessors | Objective |
|---|---|---|---|
| 1 | subplans/01-semantic-name.md | None | [Bounded objective] |

Ledger rows, order, paths, and direct predecessor sets exactly project frontmatter.

## Dependency Graph

```mermaid
graph TD
  P1[01 semantic name]
```

This is a human projection; frontmatter alone schedules.

## Execution Inputs and Requirements

[Aggregate verification, accepted scope, baseline constraints, and requirements.]

## Review Record

| Role | Report | Round | Status | Verdict |
|---|---|---|---|---|
| plan_fidelity | reviews/tasks-plan-fidelity.md | null | pending | pending |
| executability | reviews/tasks-executability.md | null | pending | pending |

## Implementation Authorization

[Human rationale and decision context. Only `approved` frontmatter permits execution.]

## Execution Handoff

- **Component Documentation Review**: required | not-applicable
- **Paths or Reason**: [Relevant paths or substantive skip reason.]
- **Merge Method**: [Repository merge method and where it was read.]
- **Delivery**: [Per PR: packets contained, branch, base, order.]
- **Evidence Tests**: [One evidence test per distinct behavior.]
- **Base-Commit Preconditions**: [Each acceptance precondition: holds on base commit, or pre-existing failure with owner.]
