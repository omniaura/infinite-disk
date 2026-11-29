# Changelog

## Unreleased

- `config init --root DIR` keeps the official agent worktree roots (`~/.claude`,
  `~/.codex`, `~/.cursor`, `~/.t3`, Grok, Grok Bot and Emdash worktrees) next to
  the explicit roots instead of replacing them; `--only-roots` restores the
  exact-roots behaviour. `~/.claude/worktrees` joins the default roots.
- `recovery verify` proves which recovery bundles are fully covered by durable
  remote refs (default branch, tags, PR heads, `infinite-disk/recovery/*`), and
  `recovery prune` re-proves and deletes only those, writing restore receipts
  first.
- `recovery consolidate` folds unproven bundles into one restore-tested thin
  bundle per remote; coverage then treats the originals as covered.
- `recovery offload` backs up retained recovery data to a Ditto archive capsule
  via `heyditto teleport archive`, keeping local copies.
- Checkpointed 100-project scan batches, explicit bounded multi-batch runs, and
  streaming JSON Lines for rolling scan/triage/review workflows.
- Reuse discovery indexes for 15 minutes with explicit partial-coverage warnings
  and refresh; never
  reuse source/activity/session safety decisions. Bound breadth-first discovery
  separately so it cannot consume the entire inspection budget.
- Add phase/count progress, per-project time limits, compact AI batches, exact
  project triage, sanitized inference failure stages, and usable report output
  even when AI fails. Deduplicate nested measured footprints in summaries.
- Reject partial/promisor Git clones before offering preservation/removal,
  rather than discovering missing historical objects during bundle creation.
- Keep the main Git database of linked worktrees protected, including staged
  work held in their indexes; linked-checkout cleanup leaves that database intact.

## 0.1.0

Initial approval-first CLI: report-only disk watcher, bounded project/worktree discovery, optional metadata-only Pi triage, per-project approval, verified Git recovery, standalone-clone bundle restore, native macOS/Linux scheduling, private bounded audit state, and fixture-only destructive tests.

V1 intentionally refuses unsupported/private-state cases. Native agent lifecycle adapters, notifications/tray, and Ditto Desktop integration are roadmap work.
