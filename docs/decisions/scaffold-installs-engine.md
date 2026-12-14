---
ledger-id: scaffold-installs-engine
---

# The scaffolded CI gate installs the engine, it does not build it

## Context

`ledger init` writes `.github/workflows/decisions.yml` into the repo it is run
in. That repo is almost never this one — the whole point of `init` is to set up
*someone else's* project.

The original scaffold ran:

```yaml
- name: build ledger
  run: go build -o ledger ./cmd/ledger
```

That path exists only here. In any consumer repo the step fails immediately,
which means the gate `init` advertises could never have run in the place it was
written to. It was never caught because this project's own gate — a separate,
hand-maintained file — correctly does build from source, so CI here was always
green.

Found while documenting the gate for the Agensi skill listing, by running
`ledger init` in an empty repo and reading what came out.

## Decision

The scaffold installs the published engine from the module proxy:

```yaml
- name: install ledger
  run: go install github.com/Din-es/Ledger_c/cmd/ledger@latest
```

`actions/setup-go` puts `GOPATH/bin` on `PATH`, so the following step calls a
bare `ledger` rather than `./ledger`.

**This project's own `.github/workflows/decisions.yml` still builds from
source, deliberately.** Here, building from source is the correct behaviour: it
gates a pull request against the engine *as changed by that pull request*. A
gate that installed `@latest` would verify this repo's decisions using the last
released engine and miss any regression the branch introduces in the resolver
itself. The two files diverge on purpose.

## Rejected

**Pin the scaffold to a version instead of `@latest`.** Reproducible, but it
bakes a version number into every repo that ever ran `init`, and those files are
copied and forgotten. `@latest` means a consumer's gate improves when the
resolver does. A consumer who wants a pin can write one; the default should be
the one that rots slowest.

**Download the release binary with curl instead.** Removes the Go toolchain
requirement, but needs OS and architecture detection in YAML, and the gate is
already running in a repo whose owner chose to adopt a Go tool. `go install` is
four words and no branching.

## The code this governs
