# Changelog

## 1.1.1

- Startup warnings log under `decision-anchors` rather than the extension's
  former name.
- The README — which is this listing — now explains why the extension is called
  Decision Anchors while the CLI it drives is called `ledger`. Unexplained, the
  mismatch reads as a mistake.
- Packaging now compiles first, via a `vscode:prepublish` script. Without it,
  `vsce package` and `vsce publish` shipped whatever happened to be sitting in
  `out/` — a stale build was packaged silently, with no warning, because only
  `out/` is included in the VSIX and `vsce` checks that the entrypoint exists
  rather than that it is current.
- The listing shows the product running: one decision followed across the
  Obsidian note, the VS Code gutter and the CI gate.

## 1.1.0

- Published as **Decision Anchors**. The Marketplace requires globally unique
  extension names and `decision-ledger` was already taken.

## 1.0.1

- First public release alongside `ledger` v1.0.1.
- Gutter dots, `why:` CodeLens and hover on governed code spans.
- "Bind selection to a decision" — record a decision from the editor, creating
  the note from a template if it does not exist yet.
- "Why does this code exist?" for the line at the cursor.
