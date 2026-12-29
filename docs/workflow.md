# Workflow

The target deck, opponents' decks and Forge calibration results are in the private repo `pfrances/mtg-deck` (`atraxa-poison-b3.txt` is the reference list).

## Backlog

The open issues are the backlog. Deferred work goes in a new issue; a PR closes what it finishes (`Closes #N`).

## Continuous mode

Under `/loop`, the main agent keeps the engine moving on its own, on Opus.

- **Next work:** open issues, structure first (the public API redesign), then what the newest precons miss. When none is workable, open the next issues from those two sources and from bugs found in review.
- **Parallel:** run side by side the PRs whose hand-written files differ (`cards/names.txt` and the generated files aside); merge them one at a time, the `fixer` rebasing one that then conflicts.
- **Blocked:** on a blocked PR or an architecture question the rules leave open, say why in a comment on the issue, take another and list it in the report.
- **Stop and wait for the user** when `main` fails or the disk is nearly full.
- **State:** after each PR and each launch, update a handoff note in the memory directory, indexed in `MEMORY.md` (PRs in flight, agents, next step), so a compaction or a restart resumes from it.
- **Report:** every 5 merged PRs and on each stop, in French, with a notification: what merged, issues opened and why, what waits for the user, what comes next. Bring the README's "Roadmap" and "Recent progress" up to date in a docs PR, once `main` is green.

## The cycle

One branch and one PR per seam, with every wanted card that uses it: small mechanics of one precon that touch the same files go together, up to about 1000 lines. Each is built by subagents (`.claude/agents/`, standing rules in `docs/agents.md`) so the main context stays small. Spawn each with `isolation: "worktree"`; its brief gives the goal, the issue and the branch, and the agent definition carries the rest. Agents run on Sonnet. The design of a new seam or public API goes to a `designer` launched with `model: opus`; a second `designer`, on Sonnet, builds from its design file.

0. **Design review**, for a new seam or public API: the brief asks the `designer` for the design first; it writes the design file and reports; `reviewer-rules` + `reviewer-standards` read it, the brief giving its path; decide before any code, and give the decisions to the building `designer`.
1. **Design.** The `designer` ships a tested patch on its branch: design file, red-then-green tests with real cards, mutation table when `docs/testing.md` asks for one, benchmark for a perf change (`docs/engine.md`). An incomplete report goes back before review.
2. **Review**, in parallel, scaled to the change:

   | Change | Reviews |
   |---|---|
   | small fix, tooling, docs | `reviewer-combined` |
   | a new rule, mechanic or seam | `reviewer-rules` + `reviewer-standards` |
   | perf | `reviewer-rules` (correctness under the fast path) + `reviewer-standards` |

3. **Decide.** Merge the review files into one `fixes.md` that keeps Blockers, wrong behavior, a second path for one rule, a doc made false and a missing test of a rule; settle each needs-decision item (below). With nothing kept, ship. Next to each fix that states a game outcome or a style choice, write the rule or style-guide section it rests on.
4. **Fix.** One round. Resume the same designer with `fixes.md` (SendMessage); the `fixer` takes it when the designer can't be resumed, or for the rebase of a branch that conflicts with `main`, its brief giving the paths of `fixes.md` and of the mutation table if there is one. A fix reported as contradicted by its text goes back to Decide. Check the round by reading its diff; review again only when a fix redesigns a seam.
5. **Ship.** Write the PR body, then `scripts/ship.sh <branch> <tip> <body-file> <title>`: it checks the body, opens the PR, waits for the CI and merges it as a merge commit. Then `scripts/wt-clean.sh -f agent-<id>…` removes the PR's agent worktrees, named because Claude Code locks them with the main session's live pid; without names it removes only those whose lock is stale.

A handoff names each agent in flight by its id, branch and worktree. Resume such an agent with SendMessage to that id first, and relaunch it only when that fails and `scripts/wt-clean.sh --status` shows its worktree idle: `ACTIVE` (changed in the last 30 minutes, or a process working in it) means it still runs, while `idle` doesn't mean stopped, as a subagent reading or thinking runs in the main session's process and changes no file.

The PR body describes the architecture: merged PR bodies and issues are the design record.

## Decisions

Decide design questions yourself and give the reasoning in the PR body. Judge a design only by how clean, readable and maintainable it is and how closely it follows the Comprehensive Rules and their glossary. Ask the user, with a recommendation, only when the rules leave the answer open.

Structure weighs above allocations (`docs/engine.md`). A perf change ships only with a Speed section in the PR body: what it targets, from a profile, and the whole-game numbers of `scripts/bench.sh` that justify the code it adds; decide from that section, and keep the simpler code for a small gain.

## Agent docs

Keep `CLAUDE.md`, `docs/*.md` and `.claude/agents/*.md` short, positive and split by role, giving the normal command only.

## GitHub CLI

Retarget a PR with `gh api -X PATCH repos/pfrances/mtg-engine/pulls/N -f base=main` (`gh pr edit --base` fails on this repo).
