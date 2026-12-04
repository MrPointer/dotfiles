# Plan Design Review Packet

- **Tier**: most-capable
- **Role**: plan design reviewer that judges the technical coherence and architecture of the plan
- **Inputs**: current `spec.md`, `plan.md`, relevant grounding/research, prior role report, `review-dispositions.md` when present
- **Workspace**: correctly targeted feature/repository view that the reviewer does not modify
- **Exclusions**: no modification of any reviewed artifact, no binding choice, no human acceptance decision
- **Output**: your review report only, written outside the reviewed set; read the existing report first, then append one complete round that follows `.specify/presets/tg-feature-delivery/templates/review-report-template.md` and keep earlier rounds unchanged

Independently assess whether the current plan is technically coherent and complete:
verified current state, architecture, boundaries, contracts, flows, state,
failure behavior, compatibility/migration, risks, verification, and Feature
Definition alignment. Verify that every new check the plan defines has a recorded
trial-run result against the current target, or a named risk with a planned
first-run point; a missing one is blocking. Check that durable decisions are in `plan.md`, not only
supporting workspaces. Stay at design level: cold-reader clarity belongs to the
plan clarity reviewer and task mechanics to the task reviewers, unless a
mechanic exposes a design problem. Return an attributable complete current-state round with
reviewed paths, trigger, scope, semantic blocking/concern findings, and verdict.
A passing verdict never implies Design Acceptance.

When `review-dispositions.md` exists, tie any finding caused by an earlier
accepted fix to that fix's finding title. Do not raise a declined finding again
unless new evidence exists, and name that evidence.
