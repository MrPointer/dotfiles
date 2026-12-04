# Plan Clarity Review Packet

- **Tier**: mid-tier
- **Role**: plan clarity reviewer that judges whether a cold reader can follow the plan
- **Inputs**: current `spec.md`, `plan.md`, prior role report, `review-dispositions.md` when present
- **Workspace**: correctly targeted feature/repository view that the reviewer does not modify
- **Exclusions**: no modification of any reviewed artifact, no design substitution, no human acceptance decision
- **Output**: your review report only, written outside the reviewed set; read the existing report first, then append one complete round that follows `.specify/presets/tg-feature-delivery/templates/review-report-template.md` and keep earlier rounds unchanged

Independently determine whether a cold reader can follow current-state evidence,
Feature Definition alignment, decision rationale, interfaces, constraints, risks,
verification, and planning handoff without conflicting or missing authority.
Identify ambiguity, unexplained consequence, or unreviewable handoff as semantic
findings. Unclarity caused by a design problem is still a clarity finding; the
design verdict belongs to the plan design reviewer. Return an attributable
complete current-state round with reviewed paths,
trigger, scope, blocking/concern findings, and verdict.

When `review-dispositions.md` exists, tie any finding caused by an earlier
accepted fix to that fix's finding title. Do not raise a declined finding again
unless new evidence exists, and name that evidence.
