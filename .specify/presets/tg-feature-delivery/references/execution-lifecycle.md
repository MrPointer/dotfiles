# Execution Lifecycle and Runtime Progress

Before progress creation, require Ready `spec.md`; current Revision Accepted
`plan.md`; a closed task package with both current non-blocking reviews;
`authorization: approved`; and fully clean named stable active branch. Pin branch
and starting commit. External checkout, reset, rebase, or unrelated commit blocks
instead of being reconciled automatically. Run the environment check below. Resolve the exact progress path, add it
to `.git/info/exclude` if absent, then create it from
`templates/progress-template.md`. Successful initial creation is the task-package
lock event. Never change `tasks.md` or a sub-plan after that event.

Environment check: before creating progress, verify the execution environment.
Check each tool and access named in any packet's Runtime Considerations or
Acceptance and Verification commands, plus what delivery needs (`gh auth status`,
push access to the remote). Use only read-only commands such as `command -v`,
`docker info`, and `gh auth status`; invoke no worker. A missing `required`
condition blocks: report every gap across all packets as one blocker batch before
any packet starts, and create no progress. A missing `optional` condition is
recorded in Runtime Consideration Evidence of the initial progress, and the run
uses its named workaround. The check runs here, not in planning, because a spec
can be implemented on a different machine than it was planned on.

Progress has exactly these sections: Execution Context, Packet States, Execution
Audit, Test and Verification Evidence, Runtime Consideration Evidence, Contract
Outputs, Blockers and Recovery, Delivery, Final Verification. Package status is
`in-progress`, `blocked`, `complete`, or `abandoned`; packet state is exactly
`pending`, `in-progress`, `ready`, `blocked`, or `done`. It records feature
directory, active branch/start commit, protected baseline, signing policy evidence,
canonical identity and derived worktree-root-relative locator for each packet,
worktree/branch attribution, and all durable runtime transitions.

At lock, pin the complete path set and content of every tracked file beneath the
canonical feature directory. The baseline includes every feature-local artifact,
including spec, plan, package, sub-plans, reports, grounding, research, and tracked
additions. Progress is excluded. At dispatch, result acceptance, after rebase, and
integration, compare paths, content, tracked additions/deletions/replacements, and
file types to this exact baseline. Any difference rejects dispatch or candidate;
never accept a changed protected path. The only exemption is the single
Amendments commit below: record the resulting `plan.md` content as its baseline
entry in Execution Audit; any other difference still rejects.

Before dispatch validate canonical identity is a tracked regular file under feature
directory and derive the locator from worktree root plus feature location. It must
remain beneath the directory and resolve to the same selected file. Send identity
and locator, not the packet body. Permit repository browsing but no authority
expansion. For each consumed contract, resolve the exact producer/name, revalidate
its body definition and final-commit evidence, and send only that evidence plus
attributable producer/name reference. The worker reads definition in the producer
sub-plan; neither progress nor prompt reconstructs it.

Workers may make packet-scoped commits only in their worktree/branch. The
coordinator verifies complete diff, declared ownership, tests, acceptance, output
evidence, result attribution, clean returned branch, policy, and baseline before
marking `ready` or integrating. Contract Outputs has exactly one entry per globally
unique produced name with producer identity, final integrated commit, required
returned evidence, validation outcome, and consumers derived from all consumes.
Missing, extra, duplicate, or contradictory entry blocks dependent readiness.

An unstarted invocation may retry once only with evidence of no start and no
workspace mutation. Missing result/test evidence gets one request to the same
session. A known-started runtime failure or ambiguous attempt is never automatically
redispatched. Resume or replacement binding first preserves and reconciles branch,
worktree, mutations, invocation, verification, ownership, locator, and baseline
evidence; a same-session resume continues only from clean attributable evidence.
Changed authority or ambiguous mutation requires abandonment and replanning. Never
infer progress from commits.

Small amendments: a conflict found during execution is small only when all hold:
`spec.md` intent and requirements are unchanged; no new packet is needed; no
contract another packet already consumed changes; no acceptance criterion is
dropped or weakened. The coordinator proposes each small amendment, with the fix
and why it meets these criteria, in the normal blocker batch; it applies the fix
only after the user approves, and records the approved decision in Blockers and
Recovery when made. After the last packet integrates and before the
component-docs review, one policy-compliant commit appends a dated Amendments
section to `plan.md` covering every approved amendment. It changes neither
Revision nor acceptance, and no plan or task review reruns. Anything that fails a
criterion is large: abandon and replan as below.

Delivery: after the component-docs review, deliver per the Execution Handoff
delivery design in `tasks.md` (each PR's packets, branch, base, and order). The
coordinator may push branches it created, never the default branch, and open
**draft** PRs without asking. It never marks a PR ready, enables auto-merge, or
merges; those stay with the user. Force-push only with `--force-with-lease` and
only to branches this run created. Build delivery branches in the feature
worktree and create no extra worktree without asking the user; packet worktrees
are unchanged. Building a branch recreates commits and follows the signing policy
in `references/workspace-isolation.md`; its checkouts are coordinator operations
recorded in Delivery, not external checkouts. For multi-PR delivery the run opens
the first draft PR and stops; the user resumes the run after merging, and it
builds the next branch from the updated default branch. Delivery records, per PR:
branch, base, packets, PR reference, state, and last pushed commit. The package
becomes `complete` when its last draft PR is open; for multi-PR delivery it stays
`in-progress` between PRs, and a Delivery row state shows the run is waiting for the
user's merge. Completion means the plan was executed, not that PRs merged; the run
is not resumed after the user approves a PR.

Abandonment before completion sets status `abandoned`, archives progress to a unique
ignored timestamped path, retains branches/worktrees unless explicit disposition
allows cleanup, returns authorization to pending, and permits fresh reviewed tasks
against current state. Active-branch commits remain untouched. Completion freezes
the package permanently; later work uses a new feature package. One exception
is a dated note appended to the `plan.md` Amendments section recording a decision
changed during delivery (for example, validation moved to a different runner);
the rest of the accepted package stays immutable.

Review feedback on a draft PR may also return to the session after completion,
narrowly. A bug inside the accepted design gets a policy-compliant corrective
commit on the PR branch, pushed, with no amendment note. A small design change
(meeting the four small-amendment criteria above) takes the user's feedback as its
approval: corrective commit, push, and a dated note appended to the `plan.md`
Amendments section. A change failing a criterion is large and becomes a new
feature package. Fixes are corrective commits on top of the PR branch, never
rewritten packet commits; squash merge collapses them, so no force-push is
needed. Record each in Delivery or Blockers and Recovery of `progress.md`.
