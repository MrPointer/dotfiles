---
name: speckit-implement
description: Execute approved sub-plans in isolated worktrees and integrate packet commits.
compatibility: Requires spec-kit project structure with .specify/ directory
metadata:
  author: github-spec-kit
  source: tg-feature-delivery:commands/speckit.implement.md
  version: 0.6.0
---

## Authority and Inputs

Require Ready canonical `spec.md`; canonical `plan.md` Design Acceptance Accepted
for its current Revision; a closed, reviewed `tasks.md`; `authorization: approved`;
and a fully clean, named, stable active branch. Resolve the canonical feature
directory from `.specify/feature.json` per
`.specify/presets/tg-feature-delivery/references/artifact-contracts.md` before
reading any artifact. Read
`.specify/presets/tg-feature-delivery/references/artifact-contracts.md`, `.specify/presets/tg-feature-delivery/references/execution-lifecycle.md`,
`.specify/presets/tg-feature-delivery/references/workspace-isolation.md`, `.specify/presets/tg-feature-delivery/references/scheduling-policy.md`,
`.specify/presets/tg-feature-delivery/references/model-and-worker-selection.md`, `.specify/presets/tg-feature-delivery/references/testable-work.md`, and
`.specify/presets/tg-feature-delivery/references/documentation-planning.md`. Use `.specify/presets/tg-feature-delivery/templates/progress-template.md` and,
when required, `.specify/presets/tg-feature-delivery/reviewers/component-docs.md` with
`.specify/presets/tg-feature-delivery/templates/review-report-template.md`.

## Procedure

1. Perform the concrete phase checks in `.specify/presets/tg-feature-delivery/references/execution-lifecycle.md`; do
   not redesign the approved package. Resolve, pin, and later refresh signing
   policy exactly under `.specify/presets/tg-feature-delivery/references/workspace-isolation.md`. Run the
   environment check in the execution lifecycle; a missing `required` condition
   blocks before any progress exists. Add the exact local
   progress path to `.git/info/exclude` after clean preflight, then create initial
   progress from its template. Creation is the lock event and records active branch,
   starting commit, complete protected baseline, and policy evidence.
2. For each ready canonical identity, validate closed package structure, selected
   tracked regular file, predecessor status and contract evidence, ownership, test
   mode/basis, and baseline equality. Bind a worker under
   `.specify/presets/tg-feature-delivery/references/model-and-worker-selection.md`. Create a dedicated branch/worktree,
   derive and record its worktree-root-relative locator, and dispatch only the
   identity, locator, invocation-specific constraints, prerequisite evidence,
   recovery context, and limited result envelope. Do not copy packet prose into
   the prompt.
3. Let `.specify/presets/tg-feature-delivery/references/scheduling-policy.md` control waves. Workers may browse but not
   expand authority, modify protected feature files, rewrite history, merge
   unrelated work, or push. Validate returned changed paths, commits, verification,
   output evidence, runtime outcomes, attribution, clean branch, and baseline at
   result acceptance. Follow its narrow retry and recovery rules.
4. Before each rebase, squash, candidate construction, corrective commit, and
   integration, refresh signing-policy evidence. Rebase in approved topological
   order, recheck the baseline, construct a separately inspectable candidate,
   verify tree and applicable signature, then fast-forward exactly one packet
   commit. Use Worktrunk only after its required non-mutating capability proof;
   otherwise use the plain-Git fallback. Record final commit and contract output
   evidence before a consumer is ready.
5. After all packets are done, commit any approved small amendments to `plan.md`
   under the execution lifecycle, then run aggregate verification and the required
   independent component-documentation review. Correct only bounded in-scope work
   with a policy-compliant corrective commit, then rerun affected gates. New scope,
   design, contract, or acceptance exceptions, and any conflict that is not a small
   amendment, return to their owning phase.
6. Deliver per the tasks.md delivery design under the execution lifecycle: push
   only branches this run created and open draft PRs; never mark ready, enable
   auto-merge, or merge. Report every test mode, verification outcome, runtime
   condition, alternative, residual limitation, final commit, delivery state,
   blocker, and final status.