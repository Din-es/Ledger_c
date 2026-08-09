---
ledger-id: extension-name
---

# The VS Code extension is "Decision Anchors", not "Decision Ledger"

## Context

Everything in this project is called *ledger*: the CLI binary, the `.ledger/`
record directory, the Go module, the Obsidian plugin. The VS Code extension was
too, until publishing it failed:

```
The extension 'decision-ledger' already exists in the Marketplace.
Please use a different 'name' in the package.json file
```

Marketplace extension names are **globally unique across every publisher, and
permanent once published**. `decision-ledger` is held by `studiomedio`, whose
extension has broadly the same pitch. There is no way to contest it, share it,
or scope it under our publisher id.

So the name had to change, and only on that one surface.

## Decision

Publish as **`decision-anchors`** / "Decision Anchors". Everything else keeps
the ledger name.

The new name is not a fallback — it is the more accurate one. What the
extension actually shows you is anchors: the gutter dot, the `why:` lens and
the hover are all reporting whether an anchor still matches its code. "Ledger"
describes the record store, which is the CLI's job.

The **settings keys stay `decisionLedger.*`**. Renaming them would silently
drop the configuration of anyone who had already set `binaryPath`, and the
namespace is honest about what it configures — the path to the `ledger` binary.

## The code this governs

```ledger
id: extension-name
```

## Consequences

The mismatch is visible to users: they install "Decision Anchors" and are then
told to install a binary called `ledger`. That is explained in place wherever
it shows up — the extension README (which is the Marketplace listing), the root
README, and `GETTING_STARTED.md` — because unexplained, it reads as a mistake.

**Do not "fix" the name back for consistency.** `decision-anchors` is now a
published, permanent identifier. Changing it does not rename the extension; it
publishes a second, unrelated one and strands every existing install.

Changing `name`, `displayName` or `publisher` in `vscode-extension/package.json`
without revisiting this note will fail the decision gate. That is deliberate:
those three fields are the extension's permanent identity on the Marketplace.
