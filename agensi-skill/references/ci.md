---
description: Wiring the verify gate into CI so a decision cannot rot unnoticed.
---

# The CI gate

`ledger init` already writes `.github/workflows/decisions.yml` with the gate
wired up, so on a repo set up by `init` there may be nothing to do. The rest of
this file is for adapting it, or for wiring the gate somewhere else.

The gate is one command:

```bash
ledger verify --since origin/main
```

It fails the build when code governed by a decision changed on this branch
while that decision's note did not. That is the whole product: the record
cannot silently rot, because the build stops when it starts to.

## GitHub Actions

```yaml
name: decisions
on: pull_request

jobs:
  verify:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0          # the gate needs history to diff against

      - uses: actions/setup-go@v5
        with:
          go-version: stable

      - run: go install github.com/Din-es/Ledger_c/cmd/ledger@latest

      - run: ledger verify --since origin/${{ github.base_ref }}
```

`fetch-depth: 0` matters. The default shallow clone has no merge base to diff
against, and the gate cannot tell what the branch changed.

## Other CI systems

Nothing here is GitHub-specific. Any runner works, given a full clone, the
`ledger` binary on `PATH`, and the base branch available locally:

```bash
git fetch origin main:refs/remotes/origin/main
ledger verify --since origin/main
```

## Reading a failure

A failing gate names each decision and why:

- `[STALE] <id>` — governed code changed, the note did not. Either update the
  note in this branch, or reconsider the change.
- `broken` — the anchored code is gone. Re-bind it if it moved, `unbind` it if
  the decision died with the code.

Neither is a lint warning to be waved through. The gate firing is the one
moment the tool exists for.

## What not to do

Do not add `continue-on-error: true`, and do not delete a record to make the
gate pass. A gate that cannot fail is a gate that does nothing, and a repo full
of green checks over rotted records is worse than no records at all — it
projects confidence the history does not support.

`--strict` additionally fails on `drifted`, catching edits that landed inside
governed lines without changing them beyond recognition. Start without it; turn
it on once the anchors in the repo are well scoped, or it will be noisy.
