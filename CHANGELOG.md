# Changelog

## v1.2.2

No engine changes — the resolver, the gate and the record format are byte for
byte what v1.2.1 shipped. This release exists to carry the naming work and the
documentation that goes with it.

**Changed**

- The VS Code extension publishes as **Decision Anchors** (`decision-anchors`),
  because Marketplace extension names are globally unique and `decision-ledger`
  was already taken by an unrelated publisher. The CLI, the `.ledger/` records,
  the Go module path and the Obsidian plugin all keep the ledger name, as do
  the extension's own `decisionLedger.*` settings — renaming those would
  silently drop the configuration of anyone who had already set them.
- Extension **1.1.1**: logs under its own name rather than the old one, and its
  README — which is the Marketplace listing — now explains why the extension
  and the binary are named differently.

**Added**

- `docs/decisions/extension-name.md`, anchored to the `name`, `displayName` and
  `publisher` fields it describes. Changing the extension's published identity
  now fails the gate unless the note is revisited. `version` and `description`
  are deliberately outside the anchor so ordinary releases do not trip it.

**Fixed**

- Release assets were attached as `decision-ledger.vsix` regardless of the
  extension's actual name. `vsce` now derives the filename from `package.json`,
  so it tracks the name and version on its own.
- `GETTING_STARTED.md` told readers to hand-copy files into a
  `local.decision-ledger-0.1.0` folder. The extension is on the Marketplace
  now, so that section is one install command.

## v1.2.1

**Fixed**

- The CI gate missed **pure insertions inside a governed span**. git reports an
  insertion as `@@ -N,0 +M,K @@` with `oldCount == 0`, and `rangeTouched()`
  skipped those hunks outright — so adding a guard clause or an extra condition
  inside a decision's code did not trip `verify --since`. `resolve` reported the
  drift correctly, which made the gap easy to miss. Found by evolving a sample
  app across five versions. Pinned by `TestCodeChangedDetectsInsertionInsideSpan`.

## v1.2.0

**Added**

- `ledger unbind <id>` retires a decision record while deliberately keeping its
  rationale document — the prose is durable project history even once the code
  constraint is gone. The retained path is printed so nothing goes missing
  silently. Ids containing path separators are rejected, so a typo cannot
  delete outside `.ledger/`. Thanks to
  [@JasonColapietro](https://github.com/JasonColapietro) (#2, #12).

## v1.1.0

**Added**

- `ledger why` accepts a line range: `ledger why file.go:10-40` reports every
  decision whose span overlaps those lines, which is what you want when
  reviewing a diff. The whole-file and single-line forms are unchanged.
  Thanks to [@JasonColapietro](https://github.com/JasonColapietro) for the
  contribution (#3, #11).

## v1.0.1

Use this instead of v1.0.0.

**Fixed**

- `bind` now stores anchor paths git-style with forward slashes. Records are
  committed and shared, so a Windows developer binding `src\f.go` previously
  wrote a path that no teammate on Linux or macOS could resolve.
- CI passes on Linux and macOS. A test asserted that `.\retry.go` normalises,
  which only holds on Windows — on Unix a backslash is an ordinary filename
  character. That failure also blocked the release job, so v1.0.0 shipped
  without any binaries.

**Changed**

- All sources gofmt-clean; CI now enforces it.
- CI matrix uses `fail-fast: false`, so one platform failing no longer hides
  the others.

## v1.0.0

Withdrawn. The release carried no binaries, and anchors bound on Windows were
unusable on other platforms. The Go module proxy caches versions immutably, so
this tag cannot be corrected in place — hence v1.0.1.

First cut of everything: anchor engine (diff-shift, fuzzy relocate,
rename-follow), the `verify --since` CI gate, multi-anchor decisions, an
Obsidian plugin, and a VS Code extension.
