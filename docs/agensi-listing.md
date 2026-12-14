# Agensi listing copy

Paste-ready text for the submission form at `agensi.io/dashboard/submit`.
Kept out of `agensi-skill/` on purpose — everything in that directory ships to
buyers in the bundle, and this is seller-side copy.

Upload: `decision-anchors-skill-<version>.zip`, rebuilt from `agensi-skill/`.

---

## Name

```
Decision Anchors
```

16 characters, inside the 60 limit, and not filename-shaped (their form rejects
`decision-anchors`). Matches the VS Code Marketplace listing so the two
surfaces reinforce each other.

## Summary

```
Stops an agent silently undoing deliberate decisions. Anchors the reasoning to the exact lines it governs, follows those lines through edits and renames, and says so when the code no longer matches. Ask why before you edit; record the tradeoff so the next agent inherits it.
```

274 characters, inside the 300 limit.

## What it does

Their form wants 3–6 items for a new listing.

- Tells you which recorded decision governs code before you change it
- Recovers the reasoning behind a constraint that looks arbitrary
- Records a tradeoff, and what was rejected, so it survives the next refactor
- Flags a refactor that invalidated a decision without touching its rationale
- Follows a decision through file renames and moved line ranges
- Fails a CI gate when governed code changed but its reasoning did not

## Categories

Pick up to 3 of their 32. Best fits: **Developer Tools**, **Code Quality /
Review**, **Documentation**. Substitute the nearest neighbours if those exact
labels are not on their list.

## Description

```markdown
Code carries constraints its own text does not explain. A batch size of 50
because a downstream API rate-limits at 60/minute. A lock taken in an odd order
because the obvious order deadlocked. Nothing in those lines says so — so the
next edit removes the oddity and reintroduces the bug.

Agents are now the most common source of that edit. They refactor confidently,
across code they did not write, with no memory of why anything is the way it is.

This skill gives your agent two moves.

**Ask before editing.** One command returns the decision governing a line range,
and the note explaining it. If the change contradicts a recorded decision, the
agent stops and tells you which one, instead of improving the code into a
regression.

**Record after deciding.** When a tradeoff gets settled, the agent writes the
reasoning and anchors it to the exact lines it governs — including what was
rejected and why, which is the part that stops the same bad idea coming back.

Anchors are content fingerprints, not line numbers. Code can move, be reindented
or have its file renamed and the anchor still resolves. When the code genuinely
changes, the decision is reported as drifted or broken rather than quietly
pointing at the wrong lines — which is the failure mode every comment and wiki
page has.

Nothing here parses your language. It reasons about git diffs and line ranges,
so it behaves identically on Go, Python, TypeScript, Terraform, SQL or a repo
with all of them.

Includes a CI gate that fails a pull request when governed code changed and its
rationale did not.

**Requirements:** a git repository, and a one-command install of the open-source
engine the skill drives. No API keys, no accounts, no network calls at runtime —
nothing leaves the machine.
```

No links in any buyer-facing field — their rules forbid pointing at your own
site, GitHub or payment pages from listing text.

## Price

**List it free.**

The engine is open-source and free. A paid listing would charge for a wrapper
around something the buyer can already have for nothing — and because the
marketplace forbids linking to the upstream project, they would have a hard time
finding that out. That earns refunds under their 30-day guarantee and the
reviews that go with them.

Free also skips connecting a payout method, which is the only part of the
process that wants financial details.

What this listing is actually for is distribution. The marketplace claims tens
of thousands of agent users; the project's bottleneck has always been people
discovering it, not revenue per install. A free listing is a funnel into the
engine, the VS Code extension and the CI gate.

Converting free → paid later is supported (it needs a confirmation), so this is
reversible if the skill proves it earns its own keep.

---

## Submitted

Published to review 2026-12-14 via the Agensi MCP connector (`submit_skill`),
not the web form.

| | |
|---|---|
| Listing | `agensi.io/skills/decision-anchors-know-why-code-exists-before-changing-it` |
| Skill id | `61908619-db8f-4ed9-bc70-4c1d008c7dc0` |
| Name | Decision Anchors: Know Why Code Exists Before Changing It |
| Price | Free |
| Version | 1.2.2 |
| Security scan | approved |
| Review | **live** (cleared ~20 min after submission) |
| Screenshots | 4, served from docs/media/screenshots/ over raw.githubusercontent |

The name gained a plain-words suffix at submission. Agensi's form rejects
filename-shaped names and asks for the name a buyer would search for, so
"Decision Anchors" alone would have been weak for discovery while the bare slug
form would have been refused outright. The brand still leads, so it lines up
with the VS Code Marketplace listing.

Not set, and worth adding later: logo, FAQ, support method.
`upload_skill_media` takes a logo, up to 6 screenshots and a video, and works
on a listing that is already live.

## Changing the price

Not possible from the connector. `update_skill` carries files, version,
changelog, permissions and tools, but no price; `submit_skill` only sets a
price when it creates a listing. A price change on a live listing goes through
the dashboard listing editor.

Two further gates: Agensi's floor for a paid skill is $1, so $0.99 is refused,
and a paid listing needs a payout method connected first (Stripe Connect in the
EEA, UK, Switzerland, Gibraltar, US and Canada; USDC on Solana elsewhere).

To revise: `update_skill` with a higher version and a changelog — the live
version keeps serving buyers until the update clears review. `withdraw_skill`
pulls a listing back out of review.
