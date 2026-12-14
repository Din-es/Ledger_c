---
description: Full command, flag, exit-code and JSON reference for the ledger engine behind Decision Anchors.
---

# Command reference

All commands run from inside a git repository. Paths are repo-relative.

## `ledger init`

Scaffolds the repo: creates `.ledger/` for records, `docs/decisions/` for
rationale, and `.github/workflows/decisions.yml` with the CI gate already
wired. Safe to re-run.

## `ledger bind <file>:<start>-<end> --note <id>`

Anchors a decision to a line range.

| Flag | Meaning |
|---|---|
| `--note <id>` | Record id. Becomes the filename: `docs/decisions/<id>.md` |
| `--title "..."` | Human title for the record |
| `--add` | Append another anchor to an existing record instead of replacing |
| `--note-file <path>` | Put the rationale somewhere other than the default |

A single record can hold many anchors across many files. Without `--add`, a
second `bind` on the same id replaces the anchor set.

What gets stored per anchor: the commit SHA, the line range, a sha256
fingerprint of the anchored lines, and a few lines of before/after context. The
fingerprint and context are what let the anchor be found again after the code
moves; the line number alone is never trusted.

## `ledger why <file>[:<line>[-<end>]]`

Reverse lookup: which decision governs this code? Accepts a single line, a
range, or a bare filename for the whole file. This is the command to run before
editing unfamiliar code. Add `--json` to parse.

When nothing governs the lines it prints `no decision governs <file>:<range>`
and exits 0. That is an answer, not a failure.

## `ledger resolve <id>`

Where is this decision's code now? Re-locates every anchor and reports its
current range and status. `--json` for machine output.

## `ledger list`

Status of every decision in the repo. `--json` for machine output. The quickest
read on the health of a repo's records.

## `ledger unbind <id>`

Retires a record and keeps its rationale file. Use when the code a decision
governed is genuinely gone. Prefer this to deleting the record outright —
deletion destroys the history, which was the point.

## `ledger verify [--since <base>]`

The gate. Without `--since`, checks every record in the repo. With
`--since <base>`, checks only decisions whose governed code changed between
`<base>` and now — the form to use in CI and before handing work back.

`--strict` additionally fails on `drifted`, not only on `broken` and stale. Use
it on repositories where decisions are expected to be exact.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | All good |
| 1 | Gate failed, or an error |
| 2 | Bad usage |

Exit 1 from `verify` is a real result, not a crash. Read the output.

## How relocation works

When anchored lines are not where they were, the engine tries, in order:

1. **Diff shift** — follow the line range through the diffs since the anchor's
   commit.
2. **Rename follow** — `git diff -M25%`, so a decision survives its file being
   renamed.
3. **Windowed fuzzy relocate** — search a window of about 60 lines either side,
   scoring candidates by line-level longest-common-subsequence similarity.

A match above 0.5 similarity is reported as `drifted` with its percentage;
below that, the anchor is `broken`.

None of this parses the language. The engine reasons about git diffs and line
ranges only, so it works the same on Go, Python, Terraform, SQL, YAML or
anything else in the repo, including a repo with several languages in it.

## JSON shape

`resolve`, `why` and `list` accept `--json`. An array of reports, one per anchor:

| Field | Meaning |
|---|---|
| `id`, `title` | The decision record |
| `note` | Path to the rationale file |
| `file`, `range` | Where the governed code is **now** — `range` is `[start, end]` |
| `status` | `fresh`, `drifted` or `broken` |
| `confidence` | Match similarity, `1` when exact |
| `boundAt` | Full SHA the anchor was taken at |
| `code` | The anchored lines as currently resolved |
| `renamed` | Present only when the file moved since binding |

Parse this rather than scraping the human output, which is formatted for
reading and may be realigned at any time.
