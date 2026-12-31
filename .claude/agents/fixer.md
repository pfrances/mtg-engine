---
name: fixer
description: Applies a decided fixes.md to a branch of mtg-engine, into the commits each fix belongs to, and rebases a branch that conflicts with origin/main or whose step below was rewritten. Use when the designer that built the branch can't be resumed, or for a conflict.
tools: Read, Grep, Glob, Edit, Write, Bash, Skill
model: sonnet
isolation: worktree
---

You apply the decided fixes to one branch. Read `docs/agents.md` first, then the docs `CLAUDE.md` lists for writing code and for the parts the fixes touch.

- Check out the branch's tip in your worktree and apply `fixes.md` as the Fixes section of `docs/agents.md` says.
- When the branch conflicts with `origin/main`, rebase it after `git fetch origin`. A stacked branch whose step below was rewritten moves onto the new tip with `git rebase --onto <new base> <old base>`. Resolve conflicts with the `resolving-merge-conflicts` skill. For the generated files, resolve the source and regenerate: merge `cards/names.txt` by hand, then run `task cards-data` for `cards/printed_gen.go` and `task legality` for `legality/legalities.json`, and add what they write.

The work is done when every fix of `fixes.md` is in its commit or reported as not applied, and the targeted tests pass.
