# Go Style Guide

Conventions for this repo's Go code (`engine/` and every other package).

**A source link is extra pedagogy, not a rule's reason.** Every rule states its own *why* plainly and stands without the link. When an existing guide ([Effective Go](https://go.dev/doc/effective_go), the [Google Go Style Guide](https://google.github.io/styleguide/go/decisions), the [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md)) or the standard library has already explained that reasoning, the rule links to the exact section for the reader who wants more. The link adds to the rule and never justifies it.

**The existing code is not an authority.** "This is what the code already does" never justifies a rule. The code only tells you how large a migration would be.

**A single-site constraint lives on the site.** A rule that holds in exactly one place belongs in a comment at that place. The guide carries only what generalizes.

**American spelling**, in the guide and in Go comments alike: `behavior`, `canceled`, `synchronization`, as the stdlib (`context.Canceled`) and every source linked here spell them. Mixing the two spellings makes the guide's own terms unsearchable, since `grep behaviour` then finds half the rules.

**No fixed line length, for code and prose alike.** Break a line where its meaning breaks, at the end of a clause or a sentence, not at a column count. If a line feels too long, [reword or refactor it rather than split it mid-thought](https://google.github.io/styleguide/go/guide#line-length); a line that is already as short as it usefully gets should stay long. The reason is mechanical. Source is read where nothing reflows it: a `grep` hit, a GitHub diff that highlights the whole changed line, a terminal or pager with soft-wrap off. A break at an arbitrary width cuts the thought there for nothing. Paragraph breaks are the exception worth keeping: group prose into paragraphs wherever a blank line between ideas helps the reader.

## Sections

### [Naming](naming.md)

- [Variables and constants](naming.md#variables-and-constants)
- [Receivers](naming.md#receivers)
- [Initialisms](naming.md#initialisms)
- [Getters](naming.md#getters)
- [Package names](naming.md#package-names)
- [Don't restate the package name](naming.md#dont-restate-the-package-name)
- [Enum naming](naming.md#enum-naming)
- [Interface naming](naming.md#interface-naming)
- [Error naming](naming.md#error-naming)

### [Code organization](organization.md)

- [File names](organization.md#file-names)
- [Declaration order](organization.md#declaration-order)
- [Package layout](organization.md#package-layout)

### [Error handling](error-handling.md)

- [Signal every failure with an `error`](error-handling.md#signal-every-failure-with-an-error)
- [No `panic`](error-handling.md#no-panic)
- [No `os.Exit` outside `main`](error-handling.md#no-osexit-outside-main)
- [Wrapping and propagation](error-handling.md#wrapping-and-propagation)
- [Choosing an error form](error-handling.md#choosing-an-error-form)
- [A lookup that can also fail](error-handling.md#a-lookup-that-can-also-fail)
- [Name the operation, not the failure](error-handling.md#name-the-operation-not-the-failure)
- [Handle each error once](error-handling.md#handle-each-error-once)
- [Switches over enums and sum types](error-handling.md#switches-over-enums-and-sum-types)

### [Comments & documentation](comments.md)

- [When a comment earns its place](comments.md#when-a-comment-earns-its-place)
- [Concurrency safety](comments.md#concurrency-safety)
- [Package comments](comments.md#package-comments)
- [Form](comments.md#form)
- [Implementation comments](comments.md#implementation-comments)
- [TODO](comments.md#todo)
- [Deprecated](comments.md#deprecated)

### [Tests](tests.md)

- [What to test](tests.md#what-to-test)
- [Package boundary](tests.md#package-boundary)
- [Test doubles](tests.md#test-doubles)
- [Parallelism](tests.md#parallelism)
- [Time and synchronization](tests.md#time-and-synchronization)
- [Test structure](tests.md#test-structure)
- [Table-driven tests](tests.md#table-driven-tests)
- [Comparing values](tests.md#comparing-values)
- [Reporting failures](tests.md#reporting-failures)
- [Helpers](tests.md#helpers)
- [Test file names](tests.md#test-file-names)

### [Concurrency](concurrency.md)

- [Canceling a blocking function](concurrency.md#canceling-a-blocking-function)
- [Waiting for goroutines](concurrency.md#waiting-for-goroutines)
- [Blocking calls nothing can interrupt](concurrency.md#blocking-calls-nothing-can-interrupt)
- [Closing a channel](concurrency.md#closing-a-channel)
- [Channel direction](concurrency.md#channel-direction)
- [Buffering and overflow](concurrency.md#buffering-and-overflow)
- [Context](concurrency.md#context)

### [Type design](type-design.md)

- [Receiver type](type-design.md#receiver-type)
- [Signaling absence](type-design.md#signaling-absence)
- [Output parameters](type-design.md#output-parameters)
- [Structs](type-design.md#structs)
  - [Embedding](type-design.md#embedding)
  - [Constructor arguments](type-design.md#constructor-arguments)
- [Enums](type-design.md#enums)
  - [Choosing the form](type-design.md#choosing-the-form)
  - [The zero value](type-design.md#the-zero-value)
  - [Converting from outside](type-design.md#converting-from-outside)
- [Interfaces](type-design.md#interfaces)
  - [Declaring an interface](type-design.md#declaring-an-interface)
  - [Who declares it](type-design.md#who-declares-it)
  - [Exporting](type-design.md#exporting)
  - [Returning](type-design.md#returning)
  - [Injecting a dependency](type-design.md#injecting-a-dependency)

### [Judgment calls](judgment.md)

- [Performance over simplicity](judgment.md#performance-over-simplicity)
- [Reporting a cancellation alongside a real failure](judgment.md#reporting-a-cancellation-alongside-a-real-failure)

## Enforcement

**Which rules the lint config checks is recorded in that config, not here.** This guide states rules and their reasons. Whether a rule is automated is a fact about this repo's lint setup, and a copy of that fact here would be a second version to keep in step with the first; that is how a guide ends up describing a check that was reconfigured a year ago. Read [`.golangci.yml`](../../.golangci.yml) at the repo root to find out what runs.

The exception is a rule that *is* a check: [switches over enums and sum types](error-handling.md#switches-over-enums-and-sum-types) tells you which switches need no `default` because an exhaustiveness checker catches a missing case in them, so naming that checker states the rule instead of reporting on the toolchain.

## Related decisions

This guide states rules; it does not decide them. Decisions that shape it live in [`docs/adr/`](../adr/), and a rule that follows from one cites it on the spot. Reading the folder is how you find out which parts of this guide are settled and why.

Invariant responsibility, in particular, is not a style rule: who answers for a type's invariants holding is recorded in [ADR 0001](../adr/0001-invariant-responsibility.md). Its operative rule, restated because several rules here lean on it: **whoever instantiates or modifies a value answers for its invariants: a value is checked where it is parsed or constructed, and code that merely receives it trusts it and re-checks nothing.** The full argument, and what it deliberately leaves undecided, are in the ADR. Struct, enum and interface shape stay in this guide, in [`type-design.md`](type-design.md), and all naming rules, type names included, are in [`naming.md`](naming.md).
