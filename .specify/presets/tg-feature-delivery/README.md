# Feature Delivery

Preset `0.6.0` supplies one project-installed lifecycle:

`specify` → `clarify` when Draft → `plan` → `tasks` → `implement`.

`spec.md` is the Feature Definition, `plan.md` is the sole normative plan,
`plan-overview.md` is its generated, non-normative human view,
`review-dispositions.md` records human answers to plan review findings,
`tasks.md` and `subplans/` are the reviewed execution package, and ignored local
`progress.md` is coordinator runtime evidence. Design Acceptance precedes task
creation; Implementation Authorization precedes mutation.

## Installation and Refresh

Projects install this preset through the `tg-feature-dev-kit` bundle, which
also installs `tg-agents-md-constitution`. See the repository README for catalog
registration. From a project root:

```sh
specify init --here --integration opencode --ignore-agent-tools
specify bundle install tg-feature-dev-kit
```

Project copies remain pinned until the operator refreshes them:

```sh
specify bundle update tg-feature-dev-kit
```

To try unreleased changes from a clone of this repository, install the preset
directly in development mode instead:

```sh
specify preset add --dev <clone>/presets/tg-feature-delivery
```

After installation, manually inspect generated integration files: `specify`,
`clarify`, `plan`, `tasks`, and `implement` must reference the project-relative
installed copy; `analyze` must resolve from a lower layer. This confirmation is
operator-controlled, not a workflow command gate.

## Execution Boundaries

Task packages contain provider-neutral tiers and the skills each group needs, not
concrete workers, model IDs, credentials, local workspace paths, or dispatch
identities. Binding is just in time. An implementation group requires its tier,
skills, discoverability, invokability, correct workspace targeting, and
attributable results. A reviewer or writer role requires its tier and a single candidate
whose description matches the role. The reviewer does not modify the reviewed
artifacts and writes only its review report; the writer modifies only its
declared output. Project-local
candidates are preferred; ambiguity requires a human choice. Runtime
considerations neither grant access nor alter eligibility; the implement
environment check verifies them before any packet starts.

Each packet has a dedicated branch and worktree. Workers may commit only there;
the coordinator alone advances the active branch. The approved tracked feature
directory is immutable during execution and is compared at dispatch, result
acceptance, rebase, and integration. Packet branches integrate in topological
order as one repository-policy-compliant commit per packet. After the
component-docs review, the coordinator delivers per the tasks.md delivery design:
it may push branches it created and open draft PRs, and never marks ready,
enables auto-merge, or merges.

## Replacement Cautions

This release performs no migration. A plan created under `0.4.x` lacks the
`plan_overview_fidelity` Review Record entry and restarts its plan phase. It does not interpret old atomic task lists,
old execution or review artifacts, or old local runtime state. A non-executing
old feature starts again at `specify`. Before replacement, finish or explicitly
abandon an in-flight old run while its old installed copy remains available.
Premature replacement has no automatic detection, rollback, or repair: manually
restore the old preset to recover it, or preserve old state and start a fresh
lifecycle. Do not remove an active package expecting this preset to resume it.
