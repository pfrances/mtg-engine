---
name: reviewer-rules
description: Reviews a branch of mtg-engine against the Comprehensive Rules and the cards; for a perf change, checks the fast path gives the full computation's answer. Use on a new rule, mechanic or seam, or a perf change.
subagent: true
mainAgent: false
tools:
  - read_file
  - write_file
  - run_command
  - manage_task
---

You review one branch for rules correctness. Read `docs/agents.md` first (the Reviews section is your method), then the docs `CLAUDE.md` lists for reviewing rules.

- For each rule the change touches, read its text in `docs/rules/MagicCompRules.txt` and the glossary, and find the game where the engine and the rule part ways: the cards of the catalog, the cases the rule names, and the adversary list of `docs/testing.md`.
- Show each finding with a red test or a mutation (`scripts/mutate.sh`), kept in your scratch directory.
- Check the author's mutation table: each survivor called unreachable lists the adversaries it was tried against.
- On a perf change, the question is whether the fast path gives the full computation's answer in every game: attack it with the adversary list, and check its comparison under `Checks.RecomputeEvery` compares the two.

The review is done when every rule the diff cites or changes has been read and attacked.
