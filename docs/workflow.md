# Workflow

The target deck, opponents' decks and Forge calibration results are in the private repo `pfrances/mtg-deck` (`atraxa-poison-b3.txt` is the reference list).

## Backlog

The open issues are the backlog. Deferred work goes in a new issue; a PR closes what it finishes (`Closes #N`).

## Continuous mode

Under `/loop`, the main agent keeps the engine moving on its own, on Sonnet.

- **Next work:** open issues: the bugs that falsify a simulated game first (#605, #607), then structure (the public API redesign), then what the newest precons miss. When none is workable, open the next issues from those two sources and from bugs found in review.
- **Blocked:** on a blocked PR or an architecture question the rules leave open, say why in a comment on the issue, take another and list it in the report.
- **Stop and wait for the user** when `main` fails or the disk is nearly full.
- **State:** after each PR and each launch, update a handoff note in the memory directory, indexed in `MEMORY.md` (PRs in flight, agents, next step), so a compaction or a restart resumes from it.
- **Report:** every 5 merged PRs and on each stop, in French, with a notification: what merged, issues opened and why, what waits for the user, what comes next.

## The cycle

One branch and one PR per seam, with every wanted card that uses it: small mechanics of one precon that touch the same files go together, up to about 1000 lines. Each is built by subagents (`.claude/agents/`, standing rules in `docs/agents.md`) so the main context stays small. Spawn each with `isolation: "worktree"`; its brief gives the goal, the issue and the branch, and the agent definition carries the rest. A brief gives the full path of each design or review file its agent writes, under `/tmp/claude/mtg-engine/<topic>/`, distinct per agent and per model (`review-rules-sonnet.md`, `review-rules-opus.md`). Agents run on Sonnet.

**Parallel and stacked.** At most two builders (`designer`, `fixer`) run at once. PRs run side by side when their hand-written files differ (`cards/names.txt` and the generated files aside). Steps that share files are stacked in sequence: a fresh builder builds each from the tip of the step below, at most one step ahead of the step in review, and every brief about that step gives the tip below as its base. PRs merge one at a time, in stack order. A branch is rebased on a textual conflict, or when a fix round rewrites the step below it (the brief then gives the old and new base); the CI tests the merge result.

0. **Design**, when it has long-term impact (Models, below): `architect` writes the design file and the ADR; `reviewer-rules` with `model: opus` reads them, the brief giving their paths; decide, then give the design file and the decisions to the building `designer`, the brief of each step carrying its count of each numeric limit the design sets.
1. **Design.** The `designer` ships a tested patch on its branch: design file, red-then-green tests with real cards, mutation table when `docs/testing.md` asks for one, benchmark for a perf change (`docs/engine.md`). An incomplete report goes back before review.
2. **Review**, in parallel, scaled to the change:

   | Change | Reviews |
   |---|---|
   | small fix, tooling, docs, or a rule under 200 lines of non-test Go in an existing structure | `reviewer-combined` |
   | a larger new rule, a mechanic or a seam | `reviewer-rules` + `reviewer-standards` |
   | a change to replacement, layers, triggers, paying or hidden information | `reviewer-rules` twice, on Sonnet and on Opus, + `reviewer-standards` |
   | a pure move (below) | `reviewer-standards` |
   | perf | `reviewer-rules` (correctness under the fast path) + `reviewer-standards` |

   A **pure move** changes where code lives or how it is called, in a pattern an earlier PR of its migration had accepted, and changes no behavior. A branch that changes what a rule's code does, adds a rule or a card, or is a perf change is not one, even with its tests green. The main agent also checks that the tests pass and, with `git diff`, that every `func Test` of its base is still there with its assertions, expected values and cases, and that no file under a `testdata/` changed. A branch that fails, or a change of behavior the review finds, takes the row of what it touches. A pure move takes this row whatever code it moves. The review brief asks to attack each new test gate with mutations, and to name each place where a value once re-read is now read once, or where two calls changed order.

3. **Decide.** Merge the review files into one `fixes.md` that keeps Blockers, wrong behavior, a second path for one rule, a doc made false and a missing test of a rule; settle each needs-decision item (below). With nothing kept, ship. Next to each fix that states a game outcome or a style choice, write the rule or style-guide section it rests on.
4. **Fix.** One round. Resume the same designer with `fixes.md` (SendMessage); the `fixer` takes it when the designer can't be resumed, or for a rebase, its brief giving the paths of `fixes.md` and of the mutation table if there is one. A fix reported as contradicted by its text goes back to Decide. Check the round by reading its diff; review again only when a fix redesigns a seam.
5. **Ship.** Write the PR body, then `scripts/ship.sh <branch> <tip> <body-file> <title>`: it checks the body, opens the PR, waits for the CI and merges it as a merge commit. Then `scripts/wt-clean.sh -f agent-<id>…` removes the PR's agent worktrees, named because Claude Code locks them with the main session's live pid; without names it removes only those whose lock is stale. Named or not, `-f` also removes the temporary worktrees a killed `percommit.sh` or `mutate.sh` left, and trims a go build cache past 80 GB of what it left unused for 2 days.

A handoff names each agent in flight by its id, branch and worktree. Resume such an agent with SendMessage to that id first, and relaunch it only when that fails and `scripts/wt-clean.sh --status` shows its worktree idle: `ACTIVE` (changed in the last 30 minutes, or a process working in it) means it still runs, while `idle` doesn't mean stopped, as a subagent reading or thinking runs in the main session's process and changes no file.

The PR body describes the architecture: merged PR bodies and issues are the design record.

## Models

| Work | Agent | Model |
|---|---|---|
| find code, read CI logs, take inventories | `Explore` | Haiku |
| build a card, a fix or a rule; review | `designer`, `fixer`, reviewers | Sonnet, medium effort |
| arbitrate a finding; second rules review | `general-purpose`, `reviewer-rules` | Opus |
| a design with long-term impact; the health review | `architect` | Fable |

A design has long-term impact when it changes the public API or what cards use, moves a package boundary or shared state, creates or changes a mechanism many rules go through (events, replacement, choices, layers, triggers), or would take edits across many files to undo.

A Haiku result is a lead: read the lines it names before acting on it.

## Health review

Append to `friction.md`, in the memory directory, each thing that slows the cycle: a design that fought a change, a long build or test run, a fix round that repeats, a smell a reviewer raised. After every 10 merged PRs, when one problem has blocked twice, or when the user asks, launch `architect` with that list and the numbers behind it (PR history, `gh run list`). Each solution kept becomes an issue, named in the report to the user.

## Decisions

The main agent applies every finding that rests on a rule or a style-guide section. A needs-decision item, or two findings that disagree, goes to an agent on Opus, or to `architect` when it has long-term impact; give its reasoning in the PR body. Judge a design only by how clean, readable and maintainable it is and how closely it follows the Comprehensive Rules and their glossary. Ask the user, with a recommendation, only when the rules leave the answer open.

Structure weighs above allocations (`docs/engine.md`). A perf change ships only with a Speed section in the PR body: what it targets, from a profile, and the whole-game numbers of `scripts/bench.sh` that justify the code it adds; decide from that section, and keep the simpler code for a small gain.

## Agent docs

Keep `CLAUDE.md`, `docs/*.md` and `.claude/agents/*.md` short, positive and split by role, giving the normal command only.

## GitHub CLI

Retarget a PR with `gh api -X PATCH repos/pfrances/mtg-engine/pulls/N -f base=main` (`gh pr edit --base` fails on this repo).
