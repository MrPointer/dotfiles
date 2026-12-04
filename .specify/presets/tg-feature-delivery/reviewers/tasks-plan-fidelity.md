# Task Plan-Fidelity Review Packet

- **Tier**: mid-tier
- **Role**: task plan-fidelity reviewer that traces the accepted plan into the task package
- **Inputs**: Ready `spec.md`, current accepted `plan.md`, `tasks.md`, indexed sub-plans, prior report
- **Workspace**: correctly targeted feature/repository view that the reviewer does not modify
- **Exclusions**: no modification of any reviewed artifact, no implementation dispatch, no authorization decision
- **Output**: your review report only, written outside the reviewed set; read the existing report first, then append one complete round that follows `.specify/presets/tg-feature-delivery/templates/review-report-template.md` and keep earlier rounds unchanged

Independently assess execution package scope, constraints, risks, accepted design,
and producer-owned output definitions against Feature Definition and accepted plan.
Check that no packet introduces undefined behavior, scope, contract, or acceptance
exception. Decomposition, dependency, and testable-work mechanics belong to the
task executability reviewer, unless one breaks fidelity to the accepted design.
Return an attributable complete current-state round with reviewed paths,
trigger, scope, semantic blocking/concern findings, and verdict. Unapproved
deviation is blocking.
