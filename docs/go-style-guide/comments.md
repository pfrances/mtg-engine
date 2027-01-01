# Comments & documentation

A comment records what the declaration cannot. Its one job is to carry what a reader can't recover from what is already written (the name, the type, the signature): an invariant a type can't state, a side effect a signature doesn't show, the reason behind a choice. That single test decides both whether a comment earns its place and what it says.

Once you've decided to write a comment, a separate set of rules governs its form: how it opens, how it ends, how it links. Whether to write one is a judgment; the form follows fixed convention.

## When a comment earns its place

**An exported symbol earns a comment the way any other does: by carrying something its declaration cannot.** This repo ships no published godoc. Every comment here is written for someone reading the *source*, never for a consumer of an API, so "it's exported" is not by itself a reason to write one. An exported `Len() int` needs no comment; an unexported helper that assumes its input is already sorted does. [Google's guide](https://google.github.io/styleguide/go/decisions#doc-comments) asks for a doc comment on every exported name, but that rule assumes a documented API surface, a framing this repo rejects.

**Write a comment when it carries any of these:**

- an invariant or precondition the caller must uphold: "the queue must be non-empty", "call `Open` first" (this covers call order between methods);
- a side effect not visible in the signature: mutating an argument, writing to disk or network, touching shared state;
- a panic and the condition that triggers it, where the function panics instead of returning an error;
- a domain placement, which situates an overloaded term (`Session`, `Handler`, `Client`) in the domain when the name and package don't resolve it alone. If you can't state that placement cleanly, the type may be misnamed or misplaced: treat it as a smell in the domain model, and don't try to fix it with better wording;
- the zero value's meaning, when it isn't obvious. For a type carrying an invariant, that includes whether the zero value is a legitimate member ([ADR 0001](../adr/0001-invariant-responsibility.md));
- a matchable error surface: the sentinel or type a function's errors expose to `errors.Is`/`errors.As`, and the fact that the function returns it. This is a caller contract the signature cannot show ([wrapping](error-handling.md#wrapping-and-propagation) makes it one);
- concurrency safety (see below);
- ownership of a resource the caller must close or release;
- the *why* of a non-obvious choice: the reason, never the mechanics.

**Encode a constraint instead of commenting it.** For units and value domains, a named type (`type Probability float64`) carries the constraint everywhere and the compiler helps; a speaking name (`timeoutMs`, `pendingJobs`) carries it to every call site for free. Reach for a comment only for what neither can express, such as a bound a name can't state (a `float64` guaranteed in `[0,1]`) or an anonymous return value.

**Write no comment that only restates the name and signature.** `// Widget is a widget.` earns nothing and rots. A light restatement that reads naturally at a glance (`// Peek returns the front element.`) is tolerated: it is neither required nor hunted down in review. Once it hides an ambiguity (front or back? does it remove the element?), it becomes required.

## Concurrency safety

**A concurrency comment only ever contradicts the default or settles a doubt; it never repeats the default.** Go's default assumption is asymmetric. A top-level function is assumed safe to call concurrently, since it has no instance state. A value of a type is assumed *not* safe unless said otherwise. So:

- a type that is safe for concurrent use says so: `// It is safe for concurrent use by multiple goroutines.` Without the line, a caller must assume it needs a lock, so the statement carries real information;
- a type that is not safe stays silent, *unless it looks safe* (a name like `Registry`/`Cache`, an internal mutex, an obviously shared object). There, an explicit `// It is not safe for concurrent use.` corrects the false assumption;
- a top-level function that is surprisingly *not* safe (it touches unguarded global state) says so; otherwise it stays silent.

In practice the safe-to-share types are the handful that carry a `sync` mutex. The value objects (a `Point`, a `Config`, a payload) say nothing, because nobody asks whether to share them across goroutines. The concurrency *policy* a type must follow (goroutine ownership, lifecycle, context) is decided in [concurrency.md](concurrency.md).

## Package comments

**Every package has a package comment, `main` included.** It is the only comment this guide requires everywhere, and it never adds noise. A package has no signature to restate, so its comment can only add: it states the boundary the name abbreviates (`// Package geometry computes areas and intersections of 2-D shapes.`, not `// Package geometry.`). For `main`, describe the binary (`// Command sweep archives stale files nightly.`). When the comment outgrows a few lines, move it into its own `doc.go` (see [File names](organization.md#file-names)).

## Form

**Start a doc comment with the symbol's name, exported or not.** Starting with the name makes the comment readable out of context. In an LSP hover, a `grep` hit, or a diff, `// returns the front element` is orphaned, while `// Peek returns the front element.` stands alone. It also makes exporting later mechanical (`rebalance` becomes `Rebalance` in the comment too).

**End a comment with a period, and write it as a complete sentence.**

**Phrase a boolean's comment as "Name reports whether ...", never "... or not".** Write `// Stale reports whether the entry predates the last config reload.`, not `// Stale returns true if the entry predates the last config reload or not.`

**Link a standard-library symbol as a doc link.** Write `[context.Context]`, not `context.Context`, so the mention resolves to something navigable. Prefer the same for our own symbols when they are *accessible* from where the comment sits (same package, or a package this file imports). A doc link to a package the file does not import won't resolve, so use plain text there.

**Line length follows the guide-wide rule: no fixed width, break on meaning** (see [Go Style Guide](README.md#go-style-guide)). One sentence per line ("semantic linefeeds") suits comments well because it keeps diffs tight, but it is never required; `gofmt` preserves either.

Some breaks are [godoc grammar](https://go.dev/doc/comment#syntax), so they hold no matter how you wrap. A blank `//` line separates paragraphs (without it godoc merges them). A blank line precedes a list, a heading (`# `), or an indented code block. A `Deprecated:` marker is its own paragraph. Directives (`//go:generate`, …) sit at the end, set off by a blank line.

## Implementation comments

**Inside a function body, a comment earns its place only by stating the *why*.** The code already states the *what*. The comment adds a workaround for an external quirk (a third-party API that returns events out of order, a generated binding), a subtle correctness reason ("iterate in reverse: we delete as we go"), or a non-obvious choice ("no map here: insertion order matters"). `i++ // increment i` is noise. A comment documenting a workaround points to its source when one exists, such as an issue number or an upstream bug.

## TODO

**A TODO carries the issue that tracks it:** `// TODO(#123): drop the fallback once the parser lands.` A TODO marks either work deferred because its scope is too big for here, or something unrelated spotted in passing. Both want an issue (or a PR), so both get one. A bare `// TODO:` with no reference rots and is not used; `TestTodosCiteAnIssue` in `scripts` fails on one, but does not see an issue that has since closed (#283). (The `MARKER(uid)` note form is godoc's; here the `uid` is the issue number.)

**So does a rejection of an engine limit.** An error of `model` or of `engine/catalog.go` that refuses what the rules allow, because the engine can't play it yet, ends its message with the open issue that would lift it, `... (#123)`; one that refuses what the rules forbid cites none. `TestLimitsCiteAnOpenIssue` in `scripts` fails daily on a cited issue that has closed (#114); it can't tell a limit that cites none, which review does.

## Deprecated

**Change the symbol and fix every call site in the same change, instead of marking it `Deprecated:`.** Deprecation is a library mechanism that gives consumers you don't control a grace period. This repo controls every caller, and the compiler and tests list them all. The one exception is an internal migration too large for a single PR: the old symbol is marked while call sites move across several PRs, so no new caller appears. When used, the marker names the replacement (a doc link if accessible) and the issue tracking the migration.
