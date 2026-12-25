---
name: creating-pull-requests
description: "Create Pull Requests with consistent, high-quality titles and descriptions. Use when opening a PR or merge request — covers a cold read of the diff, title formatting, summary, decision log, before/after comparison, and stacked PRs. Supports GitHub and GitLab."
---

# Creating Pull Requests

Create Pull Requests with a consistent structure that is easy to review and understand.

The workflow, title format, description sections, and linking conventions in this file
apply to every hosting platform. The parts that differ per platform — the concrete
auto-link tokens, emoji syntax, description length limits, stacked-PR targeting, and the
create command — live in a per-platform reference file.

## Select the platform

Read the reference file for the platform you are targeting **before assembling and
creating the PR**. It carries the platform-specific syntax the rest of this skill defers
to:

- **GitHub** → [references/github.md](references/github.md)
- **GitLab** → [references/gitlab.md](references/gitlab.md)

If the platform is not obvious, infer it from the remote (for example, a `github.com`
remote means GitHub and a `gitlab.com` remote means GitLab) or ask.

## Gathering Context

Before writing anything, collect the raw material:

1. **Branch name** - extract the issue number if present (for example, `42` from `feature/42-local-accounts`).
2. **Commits** - `git log <base>..HEAD --oneline` to understand the full scope.
3. **Diff against base** - `git diff --no-ext-diff <base>...HEAD` (or add `--stat` first for an overview). `--no-ext-diff` keeps the output git's own raw diff regardless of any external diff tool configured on the machine. Read enough of the diff to understand what changed and why. For a stacked PR, `<base>` is the parent PR's branch, not the trunk (see [Stacked PRs](#stacked-prs)).
4. **Related context** - conversation history, plan files, or linked issues that explain motivation.

Do not rely solely on commit messages. Read the actual changes.

All PR content must describe the net change from the base branch to `HEAD`. Do not describe intermediate implementation steps, temporary refactors made during the session, or changes elsewhere in the worktree that are not part of the branch diff.

## State the Purpose

Before the cold read, write one sentence stating the PR's purpose. Take it from what the
user asked for or from the linked issue, not from commit subjects. State what is possible or
fixed now, not how. For a PR that is itself internal (a refactor, CI, tests), the purpose is
the internal result. **NEVER** give this sentence to a reader.

## Cold-Read the Diff

Before writing the description, get an unpoisoned read of the change. You carry the whole
session in your head, so you cannot reliably tell what a reviewer will grasp from the diff
alone and what they won't — everything looks obvious to someone who lived it. A dedicated
cold reader can tell, because it sees only the change.

1. **Stage the diff.** Create a fresh scratch folder with
   `mktemp -d "${TMPDIR:-/tmp}/<project>-<branch>.XXXXXX"` and write
   `git diff --no-ext-diff <base>...HEAD` to `pr-cold-read.diff` inside it. `<project>` is the
   last segment of the `origin` remote URL without any trailing `.git` — not the checkout
   folder's name, which in a worktree is the worktree's name. `<branch>` is the current branch
   with every `/` replaced by `-`. The random suffix keeps concurrent sessions apart, even on
   the same branch. `--no-ext-diff` bypasses any external diff tool configured on the machine
   so the reader always gets git's own raw diff text, identical across machines. This file is
   the one source of truth for both the readers and your own later judgment — do not regenerate it.
   Delete the folder once the PR description is written.
2. **Run the first reader.** Dispatch the `pr-cold-reader` agent at size `s`, effort `high`, and
   give it **only the absolute path** of the staged file, with the instruction to read it. Its only
   tool is `Read`, and its instructions keep it on that one file, so the path is all it needs — do
   not paste the diff into the prompt. It is also blind by design to author context — **NEVER**
   give it the draft description, commit messages, any session context, or your own summary
   of or hints about the change; those are the author's narration, and once it sees them it
   can no longer tell you whether the *change itself* conveys the intent. It returns a
   coverage note (whether it read the whole file), a significance ranking of `behavior` and
   `design` changes (see [Kinds of change](#kinds-of-change)), an unranked list of
   `supporting` changes and, per ranked change, its inferred intent, a confidence level, and
   a `clear`/`unclear` verdict.
3. **Escalate the residual.** Either of these requires a second `pr-cold-reader` at size `m`,
   effort `medium`, run on the same staged diff and equally blind. Spawn it as a fresh agent, never
   by resuming the first one, so the two reads stay independent.
   - **Unclear ranked changes** — the size `s` reader marked a change in its ranking `unclear`,
     whatever its kind. Unclear items in the unranked `supporting` list do not count. Knowing
     the reason yourself is not grounds for skipping this.
   - **Size** — if the staged file is large enough to risk overflowing the size `s` reader's
     context, route it to size `m` *from the start*. Check the file's size (`wc -l`) up
     front rather than spending a size `s` read that cannot finish. Short of that, trust
     the size `s` reader's coverage note: if it could not read the whole file, treat that
     like `unclear`.

   A change the size `m` reader now reads as `clear` was a *capability* gap, not a genuine one —
   treat it as clear. A change it still marks `unclear` is a **real gap**. If even the size `m`
   reader reports it could not read the whole file, the diff is too large to cold-read
   holistically: say so and split the PR rather than describe it from a partial read. Do not
   tell either reader about the other; each must form an independent impression.

   When both sizes ran, use the size `m` reader's report for everything that follows: its
   ranking, kinds, and verdicts replace the size `s` reader's.

   If size `m` could not be applied, report that. A second read on the same model does not prove
   a gap is real, so do not treat its result as an escalated read.

After the read, compare your [purpose sentence](#state-the-purpose) with the reader's
top-ranked change. If they disagree, resolve that before writing.

### Kinds of change

- `behavior`: changes what people or programs that use the project can do or will see.
- `design`: an internal choice that shapes how the change works, such as structure, data
  flow, component boundaries, contracts, or a trade-off. Test: without knowing it, a
  reviewer could not follow the core of the diff, or would question the approach.
- `supporting`: everything else, such as tests and test helpers, fixtures, mechanical
  refactors, docs kept in sync, schema or dependency refreshes. An addition that nothing in
  the diff uses and that has no visible link to the other changes is also `supporting`.
  Test-only code is always `supporting`, however elaborate, unless testing is what the PR is
  for.

### Write from the read

- **Choose Key Decisions from the ranked list only**, `behavior` and `design` alike. A fresh
  reader's sense of what matters is the reviewer's; yours is skewed toward whatever you
  wrestled with. How many `design` items to include follows the PR's size and complexity: a
  small PR may need none, a large one usually needs the choices that explain its core. Fold
  a lower-ranked item into a related section or a Before & After row, or leave it out.
- **`supporting` changes get no section**, unless they are the PR's purpose.
- **`unclear` decides how much explanation a chosen item gets**, never whether an item gets a
  section. An `unclear` item needs its why, and you — having lived the change — can supply
  it. A `clear` one already carries its own why, so state it lean.
  **NEVER FABRICATE MOTIVATION.** If you genuinely don't know why a change was made either,
  surface it plainly or flag it — do NOT invent a rationale to fill the gap. A made-up "why"
  is worse than none: it misleads the reviewer with false confidence and is exactly the kind
  of leak this whole step exists to prevent.
- **Elevate only what is in the diff.** Anything absent from it — an interim decision that
  lives only in your memory — stays out. You may promote a change the reader ranked low or
  listed as `supporting` when its impact isn't visible in the diff (a one-line flag flip with
  outsized effect). Record the reason in the [ranking table](#show-the-ranking-table). Time
  spent on it in the session is not a reason.
- **Correct a confident-but-wrong read** against what you actually know.

## Show the Ranking Table

Required for every PR. Build a short table before writing the body, and show it to the user in
the final reply that reports the PR. Text posted between tool calls may never reach the user,
so showing it only there does not count. The table never goes in the PR body. It covers every
ranked item, plus any promoted `supporting` change, with "promoted" as its rank:

| Rank | Change | Kind | Where it went |
|------|--------|------|---------------|

"Where it went" is one of: title/summary, own section, folded into X, table row, left out.
Below the table, name any section with no ranked item behind it, with its reason, and any
step of this skill you skipped, with its reason.

Check the title, summary, and sections against the table before creating the PR. It is
informational: do not wait for approval unless the user asked to review first. In that case,
show the table and the draft, and stop there until they answer.

## Title

Format: `<type>: <short description>`

- **Type** - one of: `feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `ci`, `perf`.
- **Description** - a short phrase (lowercase, no trailing period) that states the [purpose](#state-the-purpose), not the mechanism. Do not copy a commit subject without checking it against the purpose. Aim for under 72 characters total.

Examples:
- `feat: add support for local user accounts`
- `fix: prevent duplicate webhook deliveries on retry`
- `refactor: extract payment validation into dedicated service`

Write `feat: add support for OpenCode`, not `feat: resolve OpenCode models from its live model list`.

## Description Structure

Start from [assets/pr-description-template.md](assets/pr-description-template.md) and fill in the three sections. The template carries the section order, the section headings (`📝 Summary` and `🔄 Before & After` keep a fixed emoji; `## Key Decisions` stays plain and lets each decision carry its own — see below), the table shape, and a placeholder describing *what* belongs in each section.

Some platforms cap the description length or write emoji differently (see the platform
reference). When there is a limit, keep the body concise enough to stay under it.

What the placeholders can't carry is *judgment* — when something is worth calling out and how to reason about it. That is what the rest of this section adds.

### Summary

The first sentence states the [purpose](#state-the-purpose). Then give the approach in a sentence or so, only as far as a reviewer needs it.

### Key Decisions

Each chosen item gets one `###` sub-heading; [Write from the read](#write-from-the-read) says which items qualify. A `design` section explains the choice and its consequence, not the code. Choices that often need one are non-obvious trade-offs, deviations from existing patterns, and anything a reviewer would question.

Give each decision a *live* emoji cue. The section heading itself stays plain — `## Key Decisions`, no fixed emoji — because a stock emoji says nothing about *this* PR and can actively mislead: a 🔑 reads as *security keys*, which is noise on most PRs and destroys the signal on a PR that genuinely is about keys. The signal belongs one level down. Prefix each decision's `###` sub-heading with one or more emojis chosen for *that* decision — a globe 🌍 for timezone or locale work, a database 🗄️ for storage, a broom 🧹 for a cleanup — so a reviewer skimming the list gets the gist of each entry at a glance. One emoji is usually enough; add a second only when it genuinely sharpens the meaning. Skip the emoji rather than reach for a vague one — a generic ⚙️ on every heading is as meaningless as a stock 🔑.

Do not explain the order you made changes during the session unless that order is visible in the final branch state and matters to the reviewer.

Example, with one `behavior` and one `design` decision:

```
## Key Decisions

### 🌍 Set-Timezone API
Added an endpoint so a user can set their timezone explicitly, instead of the scheduler guessing it from the browser locale.

### 🕰️🗄️ Timezone Data from a Compiled Database
Compiled the IANA timezone database into the binary rather than reading the host's zoneinfo files, so lookups stay deterministic across deployment environments.
```

### Before & After

The placeholder covers the table shape and cell style. Its purpose is to show the net effect — one row per meaningful area — so a reviewer grasps the change without reading every line of the diff. Every row compares the base branch state to the final branch state; never use intermediate states from the implementation process. Favor differences a user or calling program can observe; add an internal row only for an included `design` item. Example:

```
## 🔄 Before & After

| Area | Before | After |
|------|--------|-------|
| User creation | Only OAuth providers supported | Local username/password accounts available |
| Retry behavior | Webhooks re-sent on any failure | Idempotency key prevents duplicate delivery |
| User timezone | Guessed from browser locale | Set explicitly by the user |
| Timezone data | Host zoneinfo files | Compiled into the binary |
```

### Issue Link (conditional)

If the branch name contains an issue number, add a closing line as the last *visible* line of the PR body: `Closes #42`. Both supported platforms recognize this keyword and close the issue when the PR merges. Reference-style link definitions may follow it (see [Referencing Issues & PRs](#referencing-issues--prs)).

Always use `Closes`. Omit this line entirely if there is no associated issue.

## Referencing Issues & PRs

These conventions apply on every platform. The concrete syntax — which token auto-links
an issue versus a PR, and how it renders — is in the platform reference file.

The principle behind all of it: **keep full `https://…` URLs out of the prose.**
Inline URLs bloat the source and hurt readability. So collect external URLs into a single
definitions block at the very bottom of the body — each spelled out once — and keep the
prose itself to short labels. Reference-style links are the mechanism for that.

```
See the [migration guide][migration-guide] before reviewing this change.

Closes #42

[migration-guide]: https://example.com/migration-guide
```

### Native issue and PR tokens

Each PR host auto-links its own issues and pull requests from a short token (see the
platform reference for the exact tokens). Use the native token for same-project issues and
PRs rather than a full URL or a reference-style definition.

- **Reference other PRs when they add context** — most often in [stacked PRs](#stacked-prs),
  where the reviewer needs to know which PR this one builds on.
- **Do not spray tokens.** Auto-linked references are convenient but easy to overuse; mention
  a related issue or PR only where it helps a reviewer understand the change or its
  dependencies.

### The link-definitions block

Collect **every** reference-style definition into a single block at the very bottom of the
body, below the `Closes` line. Link definitions render as nothing, so the last *visible* line
stays `Closes #42` while each URL is spelled out exactly once. One definition per label.

## Stacked PRs

A **stacked PR** is one whose branch is built directly on another PR's branch instead of on
the trunk. That creates a genuine dependency: the stacked PR builds on code that is still
under review, and it cannot merge until its parent does.

Stacking is deliberate. A feature is split so an early, self-contained part can ship first —
for reviewer load, shippability, or risk — while the parts that depend on it follow, as one
or more further PRs stacked on top.

**Determine the parent.** The parent is whatever branch the user names. If they don't say,
reconstruct it from git locally. Git records nothing about what a branch was forked from, so
this is a best-effort inference from commit topology — reliable for a real stack, but confirm
with the user when it's ambiguous. Run the bundled helper (path relative to this skill) from
inside the target repository so it reads that repo's branches:

```bash
bash scripts/nearest-parent-branch.sh
```

It ranks local branches by how few commits `HEAD` is ahead of each one's divergence point
(merge-base) and prints the closest few as `<commits-ahead>	<branch>`, nearest first. The
top line is the nearest parent. For the first PR in a stack this comes back as the trunk
(nothing sits between it and `main`) — the "not stacked" case — and that still holds before
you've committed anything, when `HEAD` is still on the trunk tip. If the top two lines share
the same count the parent is genuinely ambiguous; confirm with the user rather than pick one.

You need two things from the parent: its **branch name** (to diff against, and on some
platforms to set the target at creation) and, to declare the dependency, its **PR number** —
look that up by the parent's source branch through the platform CLI (see the platform
reference).

**Target the nearest parent, not the trunk.** The way to make a stacked PR *independently
reviewable* — its diff showing only what it adds, not everything its parents also change — is
to aim it at the branch directly below it in the stack. Given a stack A → B → C where each
branch builds on the one before:

- A is first in line and targets the trunk (`main`, or whatever the repo's default is).
- B targets A's branch.
- C targets B's branch.

Aimed this way, each PR's platform diff is exactly `<parent-branch>...HEAD` — its own net
change. Aiming a stacked PR at the trunk instead would fold every ancestor's still-unmerged
changes into its diff, which is what makes it unreviewable in isolation. The platform
reference gives the flag that sets the target.

**Describe only your own net change.** Read the parent range
(`git diff --no-ext-diff <parent-branch>...HEAD`) and let Summary, Key Decisions, and Before
& After cover only what *this* PR adds on top of its parent — never the parent's own work.

**Declare the dependency** so a reviewer knows the stack exists and in what order it merges:

- In the **dependent PR**, state the dependency at the **start of the Summary**, naming the
  parent with the platform's native PR token — for example, "Stacked on #123 — review and
  merge that first." Be explicit about merge order.
- In the **parent PR**, name the dependents too **while it is still open**, so its reviewer
  knows follow-ups build on it. Once the parent merges this note is moot.

Some platforms also have a native dependency mechanism; see the platform reference.

**Retargeting after a merge (out of scope).** When a PR targets its parent, whatever was
targeting a merged PR must be retargeted at *its* target. In A → B → C, once A merges into
the trunk, B must be retargeted from A to the trunk, while C still targets B. This skill
covers only *creating* stacked PRs with the correct target; performing that rotation as PRs
merge is left to you.

## Creating the PR

1. Build the [ranking table](#show-the-ranking-table).
2. Assemble the body from `assets/pr-description-template.md` with the sections filled in and
   the link-definitions block at the bottom.
3. Follow the **Creating the PR** section of the platform reference for the exact create
   command and any platform flags.
4. Report the PR to the user, with the ranking table in that same reply.

## Anti-Patterns

- **Restating commits** - the commit log is one click away; the description should add context the commits lack.
- **Describing session history instead of branch diff** - PR text must reflect `base...HEAD`, not the sequence of edits made while implementing the change.
- **Claiming a stacked PR's parent changes as your own** - diff against the parent branch, not the trunk, so the description covers only this PR's net change (see [Stacked PRs](#stacked-prs)).
- **Promoting a session topic over the reader's ranking** - effort spent on something does not make it matter to the reviewer.
- **Naming the mechanism in the title** - state the purpose (see [Title](#title)).
- **Listing every file changed** - the diff view exists for this; focus on *what* and *why*, not *where*.
- **Vague summaries** - "various improvements" or "refactor code" tells the reviewer nothing.
- **Ignoring a platform's length limit** - when the platform caps description length, trim detail before creating the PR; summarize and collapse lower-value decisions instead of overflowing.
- **Over-long descriptions** - if the summary exceeds 5 lines, it is doing too much. Push detail into Key Decisions or Before & After.
- **Spraying auto-links** - overusing native issue or PR references makes a PR unreadable for humans; follow the referencing conventions above.
