---
name: brainstorming
description: Use when exploring a problem space before implementation or planning. Turns rough ideas into a validated, codebase-grounded design direction through collaborative dialogue — challenges assumptions, explores alternatives, and converges on a committed direction captured in a context anchor.
---

# Brainstorming

Explore a problem space collaboratively. Turn rough ideas into a validated design direction through genuine dialogue — not a checkbox exercise.

The output is a **context anchor** (via `anchoring-context`): a self-contained design snapshot that captures the problem understanding, chosen approach, key decisions with reasons, rejected alternatives, and active open questions, with current-state claims verified against the codebase. It stands on its own — useful whether the next step is planning, direct implementation, or team review.

Brainstorming always uses `anchoring-context`. Brainstorming drives exploration and convergence; the anchor is the working memory during the session and the record of the settled direction at the end. Update it as decisions, rejected alternatives, constraints, and resolved questions settle. Do not wait until the end to reconstruct the session from memory.

## Core Principles

1. **Diverge Before Converging**: Explore the problem space before narrowing to a solution. Challenge the framing, not just the details.
2. **One Thread at a Time**: Ask one question per message. Give each answer room to reshape your understanding before moving on.
3. **Genuine Alternatives**: When proposing approaches, each option must be a real contender with real tradeoffs — not strawmen set up to make one option look obvious.
4. **The User Decides**: Present options with your recommendation and reasoning. Never silently pick an approach.
5. **No Implementation**: This skill terminates with the context anchor. It does not write code or create plans. `anchoring-context` is its only companion skill; it does not chain into implementation or planning skills.

## Workflow

### Phase 1: Orientation

Before asking anything, understand where you are:

1. **Read project context**: Check the project's documentation pointers (AGENTS.md, CLAUDE.md, etc.) and read relevant docs (domain, architecture, business processes). Skim recent commits if the request relates to ongoing work.
2. **Read active anchors**: If the request resumes or continues existing work, look for a feature anchor using project conventions, then `docs/context/<topic>-anchor.md`. Read it before asking the user to restate context. If no anchor exists, create one with `anchoring-context` before context accumulates only in chat. Treat the anchor as write-through memory for the session, not as an end-of-session summary destination.
3. **Assess scope**: If the request describes multiple independent subsystems, flag this immediately. Don't spend questions refining details of something that needs decomposition first.
4. **Identify what you already know vs. what you need to learn**: Don't ask questions the codebase already answers.

### Phase 2: Divergent Exploration

This is the critical phase that separates brainstorming from requirements gathering. The goal is to **expand the problem space** before narrowing it.

**Challenge the framing:**
- Is the stated problem the real problem, or a symptom?
- Are there upstream causes that, if addressed, would make this request unnecessary?
- What assumptions is the request built on? Are they valid?

**Map the problem space:**
- Who and what does this affect beyond the obvious?
- What adjacent systems, workflows, or user experiences does this touch?
- What are the constraints that aren't stated but exist?

**Explore the edges:**
- What happens if we do nothing?
- What's the simplest version that would still be valuable?
- What's the most ambitious version, and what would it unlock?

**Ask questions one at a time.** Prefer multiple choice when the options are clear, open-ended when the space is genuinely open. Each answer should inform your next question — don't follow a script.

**When to stop exploring**: When you can articulate the problem clearly, know the constraints, and have a mental model of the solution space. If you're asking questions whose answers won't change your understanding, move on.

### Phase 3: Approaches

Propose 2-3 different approaches with genuine tradeoffs:

1. **Lead with your recommendation** and explain why.
2. **Present alternatives honestly** — each should have a scenario where it's the better choice.
3. **Name the tradeoffs concretely** — not "more complex" but "adds a migration step and requires updating the CI pipeline."
4. **Include the constraint landscape** — what would make you change your recommendation?

Let the user choose or refine. If they push back, understand why before adjusting — their objection may reveal a constraint or preference you missed.

Record the chosen approach, the reason it was chosen, alternatives the user rejected, and any constraint or preference revealed by the choice before moving into detailed design.

### Phase 4: Design

Once the approach is agreed, present the design in sections scaled to complexity:

- **Architecture**: How the pieces fit together
- **Components**: What gets built, what gets modified
- **Data flow**: How information moves through the system
- **Error handling**: What can go wrong and how it's handled
- **Constraints & boundaries**: What's in scope, what's explicitly out

Present each section and confirm before moving on. A section that's straightforward gets a few sentences. A section that's nuanced gets as much space as it needs.

Update the anchor after each confirmed design section or meaningful correction. Capture what changed and why before presenting the next major section.

**In existing codebases**: Explore current structure before proposing changes. Follow established patterns. Where existing code has problems that affect the work, include targeted improvements as part of the design — don't propose unrelated refactoring.

### Phase 5: Anchor Reconciliation

Reconcile the anchor into the final record of the settled direction, using `anchoring-context`:

1. **Verify codebase reality**: Before finalizing, read the relevant docs and source files needed to confirm every current-state claim in the anchor. Do not let the anchor substitute for current-state verification. Mark anything unverified as an assumption or open question.
2. **Reconcile the anchor into a self-contained design snapshot**: a quick summary that can be understood without reading the full decision log, thematic decisions each with its reason, rejected alternatives each with why, and active open questions only. This is a hygiene pass, not the first time decisions should be captured.
3. **Present the anchor path** and ask the user to review. Wait for approval.

If the user requests changes, make them in the anchor. Only finalize once the user approves.

### Phase 6: Handoff

Present the settled direction with a brief summary:

- What problem this solves
- Which approach was chosen and why
- Key decisions made during brainstorming
- The anchor file path

**Stop here.** The brainstorming skill's job is done. The user decides what happens next — planning, implementation, team review, or shelving.

## Rules

- **One question at a time** — don't overwhelm with lists of questions
- **Never skip Phase 2** — even if the request seems clear, explore before converging
- **Never chain to implementation or planning skills** — this skill terminates with the context anchor. `anchoring-context` is the only companion skill.
- **Never write code** — not even pseudo-code. Describe behavior and architecture, not implementation.
- **Never invent architecture** — verify current-state claims against code/docs or mark them as assumptions/open questions.
- **Respect the user's domain knowledge** — they may know things you can't derive from the codebase. When they state something confidently, don't second-guess it with "are you sure?"
- **If scope is too large, decompose first** — help the user break the problem into independent pieces before brainstorming any single piece in depth
- **Keep active anchors current** — write settled decisions, rejected alternatives, constraints, and answered questions to the anchor during the conversation. End-of-session reconciliation may clean up the anchor, but it must not be the only capture point.
