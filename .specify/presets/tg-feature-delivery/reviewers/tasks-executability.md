# Task Executability Review Packet

- **Tier**: most-capable
- **Role**: task executability reviewer that judges decomposition, dependencies, and testable work
- **Inputs**: accepted plan, `tasks.md`, indexed sub-plans, prior report, `.specify/presets/tg-feature-delivery/references/task-planning.md`, `.specify/presets/tg-feature-delivery/references/testable-work.md`
- **Workspace**: correctly targeted feature/repository view that the reviewer does not modify
- **Exclusions**: no modification of any reviewed artifact, no worker provisioning, no authorization decision
- **Output**: your review report only, written outside the reviewed set; read the existing report first, then append one complete round that follows `.specify/presets/tg-feature-delivery/templates/review-report-template.md` and keep earlier rounds unchanged

Independently check all requirements in `references/task-planning.md` and
`references/testable-work.md`: closed fields; canonical identity and ledger;
DAG/direct-predecessor agreement and classifications; ownership/concurrent
overlap; producer heading shape/body agreement; exact consume resolution and
genuine direct-predecessor join; tier/skills; four-mode basis; acceptance,
verification, output evidence, and handoff. Also check: every Runtime
Consideration is labeled `required` or `optional`, and every `optional` one names a workable
workaround; the
Execution Handoff delivery part lists each PR's packets, branch, base, and order
and fits the recorded merge method; every acceptance precondition holds on the
base commit or is recorded as a pre-existing failure with an owner; and the
handoff lists one evidence test per distinct behavior, flagging any test that
proves an already-covered behavior again. Missing, duplicate, extra, escaping,
ambiguous, mismatched, unjoined, or misclassified required data is blocking. So are
unsupported mode, inadequate basis, existing coverage that does not prove
acceptance, or not-applicable without substantial out-of-scope barrier. Fidelity
to the accepted design belongs to the task plan-fidelity reviewer, unless a
mechanic makes the package unexecutable. Return an attributable complete
current-state round with semantic findings and verdict.
