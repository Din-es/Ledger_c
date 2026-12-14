---
name: Decision Anchors
description: Find out why code is the way it is before changing it, and record new decisions so they survive the next refactor. Use when editing unfamiliar code, when a tradeoff or constraint is being settled, when a refactor could undo something deliberate, or before handing work back. Anchors each decision to the exact lines it governs and reports whether those lines still match.
summary: Keeps an agent from silently undoing deliberate decisions. Anchors rationale to exact lines of code, follows those lines through refactors, and flags the record when the code stops matching.
version: 1.2.2
tags:
  - refactoring
  - code-review
  - git
  - documentation
  - architecture
keywords:
  - decision record
  - architecture decision record
  - why is this code like this
  - rationale
  - decision drift
  - refactor safety
  - code archaeology
  - stale documentation
use_cases:
  - Check whether a recorded decision governs code before editing it
  - Recover the reasoning behind a constraint that looks arbitrary
  - Record a tradeoff so the next agent does not undo it
  - Catch a refactor that invalidated a decision without touching its note
  - Follow a decision through file renames and moved line ranges
  - Gate a branch in CI when governed code changed but its rationale did not
---

# Decision Anchors

Code carries constraints that its own text does not explain. A batch size of 50
because a downstream API rate-limits at 60/minute. A lock taken in an odd order
because the obvious order deadlocked. Nothing in those lines says so, so the
next edit — human or agent — removes the oddity and reintroduces the bug.

This skill gives you two moves: **ask what governs code before you change it**,
and **record a decision so the next agent inherits it**. Each decision is
anchored to a line range by content fingerprint, not by line number, so the
anchor follows the code through edits, moves and renames, and reports honestly
when it can no longer find it.

## Before you start: the engine

Every command here is the `ledger` binary. Check for it, and install it if it is
missing:

```bash
ledger --version
```

If that fails, install it. Prefer the Go route when a Go toolchain is present:

```bash
go install github.com/Din-es/Ledger_c/cmd/ledger@latest
```

Otherwise fetch the prebuilt binary for the platform from the project's GitHub
releases (`Din-es/Ledger_c`) and put it on `PATH`. Binaries are published for
Linux, macOS and Windows on amd64 and arm64.

Two things must be true or nothing works: the working directory is **inside a
git repository**, and the repo has a `.ledger/` directory. Create one with
`ledger init`, which also scaffolds a CI gate workflow. If the repo has no `.ledger/`, this project is not using
decision anchors yet — say so rather than silently initialising it, unless the
user asked you to set it up.

## The three moments

### 1. Before you edit — ask what governs these lines

This is the one that earns the skill. Run it on any code you are about to
change and do not fully understand:

```bash
ledger why src/sync.go:120
ledger why src/sync.go:120-168     # a range
ledger why src/sync.go             # the whole file
```

If a decision comes back, **read its note before editing**. The note is the
rationale; the anchor is only the pointer. Then:

- The change respects the decision → proceed.
- The change contradicts the decision → stop and tell the user which decision
  it contradicts, quoting the relevant part of the note. Do not quietly
  override a recorded decision because the code looks improvable. Code that
  looks arbitrary is exactly what a decision record exists to explain.
- The decision is genuinely obsolete → say so, and update the note in the same
  change as the code. Never leave a note describing a world that no longer
  exists.

If no decision governs the lines, it says so explicitly (`no decision governs
<file>:<range>`) and exits 0. That is a real answer, not a failed lookup —
proceed normally.

### 2. When something is settled — record it

Record when a choice was non-obvious and the reasoning would not survive being
forgotten: a constraint from an external system, a tradeoff with a rejected
alternative, a workaround for a bug elsewhere, an ordering or timing that
matters. Do **not** record what the code already says plainly, or routine
changes with no rejected alternative.

Write the rationale first, then anchor it:

```bash
ledger bind src/sync.go:120-168 --note batch-cap --title "Batch cap is 50"
```

That creates `docs/decisions/batch-cap.md` if it does not exist, and records an
anchor over those lines. Add further anchors for code governed by the same
decision:

```bash
ledger bind src/queue.go:40-52 --note batch-cap --add
```

Anchor the **narrowest range that the reasoning actually governs**. A whole-file
anchor goes stale on every unrelated edit and trains people to ignore the
warning. Keep volatile lines out of the range — a version string or a counter
inside an anchor makes it drift for no reason.

The note body is ordinary Markdown. Write the context, the decision, and what
was rejected and why. The rejected alternative is the part that stops someone
re-proposing it.

### 3. Before handing work back — verify

```bash
ledger verify --since main
```

Exit 0 means every decision touched by this branch still holds. Exit 1 means
governed code changed while its rationale did not. Treat that as part of the
work, not as a lint warning: either the note needs updating or the change needs
rethinking. Report the result to the user rather than suppressing it.

`ledger list` gives the status of every decision in the repo.

## Reading the status words

| Status | Means | Do |
|---|---|---|
| `fresh` | Code still matches the fingerprint exactly | Nothing |
| `drifted` | Relocated with partial similarity, shown as a percentage | Read it — the governed code changed. Confirm the decision still holds, and re-bind if the range moved for good |
| `broken` | The anchored code cannot be found | The code was deleted or rewritten. Decide whether the decision died with it (`ledger unbind <id>`) or moved somewhere new (re-bind) |
| `[STALE]` in `verify` | Governed code changed on this branch, note did not | Update the note, or revise the change |

`drifted` is the interesting one. It usually means an edit landed inside
governed lines — which is exactly the moment the rationale wanted a second look.

## Rules

- Read the note before changing governed code. Every time.
- Never delete a decision record to make `verify` pass. Failing is the feature.
- Keep notes and code in the same commit. A note updated later is a note nobody
  trusts.
- Use `ledger unbind <id>` to retire a record; it keeps the rationale file, so
  the history survives.
- `--json` is available on `resolve`, `why` and `list` when you need to parse
  rather than read.

## Going deeper

- `references/commands.md` — every command, flag, exit code and JSON shape.
- `references/recording.md` — how to write a note worth keeping, with a worked
  example and the anchor-scoping mistakes that make records useless.
- `references/ci.md` — wiring `verify` into a CI gate.
