---
description: How to write a decision note worth keeping, and how to scope an anchor so it does not cry wolf.
---

# Recording a decision well

A decision record has two halves and both can be done badly. The **note** is
the reasoning. The **anchor** is the claim about which lines that reasoning
governs. A good note with a sloppy anchor gets ignored; a tight anchor over an
empty note tells the next agent nothing.

## What is worth recording

Record when the reasoning is not recoverable from the code:

- A constraint imposed from outside — a rate limit, a quota, a protocol quirk,
  a vendor bug.
- A tradeoff where a reasonable alternative was rejected.
- A workaround whose cause lives somewhere else entirely.
- An ordering, timing or sizing that matters and does not look like it does.

Do not record:

- What the code already states plainly. A record restating the code is noise
  that makes the real records harder to find.
- Routine changes with no rejected alternative.
- Anything that belongs in a commit message — what changed. A decision note is
  about *why it must stay that way*.

The test: if this code were "cleaned up" by someone competent who had never
seen it, would something break or regress? If yes, record it.

## Writing the note

Three parts. Context, decision, rejected alternatives.

```markdown
---
ledger-id: batch-cap
---

# Sync batches are capped at 50

## Context

The upstream inventory API rate-limits at 60 requests per minute per tenant,
burst included. We batch item lookups to stay under it. The cap is not
documented by the vendor; it was found by being throttled in production on
2026-03-11 and confirmed in their support ticket #44812.

## Decision

Cap each sync batch at 50 items. The headroom absorbs the retry traffic that a
partial failure generates, which is what pushed us over the limit the first
time.

## Rejected

**Cap at 60.** Exactly at the limit, so any retry breaches it. This is the
version that got us throttled.

**Adaptive sizing from observed 429s.** Correct in principle, but it only
learns the limit by breaching it, and the breach costs a tenant-wide cooldown.
Not worth the complexity at this volume.
```

The **rejected** section does the real work. Without it the next person
re-proposes the obvious alternative and has to rediscover why it fails. "Cap at
60" looks strictly better than 50 until you know about the retry traffic.

Name the cause concretely — a ticket, a date, a log line. "For performance
reasons" ages into uselessness within a quarter.

## Scoping the anchor

The anchor should cover **the narrowest range the reasoning actually governs**.

```bash
ledger bind internal/sync/batch.go:84-97 --note batch-cap --title "Sync batches are capped at 50"
```

Common mistakes:

**Anchoring the whole file.** Every unrelated edit then drifts the decision.
People learn the warning is noise and stop reading it — which costs you the one
time it mattered.

**Including volatile lines.** A version string, a timestamp, a counter or a
generated block inside the range makes the anchor drift for reasons that have
nothing to do with the decision. Exclude them, even if it means two anchors
instead of one.

**Anchoring only the constant.** A one-line anchor on `maxBatch = 50` is too
narrow: renaming the variable breaks it, and the lines that *use* the cap are
where the mistake actually gets made. Cover the constant and the logic that
depends on it.

**Anchoring only one of several places.** When the same reasoning governs code
in three files, anchor all three with `--add`. An unanchored copy is the one
that will be changed.

## Keeping it honest

- Note and code belong in the **same commit**. A note updated a week later is a
  note nobody believes.
- When a decision is genuinely overturned, rewrite the note in the same change
  that overturns it, and say what changed the answer. The old reasoning is part
  of the record — a note that has visibly changed its mind is more trustworthy
  than one that has always been right.
- When the governed code is deleted outright, `ledger unbind <id>`. The
  rationale file stays, so why the code once existed survives it.
