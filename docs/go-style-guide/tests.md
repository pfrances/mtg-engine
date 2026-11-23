# Tests

A test reaches its subject through a seam, and one question decides whether a seam is allowed: **does production want it, or only the test?**

A test adds nothing to the production API: no parameter, field, option or constructor that exists only so the test can get in. Unexported code is outside that rule: a test may reach into it or reshape it (a [tier-2 bridge](#package-boundary), the [hidden clock field](#time-and-synchronization)), because the public API stays the same.

That rule decides [the package boundary](#package-boundary), [when a test may declare an interface for a double](#test-doubles) and [when parallelism is worth giving up](#parallelism).

Once a test has reached its subject, what it may claim depends on another question: **does the subject promise this, or does the code merely happen to do it?**

A test claims only what its subject promises: a behavior, an error's identity where a caller branches on it, the plain fact that something failed. It never claims what the code happens to do on the way: an implementation, the wording of a message, [a duration](#time-and-synchronization). Reading a private structure falls on that list only where the structure *is* the claim; where it is the [only vantage point on a promise](#what-to-test), it does not. What counts as a promise depends on which subject the test picked, so a helper tested directly promises something too.

That question decides [what is worth testing](#what-to-test), [how an error is asserted on](#comparing-values) and [where a claim may be made at all](#helpers). A helper never claims anything about the behavior under test.

The rest is form: [structure](#test-structure), [tables](#table-driven-tests), [failure messages](#reporting-failures), [file names](#test-file-names).

## What to test

**Test what the subject promises, not how it keeps the promise.** The public API is the default subject, though a deterministic helper with a clean contract may be tested directly. How to *reach* whichever subject you picked is a separate question, which the [package boundary](#package-boundary) answers.

The two lists below spell out that one rule. A caller can observe everything in the first, and nothing in the second survives a refactor that changes no behavior. Read them against what a test claims, not against the code it reaches through; the rule under the lists makes that precise.

Worth testing:

- nominal output
- error behavior, [matchable or not](error-handling.md#choosing-an-error-form)
- boundaries
- the effect on a collaborator
- state accumulated over a sequence of calls
- resource lifecycle
- concurrency safety under `-race`
- context cancellation
- rejection of invalid input, where a value is parsed or constructed, since that is where invalidity is *data* ([ADR 0001](../adr/0001-invariant-responsibility.md)).

Not tested:

- private state as such: a claim that dies with the structure. One that outlives the structure goes to [tier 3](#package-boundary)
- that a private helper was called
- exact log text
- the wording of an error message, on the same grounds as log text
- performance or timing: a limit the test picks itself, or a duration checked against the real clock ([time](#time-and-synchronization))
- how a downstream function copes with a hand-forged invalid value. It only gets there through a bug, and a test that reproduces no real case is a fiction ([ADR 0001](../adr/0001-invariant-responsibility.md)).

**Apply the refactor test to the claim, and pay for the vantage point separately.** The claim is what a test *asserts*; the vantage point is the code it reaches through. The two come apart in exactly one situation: when a claim is reachable only through an internal structure. Replace a decoder's flat read buffer with a ring and `len(d.buf)` is gone, so the test dies. But *the buffer stays bounded* is as true of the ring as it was of the slice, and the rewritten test goes on asserting it. The claim outlived the refactor; the vantage point did not.

That gap is where [tier 3](#package-boundary) lives, and it has a price: a test that a behavior-preserving refactor breaks. A claim that dies with the structure gets nothing for that price, because it *was* the structure. *Compaction happens by reslice and not by copy* means nothing once the buffer is a ring, and no tier can save it.

**Assert on identity or on presence, never on wording.** A failure gives a test two things it may claim, and no third:

- **Identity**: *this* error and not another, matched with `errors.Is` or `errors.AsType[T]`, and only where a caller branches on it. The test then follows [the form the error was given](error-handling.md#choosing-an-error-form) instead of inventing a contract of its own.
- **Presence**: the plain fact that it failed. An error came back or none did; a failure was reported at this level or it wasn't; it was reported once and not on every attempt.

A substring of the message is neither. Nor is a substring the package hands the test as a named constant through an [`export_test.go` bridge](#package-boundary): the bridge gives access to the text, never a promise about it, and the constant only makes the habit look principled.

Wording that nobody promised is not a contract. The assertion breaks on the next rewording while pinning nothing a caller relies on. That is why exact log text is already excluded, and an error message is the same text in a different carrier.

The stronger reason is what a phrase match misses. It says nothing about a *second, unrelated* failure reported beside the expected one, so the test stays green while the subject misbehaves. Counting the failures reported at a level catches that one as well as the missing one, so counting is preferred for what it adds, and not only for the substring it avoids.

For a log, that count is the assertion: how many lines came out at the level in question. The claim is *one error over five polls*, whatever sentence it was written in.

```go
// A recorder the test builds: it keeps every record the handler was given.
logs := newRecorder()
runPolls(t.Context(), 5, logs.Logger())

// Bad: red on the next reword, and green if a second error is logged beside it.
if !strings.Contains(logs.String(), "watch failed") {
	t.Errorf("runPolls() logged %q, want the watch failure reported", logs.String())
}

// Good: fails on a spurious report as well as on a missing one.
if got := logs.CountAt(slog.LevelError); got != 1 {
	t.Errorf("runPolls() over 5 polls logged %d errors, want 1", got)
}
```

The recorder is the real logger writing into a sink the test holds (a recording handler or writer behind the production type), never a stand-in written from scratch. A stand-in is the textbook case of [the double that lies](#test-doubles), and `CountAt(level)` is exactly where the lie shows up: the assertion passes while counting records that the real logger's level filtering would never have emitted.

A count over a level is exact only while the test isolates its subject. Where a test legitimately provokes unrelated failures too, narrow the scope instead: count only the records carrying the subject's component field, or give the subject a logger of its own. Never narrow by matching text.

**A test reads its data from what the caller holds.** A test asserts only *that* the subject reported at a level, and how many times; *what* it wrote stays free to change. A datum the test needs, such as which item a failure was attributed to, comes from the returned error or from the effect on a collaborator. If that datum reaches only the log, the subject is missing an observable: give it one, and the test reads the datum from that new observable.

A datum in a log record becomes a declared contract only when two things hold together: the record carries it as a structured field, and a real reader outside the code (an alert, a parser, a metric filter) keys on it. The field's name is then pinned like [an enum value pinned for an outside reader](type-design.md#choosing-the-form): a named constant that production and the test share, with a comment pointing at where the reader consumes it (the alert, the runbook, the parser). The test's assertion on that field then protects the reader:

```go
// logKeyPaymentID is the field the payment-failures alert groups on.
const logKeyPaymentID = "payment_id"

logger.ErrorContext(ctx, "charge failed", logKeyPaymentID, payment.ID)
```

A printf-formatted line has no field to pin, so its prose stays free to change even when a real reader greps it: the fix is to give the record a field.

A constant that exists only so a test could match part of a message is inlined once no test reads it, unless production itself uses it at more than one site. Reuse is the only remaining reason to keep such a name, since an operator greps the running log, not the source.

## Package boundary

**Reach the subject without adding to the production API.** An exported field, option, or constructor that would not exist in a world without tests is a seam only the test wants, which the opening forbids. Which subject to reach is [settled above](#what-to-test). This section is only about getting to it, and it has three tiers, in order of preference.

**Tier 1: black-box.** `package foo_test`, exercising the public API. This is the default.

**Tier 2: `export_test.go`.** A `package foo` bridge exposing an internal *leaf* (a pure function or a test-state switch), so the tests themselves stay black-box. It gives *access*, never isolation. [`fmt/export_test.go`](https://cs.opensource.google/go/go/+/refs/tags/go1.27.1:src/fmt/export_test.go;l=7) contains nothing but two such leaves:

```go
package fmt

var IsSpace = isSpace
var Parsenum = parsenum
```

A tier is picked for the [subject](#what-to-test), not just because there is no other way in. A bridge earns its place by making the assertion worth reading. Both leaves here are reachable through `fmt`'s public API: `Sscan` skips leading spaces with `isSpace`, and `Sprintf` calls `parsenum` for the width and the argument index of a verb like `%6[2]d`. To ask `Sprintf` whether `parsenum` reads `[2]` correctly, you must also fix a verb, an argument list and a width, then infer the answer from a rendered string, and a wrong string points equally at all four.

A test-state switch is not only a boolean or a pure function; it can also swap out a dependency the type already holds. [Network I/O](#time-and-synchronization) forces exactly this for a `*http.Client` talking to a server from [`httptest.NewTestServer`](https://pkg.go.dev/net/http/httptest#NewTestServer) inside the [bubble](https://pkg.go.dev/testing/synctest). The `Service` owns its client (never `http.DefaultClient`). An `export_test.go` setter keeps that client and swaps only its transport for the test server's:

```go
// export_test.go
func SetTransport(s *Service, rt http.RoundTripper) { s.client.Transport = rt }

// in the test, inside synctest.Test
srv := httptest.NewTestServer(t, handler)
SetTransport(svc, srv.Client().Transport)
```

The type stays concrete on both sides, so this is not [narrowing](type-design.md#declaring-an-interface). Narrowing swaps in a different *implementation* of a contract. Here the thing under test is `*http.Client` itself (its `Timeout`, its redirect policy), so wrapping it behind an interface would replace exactly the behavior the test exists to observe. This is the trap the test-doubles rule warns a double can fall into. Swap the value, never the type.

Whether a dependency needs this seam at all is the [test-doubles question](#test-doubles): does the real collaborator weigh the test down (I/O, orchestration, timing, plumbing)? Being "I/O" doesn't settle it. A real socket usually does weigh the test down; a filesystem call usually does not (see [network I/O](#time-and-synchronization) below).

A constructor variant that takes the client as a production parameter is fine when a caller really configures it in production. At that point it is ordinary dependency injection, not a test seam, and this section does not apply.

The same test applies to a collaborator hard-wired inside the constructor body (`s.client = &http.Client{…}`). It is an *existing* dependency, so a test may steer it through the setter above, swapping the value. Promoting it to a constructor parameter is ordinary dependency injection only when a production caller really configures it **today**. Promoting it because a caller *could* means adding a parameter in order to test, which the opening line forbids. Narrowing its type to an interface then follows [the declaring rule](type-design.md#declaring-an-interface) like any other parameter.

**Tier 3: white-box.** `package foo`, only to reach internal *structures*. A streaming decoder that discards a malformed frame should compact its read buffer instead of letting it grow, and nothing public reports on that. Check this rather than assume it, by asking what a caller would have to do to notice (see below). Here the frames the decoder reads afterwards are identical either way, and the only symptom of getting it wrong is memory use, which no assertion allowed by this guide may claim. So the test reads the buffer's length directly, from inside `package decoder`.

**Tier 3 buys a vantage point and pays for it in coupling to refactors.** The test does not survive the switch to a ring buffer, and nothing here pretends otherwise. It is worth buying because the alternative is no test at all, and the bug given up with the test is a leak that ships: the frames decode correctly until the machine runs out of memory. The [claim/vantage-point split](#what-to-test) is what makes the price acceptable: a ring buffer costs a rewrite of the test, not the loss of what it asserts.

```go
package decoder

// Good: the claim survives a ring buffer, so only the test is rewritten against it.
func TestDiscardedFramesDoNotGrowTheBuffer(t *testing.T) {
	t.Parallel()

	const frames = 10_000

	d := New(strings.NewReader(strings.Repeat(malformed, frames)))
	for d.Next() {
	}

	if got := len(d.buf); got > maxFrameSize {
		t.Errorf("Next() over %d discarded frames: len(d.buf) = %d, want at most %d", frames, got, maxFrameSize)
	}
}

// Bad: once the buffer is a ring there is nothing left to assert — the claim was the structure.
func TestCompactionReslices(t *testing.T) {
	t.Parallel()

	// … asserts d.buf still shares its backing array with the previous read
}
```

The white-box access is identical in both; the claim is what separates them. The limit `maxFrameSize` comes from the decoder (it holds one frame at a time), not from the test, so the good test does not fall under the [performance](#what-to-test) exclusion.

Tier 2 or tier 3? Ask whether the target is *nameable* (a leaf, so tier 2) or a *state structure* (tier 3).

**Before dropping to tier 3, ask what a caller would have to do to notice.** The question is not whether a public getter exists (it does not, or the question would not have come up) but whether the promise surfaces anywhere in what a caller *does*. A cache with a size cap looks like private state and is not: insert past the cap and a `Get` of the oldest key misses, which is tier 1. A worker that must stop on cancellation shows it in what it stops doing: its collaborator receives nothing further after the cancel, which is the [context cancellation](#what-to-test) item on the first list. The test checks this once the worker has returned ([time](#time-and-synchronization)). Tier 3 is for a promise that surfaces nowhere, and *nowhere* must be established, not assumed.

A route that works only by measuring, such as an allocation count or a resident-memory delta, is not a way the promise surfaces to a caller. Such a route checks a limit the test picks itself, which the [not-tested list](#what-to-test) excludes.

Establishing that the promise surfaces nowhere also keeps tier 3 from papering over a gap in the API, because two cases reach a structure and only one belongs here. A structure read because the behavior has no other vantage point belongs in tier 3. A structure read because the public API lacks an entry point a *caller* would have wanted is a defect in the API: fix the API, and the test returns to tier 1. To tell the two apart, ask whether a consumer of this package would be better off if the thing were exported. If yes, export it. If no and the test still needs it, tier 3 is right.

## Test doubles

The guide has one word for every stand-in a test passes to the code under test: a **test double**. Stub, fake, spy and mock draw distinctions that no rule below depends on. What matters is what the double *does*, and that goes in its name.

**Try the real collaborator before writing a double.** It fits whenever it neither hides the behavior under test nor weighs the test down (I/O, orchestration, timing, plumbing). Often it does one or the other, and then a hand-written double is the answer.

A double is a second implementation of a contract, so it **can lie**. An empty stand-in for a leveled logger silently drops the level filtering the real one performs, and a test asserting "nothing is logged below the threshold" passes against the double and fails against production. Reusing a seam production already has (an `io.Writer`, a temp dir, an injected clock, an [`httptest.Server`](https://pkg.go.dev/net/http/httptest#Server)) writes no second implementation, so nothing can drift.

**A double lives where the contract it doubles lives.**

- For a consumer-defined interface, the double is local to the consumer's test file. Two packages whose interfaces look alike write one double each. That is not duplication: they are [two different contracts](type-design.md#who-declares-it).
- For a producer-defined contract, where [the interface is the product](type-design.md#who-declares-it), the doubles go in a companion `<pkg>test` package, one set for the whole repository. This is the stdlib's shape ([`net/http/httptest`](https://pkg.go.dev/net/http/httptest), [`testing/iotest`](https://pkg.go.dev/testing/iotest), [`testing/fstest`](https://pkg.go.dev/testing/fstest)) and what Google calls a [test double and helper package](https://google.github.io/styleguide/go/best-practices#test-double-and-helper-packages).

Such a package is not a fourth tier of the boundary ladder above. It consumes the published contract from outside, like any other caller; `net/http/httptest` opens nothing in `net/http`. Promotion follows the [helper rule](#helpers): next to the tests that use it, then its own file, then its own package.

**Production code imports no `<pkg>test` package.**

**Name a double for what it does, never for what kind it is.** Locally, write `failingWriter`, not `stubWriter`: the kind says nothing a `_test.go` file did not already say. In a companion package, the package name already carries the domain, so the exported name only describes the behavior it emulates: [`iotest.ErrReader`](https://pkg.go.dev/testing/iotest#ErrReader) and [`iotest.HalfReader`](https://pkg.go.dev/testing/iotest#HalfReader), not `iotest.ErrorReaderStub`. That is [don't restate the package name](naming.md#dont-restate-the-package-name) applied to doubles.

This is stricter than Google, which names a double for its behavior only [when one kind of stub is not enough](https://google.github.io/styleguide/go/best-practices#naming-doubles-multiple-behaviors) and otherwise uses the kind as the whole name ([`creditcardtest.Stub`](https://google.github.io/styleguide/go/best-practices#naming-doubles-simple)), on the grounds that the package name implies the rest. This repo keeps the anti-stutter half and drops the kind, even where a package holds a single double. `Stub` records how the author built it instead of what the test needs, and it is the first name that has to change when a second double arrives.

**A double reports; it never asserts.** It exposes predicates and values, and leaves `t.Error`/`t.Fatal` to the test function, which has the context to write a useful message. A `double.AssertCalled(t)` is exactly the [assertion helper](#helpers) this guide rejects, and its failure message can only say that something did not happen, never what did.

```go
type recordingNotifier struct{ sent []string }

func (n *recordingNotifier) Notify(msg string) { n.sent = append(n.sent, msg) }
```

```go
if !slices.Contains(notifier.sent, wantID) {
	t.Errorf("Notify(%q) never called, got %q", wantID, notifier.sent)
}
```

Shape that surface around the assertions tests actually make, not around the state the double happens to hold. A double that exposes its raw buffer makes every test re-derive the same predicate, and ties them all to a format none of them cares about.

**Write a double by hand, never with a generator or a mock framework.** That covers `gomock`, `mockery`, `moq` and `testify/mock` alike. Two reasons.

Generation pays off on wide interfaces. An interface sized to [the methods actually called](type-design.md#declaring-an-interface) has one or two, which is three lines written by hand, so when a generator starts to look attractive, the interface is too big and that is what to fix. And an expectation-based mock, whether generated (`gomock`, `mockery`) or written against a framework (`testify/mock`), **asserts from the inside**: `EXPECT().Send(gomock.Any()).Times(1)` fails within the double, at the end of the test, with a message the double wrote. That is the rule above, inverted, as the tool's main feature.

**Declaring an interface so a test can substitute a dependency is allowed when it narrows a dependency that is already there**, and forbidden when it adds one. The opening's *a test adds nothing to the production API* bars the addition, not the narrowing, since the dependency was already in the signature and only its type shrinks ([type-design.md](type-design.md#declaring-an-interface)).

## Parallelism

**Every test calls `t.Parallel()`, subtests included, unless a `//nolint:paralleltest` states in writing why it cannot.**

A test must run alone under `go test -run`, in any order, and alongside the others. All three mean it relies on no state another test touches. `t.Parallel()` enforces and checks that independence: writing it claims that nothing here is shared. The rule applies to every test for that reason, down to the most trivial. A test that looks too small to collide is not necessarily independent, and the test nobody examines is the one that hides the coupling.

Giving up parallelism is the last step down from the boundary rule above: when no tier reaches the state a test must control, the test runs serially instead of growing a seam production never wanted. `net/http` is the disciplined example. The delay is a private global ([`server.go`](https://cs.opensource.google/go/go/+/refs/tags/go1.27.1:src/net/http/server.go;l=1806)), reachable from tests through a tier-2 bridge ([`export_test.go`](https://cs.opensource.google/go/go/+/refs/tags/go1.27.1:src/net/http/export_test.go;l=308)), and the tests that use it still run serially:

```go
// Not parallel: modifies the global rstAvoidanceDelay.
```

Access did not buy isolation, and promoting a TCP detail to permanent public config would have created a seam for the test alone.

So before writing a `//nolint`, check that the global is a real contract and not a seam nobody wanted to build. `log.SetOutput` *is* the contract; a private global that a constructor option could have replaced is not.

[`t.Setenv`](https://pkg.go.dev/testing#T.Setenv) is the one case with no way out: it panics in a parallel test, because the environment is process-wide.

## Time and synchronization

**A test contains no arbitrary duration.** That rules out a `Sleep` standing in for a barrier, an interval shortened so the test finishes quickly, and a guessed deadline. Two real-clock waits are allowed. One is a timeout that only stops a hung test from blocking the suite: the verdict does not depend on it, so make it generous. The other, covered at the end of this section, is a short window for an outside service that must not act.

A duration the test picks itself is not something the code promised. Whether the code meets it also depends on the machine: too short and the test fails under load, too long and the suite pays for it on every run. The failure comes and goes and cannot be reproduced, and the usual "fix" is to raise the number, which hides the problem.

The rule also covers a duration taken from the code. If the code promises to reply within `replyTimeout`, a test that times the call against `replyTimeout` still fails on a loaded machine, because the scheduler can run late. A size is different: a buffer capped at `maxFrameSize` has the same length on any machine, so a test can check it against the code's constant.

`synctest`, below, removes most durations. It is the wrong tool in two cases, each answered below: code that compares an outside timestamp the test did not set against `time.Now()`, and network I/O.

One route per shape:

**A timestamp the code emits** (a stamp on a log record, an `At` field on a row it appends) needs no seam. Bracket the value: read the clock on either side of the call and require the emitted time to fall between the two bounds.

```go
const label = "deposit"

start := time.Now()
entry := ledger.Append(label)
end := time.Now()

if entry.At.Before(start) || entry.At.After(end) {
	t.Errorf("Append(%q) At = %v, want within [%v, %v]", label, entry.At, start, end)
}
```

The assertion is exact on any machine, because both bounds come from the same clock the code read. It does not pin the *format* of a stamp the code renders to text. That is a separate assertion on the rendered string, not a reason to inject the clock.

**In-process scheduling** (a ticker, a timer, a `Sleep` inside the code under test, a context deadline) is tested under [`testing/synctest`](https://pkg.go.dev/testing/synctest). Inside a bubble the clock is virtual: it jumps forward as soon as every goroutine in the bubble is durably blocked, so a poll loop whose production interval is an hour runs in microseconds of real time. The test therefore drives the interval production uses, at full length.

```go
func TestPollerEmitsOnEachTick(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		const interval = time.Hour // the production interval, unmodified

		out := make(chan int, 4) // one more than the 3 expected, so an extra emission shows in len(out)
		go poll(t.Context(), interval, out)

		time.Sleep(3 * interval) // virtual: returns immediately
		synctest.Wait()

		if got := len(out); got != 3 {
			t.Errorf("poll() emitted %d times over 3 intervals, want 3", got)
		}
	})
}
```

Binding the interval once makes the wait visibly derived from it. `3 * interval` plainly says *three intervals*, while `3 * time.Hour` beside a `poll(…, time.Hour, …)` leaves the reader to notice that the two hours are the same hour. The `3` stays a literal for a different reason: it is not a limit but the output expected from the run the test set up, which the [first list](#what-to-test) allows like any other nominal output.

**A `Sleep` in the test that waits for another goroutine to get somewhere** becomes [`synctest.Wait()`](https://pkg.go.dev/testing/synctest#Wait), which returns once every other goroutine in the bubble is durably blocked. The barrier exists only inside a bubble, so the switch moves the test into one. The `Sleep` hopes the reader has registered by the time it returns; `Wait` guarantees it:

```go
// Bad: a guess, and a slow one.
go reader.Follow(t.Context(), feed)
time.Sleep(10 * time.Millisecond) // let Follow register before publishing
feed.Publish(item)

// Good, inside synctest.Test: an exact barrier, and no time passes at all.
go reader.Follow(t.Context(), feed)
synctest.Wait()
feed.Publish(item)
```

Two details of `synctest.Test`:

- `t.Parallel()` goes on the **outer** test, before `synctest.Test`. Called inside the bubble, it panics with `testing: t.Parallel called inside synctest bubble`. The [parallelism rule](#parallelism) above still applies; the call just moves one level out.
- `t.Context()` is associated with the bubble, so cancellation goes through the fake scheduler instead of racing it.

**A clock the program does not own** (a filesystem `ModTime`, a timestamp that arrived over the wire, a timestamp column the test inserts) is driven like any other input. `os.Chtimes` sets a file's mtime; a wire timestamp is a field in the payload the test builds. No injection is needed, because the program never produced the value in the first place. Where the code compares that value with `time.Now()`, the test sets it from `time.Now()` as well, for instance `os.Chtimes(path, now, now.Add(-2*maxAge))` with `now := time.Now()` and `maxAge` the code's own threshold. Inside a bubble both readings come from the same virtual clock, so the comparison is exact.

**Inside a bubble, compare `time.Now()` only with a timestamp the test set.** `synctest` virtualizes *Go's* clock, not the world's, so the comparison always gives the same answer: the bubble's clock starts at 2000-01-01, and a file another process wrote has a later mtime. The stale-file branch never runs, and the test passes on the other one without any sign of it.

**When the test cannot set the outside value, fix the code.** Say the code compares a file another process writes, or a database `now()`, against `time.Now()`: the test controls neither side, so the branch is reachable only by luck. That untestability is a symptom, and both remedies are in the production code, in this order.

First ask whether the code really depends on the outside clock. A guard that checks *has this changed since I last looked* against a timestamp is usually answering a question the code can already answer exactly, from a byte offset, a sequence number or a content hash. The timestamp is a weaker proxy, and skew between the two clocks makes it wrong. Deleting such a guard removes the untestable branch, and the skew bug with it.

Where the outside value really is the input the behavior depends on, reach it the way [tier 2](#package-boundary) reaches any dependency a test has to steer: an unexported field the code reads instead of calling `time.Now()` directly, and an `export_test.go` setter pointing it at what the test chose. The public API stays byte-for-byte the same. A new exported option, constructor parameter, or `Clock` interface is a knob only the tests ever turn, carried by every production caller forever.

When neither remedy applies, the branch goes untested. Running it against the real clock would need a wait the verdict depends on, which this section allows only for an outside service that must not act.

**Network I/O** (an HTTP client, a raw socket, a broker) is the second case where `synctest` is the wrong tool. The [durably-blocked list](https://pkg.go.dev/testing/synctest#hdr-Blocking) says explicitly that *blocking on I/O, such as reading from a network socket* is not durably blocking. A goroutine parked on a socket read keeps the bubble from ever reaching the all-blocked state that advances the virtual clock, so a test whose progress depends on that advance hangs. If the test function returns while that goroutine is still parked, the test still hangs, silently, until `go test -timeout` stops it. System calls are not durably blocking either, but a file read or write returns promptly instead of parking, so a bubble tolerates it; a socket read does not return until the peer sends something.

For a socket, give the bubble an in-memory network, created inside it: `net.Pipe` for a raw connection, or `httptest.NewTestServer`, which runs on an in-memory network by default. Then point the code at it, as the [package boundary](#package-boundary) shows. Where the I/O has no in-memory stand-in (a message broker, another service's callback), the test runs outside a bubble and waits on the event itself. The only duration in that test is the timeout that stops a hung test, allowed above:

```go
const hangTimeout = 30 * time.Second // generous: a healthy run never reaches it

events := subscribe(t, broker, "orders.created") // a test consumer feeding a channel
want := OrderCreated{ID: "o-1"}
if err := svc.PlaceOrder(t.Context(), want.ID); err != nil {
	t.Fatalf("PlaceOrder(%q) returned unexpected error: %v", want.ID, err)
}

select {
case got := <-events:
	if got != want {
		t.Errorf("PlaceOrder(%q) published %+v, want %+v", want.ID, got, want)
	}
case <-time.After(hangTimeout):
	t.Fatalf("PlaceOrder(%q) published nothing on orders.created within %v", want.ID, hangTimeout)
}
```

**An absence is checked at an end point, never waited for.** A pause followed by "nothing happened" only shows that nothing happened during the pause: on a slow machine the event comes later, and the test passes without having checked anything. Check instead at an end point, a moment after which nothing more can happen until the test acts or the clock moves:

- A synchronous call gives one when it returns. A row it must not write is checked against the database right after.
- For work that goes on in the background, `synctest.Wait` gives one inside a bubble.
- A message consumer that commits each offset synchronously, after handling, gives one. The test polls until the committed offset on that partition passes the message it sent. The verdict depends on neither the poll interval nor the hang timeout.
- A `Close` that waits for the work it accepted gives one, with no bubble needed:

```go
var handled atomic.Int64 // incremented by the worker's handler

// Bad: on a slow machine the worker has not reached the job yet, and the test passes anyway.
w.Submit(expiredJob) // past its deadline: the worker must drop it
time.Sleep(100 * time.Millisecond)
if n := handled.Load(); n != 0 {
	t.Errorf("Submit(expiredJob): handled = %d, want 0", n)
}

// Good: Close returns once the worker has finished every job it accepted.
w.Submit(expiredJob)
w.Close()
if n := handled.Load(); n != 0 {
	t.Errorf("Submit(expiredJob), Close(): handled = %d, want 0", n)
}
```

Ordered output gives one too. When outputs come out in input order, follow the input under test with one that always produces output. Once that output arrives, anything the tested input emitted is already ahead of it:

```go
filter.Handle(heartbeat)   // queued: a background goroutine must drop it
filter.Handle(orderPlaced) // queued: it must come out

select {
case got := <-filter.Out():
	if got != orderPlaced {
		t.Errorf("Handle(heartbeat), Handle(orderPlaced): first Out() = %v, want %v", got, orderPlaced)
	}
case <-time.After(hangTimeout):
	t.Fatalf("Handle(orderPlaced): nothing on Out() within %v", hangTimeout)
}
```

Against a broker, the same technique holds when the code publishes both messages with the same key and its producer keeps their order. The test reads with the hang timeout above, and once the second message arrives, anything published for the first would already have arrived.

When the code offers no end point, give it one: a result it returns, a `done` channel, a `Close` like the one above. Adding it is allowed when production needs it too, as it usually does to shut down cleanly. A test alone never justifies new API (the [opening question](#tests)).

**The one exception: an outside service that must not act.** Your service cancels a charge, say, and the payment provider's sandbox must not then call your webhook with `charge.succeeded`. The provider never signals that it has decided, so there is no end point. The test waits for a short named window, with a comment saying why no end point exists:

```go
// No end point: the provider never signals that it decided not to call us,
// so the verdict depends on this window, and a late call goes unseen.
const quietWindow = 5 * time.Second

select {
case ev := <-webhooks:
	t.Errorf("CancelCharge(%q): provider sent %q, want no call", chargeID, ev.Type)
case <-time.After(quietWindow):
}
```

## Test structure

**One test, one behavior, no subtest is the default.** A subtest costs a level of nesting, a closure and a second `t.Parallel()`, and grouping for tidiness buys nothing back. Not even filtering: [`-run` already matches any test whose name contains the pattern](https://pkg.go.dev/cmd/go#hdr-Testing_flags), so `-run TestParse` picks up `TestParseEmpty` and `TestParseNested` with no `t.Run` involved.

Use subtests when they are worth it:

- a table, when the cases are homogeneous (see below)
- literal subtests, when shared setup precedes the cases: the setup runs once, and each case keeps its own failure boundary.

```go
func TestArchive(t *testing.T) {
	t.Parallel()

	archive := mustBuildArchive(t, fixtureFiles) // built once, read by both cases

	t.Run("lists_every_file", func(t *testing.T) {
		t.Parallel()

		if diff := cmp.Diff(fixtureNames, archive.Names()); diff != "" {
			t.Errorf("Names() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("opens_a_member", func(t *testing.T) {
		t.Parallel()

		const name = "readme.txt"

		f, err := archive.Open(name)
		if err != nil {
			t.Fatalf("Open(%q) returned unexpected error: %v", name, err) // ends this case only
		}
		if err := f.Close(); err != nil {
			t.Errorf("Close() returned unexpected error: %v", err)
		}
	})
}
```

A subtest is a propagation boundary. `t.Run` builds a new `T` with its own goroutine, so it limits the reach of `t.Fatal`, the `ctx`, and the `t.Cleanup` and `t.Setenv` scope, and it is the unit of `t.Parallel`.

**Subtest names are identifiers, not prose, and must not contain `/`.** `t.Run` joins a subtest into the `-run` path with `/` (`TestParse/empty_input`), so a slash inside a name collides with that separator, and a space makes the name awkward to select. [Google states the rule.](https://google.github.io/styleguide/go/decisions#subtest-names)

## Table-driven tests

**A table is right only when every case runs the same loop body with no branching.** A case that needs an `if` of its own no longer shares the loop's meaning. The whole point of a table, one logic exercised over many inputs, is lost, and the branch hides in data, where it reads worse than a separate test would. [Uber](https://github.com/uber-go/guide/blob/master/style.md#avoid-unnecessary-complexity-in-table-tests) and [Google](https://google.github.io/styleguide/go/decisions#table-driven-tests) reach the same rule.

```go
tests := []struct {
	name  string
	input string
	want  int64
}{
	{name: "kilobytes", input: "10KB", want: 10240},
}

for _, tc := range tests {
	t.Run(tc.name, func(t *testing.T) {
		t.Parallel()

		got, err := ParseSize(tc.input)
		if err != nil {
			t.Fatalf("ParseSize(%q) returned unexpected error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("ParseSize(%q) = %d, want %d", tc.input, got, tc.want)
		}
	})
}
```

The slice is `tests`, the loop variable `tc`, the expectations `want`/`wantErr`. Struct literals use named fields. The input field is named after the domain (`input`, `line`) instead of Uber's `give`. That is a preference, kept because a domain word reads well at the call site and a generic `give` does not.

## Comparing values

**Assert with a plain `if`; no assertion library.** Such a library builds a separate comparison language whose failures print through its own formatter, instead of the `got, want` line the rest of this file standardizes, and it adds a dependency for what a stdlib `if` already does.

Compare with `!=` and print with `%+v` as long as the value still reads well in the failure line. Switch to `cmp.Diff` (`google/go-cmp`, already a direct dependency) when:

- the value no longer reads on one line
- the type is not comparable
- the output is large enough that a diff is the only readable form.

Then [state the direction](https://google.github.io/styleguide/go/decisions#print-diffs), `(-want +got)`. `cmp.Diff` panics on unexported fields unless given `cmp.AllowUnexported` or an `Equal` method, which is another reason not to use it on small values.

**Compare a struct whole, never field by field.** It drifts as the struct grows: add a field and the comparison silently stops covering it, while [`cmp.Diff`](https://google.github.io/styleguide/go/decisions#full-structure-comparisons) follows the type. Multiple return values are compared individually, not bundled into a struct first.

For errors, never compare message strings to decide *which* error came back. [Presence and identity are the only two things a failure gives a test to claim](#what-to-test), and the wording is neither. When only presence matters, a `bool` is enough:

```go
if gotErr := err != nil; gotErr != tc.wantErr {
	t.Errorf("ParseSize(%q) = %v, want error presence = %v", tc.input, err, tc.wantErr)
}
```

When identity matters, use `errors.Is` or `errors.AsType[T]`. Neither claim involves the message text, not even to check that it names the offending parameter.

## Reporting failures

**Report with `t.Error` so one run surfaces every failed check; keep `t.Fatal` for when continuing would be meaningless.** `t.Fatal` stops the test's goroutine, so it belongs only where a later check would read a corrupted or missing result: after an unexpected error, or on a result the rest of the test consumes. When several properties of one output are compared, each gets its own `t.Error`. [(Google: keep going.)](https://google.github.io/styleguide/go/decisions#keep-going)

```go
gotEncoded := Encode(input)
if gotEncoded != wantEncoded {
	// Decoding an unexpected encoding would tell us nothing.
	t.Fatalf("Encode(%q) = %q, want %q", input, gotEncoded, wantEncoded)
}
if gotDecoded := Decode(gotEncoded); gotDecoded != input {
	t.Errorf("Decode(%q) = %q, want %q", gotEncoded, gotDecoded, input)
}
```

**Messages put got before want and name the call: `Func(input) = got, want want`.** A failure line is read left to right, so with the observed value first and the expected second it reads as an equation you can falsify at a glance. [Name the input](https://google.github.io/styleguide/go/decisions#identify-the-input) when it is short, so the failure can be reproduced from the line alone; when it is large or opaque, the case name carries it instead. [(Google puts got before want.)](https://google.github.io/styleguide/go/decisions#got-before-want)

## Helpers

**A helper may fail for the infrastructure, never for the behavior being tested.** A helper factors out setup, takes `t` as its first parameter, and calls `t.Helper()`. `os.Pipe` failing or a fixture missing is infrastructure, so the helper calls `t.Fatal`. A `got != want` mismatch belongs in the test function, where the message has the context to be useful. That is the line between a *test helper* ([recommended](https://google.github.io/styleguide/go/decisions#test-helpers)) and an *assertion helper* ([rejected](https://google.github.io/styleguide/go/decisions#assertion-libraries)), and it can't be automated: no tool can tell the two kinds of failure apart.

When several tests share validation logic too complex for a table, have the shared function **return** a value, usually an `error`, and leave the judging to the test function. A helper that asserts the contract itself can't serve a test that needs to claim something different, and its failure loses the call site's context. [(Go best practices.)](https://google.github.io/styleguide/go/best-practices#leave-testing-to-the-test-function)

**A helper that calls `t.Fatal` is named `must…`**, as in `mustOpenFixture` or `mustWriteFile`. This local convention extends Go's `Must` prefix, which strictly means *panics*, to tests, where aborting goes through `runtime.Goexit()` instead. The name pays off at the call site. `t.Fatal` only acts on the goroutine running the test, so a `must…` helper [must not be called from a goroutine the test spawned](https://google.github.io/styleguide/go/best-practices#dont-call-tfatal-from-separate-goroutines): from another goroutine the abort is lost and the test carries on. Nothing else at the call site would say so.

Where helpers live:

- after the last test that uses them, the same rule as for [production declarations](organization.md#declaration-order)
- in their own file, once several test files in the package share them
- in their own package only when the tooling is shared across packages.

## Test file names

**Name a test file after what it tests: the source file when the mapping is one-to-one, the subject otherwise.** You open a `_test.go` to find the tests for a given subject, so naming it after that subject keeps the search reliable when the subject does not match a single source file. [`crypto/rsa/pss_test.go`](https://cs.opensource.google/go/go/+/refs/tags/go1.27.1:src/crypto/rsa/pss_test.go) covers a scheme spread across `rsa.go` and `fips.go`, and [`unicode/script_test.go`](https://cs.opensource.google/go/go/+/refs/tags/go1.27.1:src/unicode/script_test.go) covers one subject out of the several that share `tables.go`.
