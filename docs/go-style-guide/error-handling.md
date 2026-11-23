# Error handling

A function that can fail at runtime (a full disk, a network timeout, a malformed config file) [returns an `error`](#signal-every-failure-with-an-error), and its caller decides what to do with it. The function does not take that decision away by [panicking](#no-panic) or [ending the process](#no-osexit-outside-main).

What the `error` then looks like depends on one question: **will a caller branch on it** (`errors.Is`, `errors.AsType[T]`, a `switch`), or is it a diagnostic string that only ever reaches a log? The answer decides [the error's form](#choosing-an-error-form), whether to [wrap it](#wrapping-and-propagation), and how it is [named](naming.md#error-naming). The file also covers how an error is [worded](#name-the-operation-not-the-failure), [the rule that each is handled once](#handle-each-error-once), and when a [switch over an enum or sum type](#switches-over-enums-and-sum-types) needs a `default`.

## Signal every failure with an `error`

**Report every failure through an `error`, never an in-band value a legitimate result could also carry.** A `bool` is fine when it speaks for itself, as in a lookup into an in-memory map; a lookup that [can also fail](#a-lookup-that-can-also-fail) carries its absence in the error instead. Anything less clear than that `bool` is an `error`.

**Return an `error` only when some path returns a non-nil one, unless the signature is imposed from outside.** An `error` that is always `nil` makes every caller write a branch that never runs and no test can reach:

```go
// Bad: no path returns an error, yet every caller handles one.
func (n *Notifier) Mute() error {
	n.muted.Store(true)
	return nil
}

if err := n.Mute(); err != nil { // never true
	log.Printf("muting notifier: %v", err)
}
```

Drop it: `func (n *Notifier) Mute()`. Don't keep one for a failure that might come later either. Adding it later costs callers, interfaces and test doubles once, and only if the failure comes. The dead branch costs every call site now.

The exception is a signature imposed from outside. A type that must satisfy an interface takes the interface's `error` even when it never fails, and its doc comment says so, as `bytes.Buffer` does to be an `io.Writer`:

```go
// Write appends the contents of p to the buffer, growing the buffer as needed.
// The return value n is the length of p; err is always nil. […]
func (b *Buffer) Write(p []byte) (n int, err error)
```

A build-tagged function has its signature imposed the same way, by its counterpart for the platform where the call can fail:

```go
//go:build !linux

// dropCapabilities has no Linux capabilities to drop here, so it always returns nil.
func dropCapabilities() error { return nil }
```

A func literal that only adapts to a signature, such as the `func() error` that `errgroup.Go` takes, returns `nil` with no comment. For a `poller.Run` that returns nothing: `g.Go(func() error { poller.Run(gctx); return nil })`.

An interface or function type this repo declares is not imposed from outside, so it excuses nothing on its own. Its method returns `error` only when some production implementation can fail; a test double built to fail does not count.

```go
type publisher interface {
	Publish(ctx context.Context, e Event) error // the bus implementation can fail
}

// Bad: only failingClock, in clock_test.go, ever returns one.
type clock interface {
	Now() (time.Time, error)
}
```

## No `panic`

**Return an `error` to the caller rather than panicking.** An `error` carries context up through its callers: each level names the operation it was attempting, and the caller chooses what to do. A `panic` loses all of that. The stack it prints names where the program blew up, not what the caller was trying to accomplish, and no frame in between gets to add its own context or recover.

The one sanctioned `panic` is the `Must…` idiom ([`regexp.MustCompile`](https://pkg.go.dev/regexp#MustCompile), [`template.Must`](https://pkg.go.dev/text/template#Must)), and only over static arguments: a literal or constant written by the developer, so any failure is guaranteed at every build, whatever the runtime data. It is forbidden as soon as an argument derives from a runtime value, which is the same limit the [do-not-`panic`](https://go.dev/wiki/CodeReviewComments#dont-panic) convention sets. Tests are exempt: `Must…` is freely usable there (see the `must…` helper convention in [`tests.md`](tests.md#helpers)).

A broken invariant is not a second sanctioned case, because it never produces a site to panic at: downstream code trusts its inputs and writes no check for states some caller was responsible for preventing ([ADR 0001](../adr/0001-invariant-responsibility.md)).

## No `os.Exit` outside `main`

**Only `main` calls `os.Exit` or `log.Fatal` (which calls it).** `os.Exit` ends the process immediately. It skips every pending `defer`, so any resource a `defer` would release is leaked, and it denies every caller up the stack the chance to recover or add context. Only `main` decides whether the process exits.

```go
// Bad: the deferred Close never runs, and a caller that would fall back
// to a default config never gets the chance.
func loadConfig(path string) Config {
	f, err := os.Open(path)
	if err != nil {
		log.Fatalf("opening config %q: %v", path, err)
	}
	defer f.Close()

	cfg, err := decodeConfig(f)
	if err != nil {
		log.Fatalf("decoding config %q: %v", path, err)
	}
	return cfg
}
```

Return `(Config, error)` instead, each `log.Fatalf` becoming a `return Config{}, fmt.Errorf(…)`: the `defer` then runs, and the caller decides.

## Wrapping and propagation

**Wrap with `%w` if and only if a caller should be able to match the inner error.** Wrapping is an act of API design. A wrapped error becomes documented API: the sentinel or type it exposes gets a godoc comment, and the function returning it says so. `%w` exists so `errors.Is`/`errors.As` can walk past every level of context text straight to that sentinel or type. [`fmt`'s `%w` verb](https://go.dev/blog/go1.13-errors) is the only formatting directive that preserves this chain; `%v` cuts it.

There is no exception for the standard library. An `os.ErrNotExist` is wrapped only when a caller actually matches it, never "because it's free."

Three forms, one per intent:

```go
fmt.Errorf("loading template %q: %w", name, err) // wrap — a caller matches the inner error
fmt.Errorf("loading template %q: %v", name, err) // cut the chain, keep the inner error's text
errors.New("template is empty")                  // cut the chain, drop the inner error's text
```

**Default to `%v` when cutting the chain.** The error is logged only once, where it is [handled](#handle-each-error-once), so the one log line it gets has to tell the whole story. `%v` keeps the inner error's message in it.

Use `errors.New` instead when the inner message adds nothing, or tells the caller something it shouldn't know: `"sql: no rows in result set"` reveals what storage sits behind the API.

When matching, prefer `errors.AsType[T]` over `errors.As`. It returns the typed value instead of writing through a pointer.

## Choosing an error form

**A caller that branches on the error gets a sentinel, one that also reads a value from it gets a type, and any other error stays non-matchable.**

```go
errors.New("empty template")                                      // no caller branches
fmt.Errorf("parsing line %d: %v", n, err)                         // no caller branches; values in the message
var ErrTemplateNotFound = errors.New("template not found")        // a caller branches → errors.Is
fmt.Errorf("reading template %q: %w", name, ErrTemplateNotFound)  // same sentinel, values in the message
type ValidationError struct{ Field string }                       // a caller reads Field → errors.AsType
func (e ValidationError) Error() string { return "invalid " + e.Field }
```

You can't know whether a future caller will want to match an error, so don't guess. **Default to the non-matchable form.** Promote it to a sentinel when a concrete caller branches on it, and to a type when that caller also reads a value from it. [Wrapping with `%w`](#wrapping-and-propagation) follows the same rule: a caller that exists gets matchability, one that might exist later does not. Promotion has a real cost when it comes, since each `%v` along the path becomes `%w` and the sentinel or type becomes documented API. Paying it on demand is still cheaper than carrying a speculative contract nobody may ever match.

Whether a caller branches on an error also fixes what a test may assert about it. An error a caller branches on can be asserted by identity; any other error only by the plain fact that it failed, [never by its wording](tests.md#what-to-test). Choosing an error's form also decides how its tests check it.

## A lookup that can also fail

**When a lookup can fail for a reason other than the thing being absent, absence is one of its errors.** The function returns an `error` either way, so a separate `bool` splits one question across two channels: a caller reading `(v, false, nil)` against `(v, false, err)` has to branch twice to learn whether it got a value. One channel already carries every outcome the call has, absence included. That is why `(T, bool, error)` does not occur, and why the scale in [`type-design.md`](type-design.md#signaling-absence) stops at the lookups that cannot fail any other way.

The error takes the ordinary form: a sentinel where a caller branches on "not there" specifically, and a plain non-matchable error where every caller treats a missing thing the way it treats a broken disk.

```go
// ErrNotStored reports that no entry is stored under the key.
var ErrNotStored = errors.New("no entry stored")

func (s *Store) Load(key string) (Entry, error) {
	data, err := os.ReadFile(s.pathFor(key))
	if errors.Is(err, fs.ErrNotExist) {
		return Entry{}, ErrNotStored
	}
	if err != nil {
		return Entry{}, fmt.Errorf("reading entry %q: %v", key, err)
	}
	return decode(data)
}
```

This caller justifies the sentinel: it substitutes a default for a missing entry, where a failed read has nothing to substitute.

```go
e, err := entries.Load(key)
if errors.Is(err, store.ErrNotStored) {
	return defaultEntry(), nil
}
if err != nil {
	return store.Entry{}, fmt.Errorf("loading entry %q: %v", key, err)
}
return e, nil
```

`fs.ErrNotExist` is translated instead of propagated. Passed through, it would make that branch an assertion about the disk: `errors.Is(err, fs.ErrNotExist)` still compiles once the entries move into a database, and silently stops being true.

## Name the operation, not the failure

**Start an error string with the operation or the condition, not with `failed to`, `error`, or `could not`.** The error's type already says it is a failure. Repeating that in the text adds nothing and [*stutters*](https://github.com/uber-go/guide/blob/master/style.md#error-wrapping) through the message: every level says the same word and only the last segment carries information.

```go
// bad — every level repeats the obvious
err := fmt.Errorf("failed to read template %q: %w", name, os.ErrNotExist)
err = fmt.Errorf("failed to render template %q: %w", name, err)
err = fmt.Errorf("failed to notify user %d: %w", id, err)
// err: failed to notify user 42: failed to render template "welcome": failed to read template "welcome": file does not exist
```

```go
// good — every level names its operation; the failure is implicit
err := fmt.Errorf("reading template %q: %w", name, os.ErrNotExist)
err = fmt.Errorf("rendering template %q: %w", name, err)
err = fmt.Errorf("notifying user %d: %w", id, err)
// err: notifying user 42: rendering template "welcome": reading template "welcome": file does not exist
```

The `good` message reads like a path, from general to specific. In the `bad` one, only the last segment says anything.

What to write instead depends on whether you are prefixing an inner error:

- **Prefixing an inner error** (`%w` or `%v` of an `err`): name the operation you were performing, as a gerund: `resolving glob %q: %w`. A gerund with no inner error after it is a defect: it promises one and never delivers it.
- **Root cause** (`errors.New`, or a `fmt.Errorf` that formats only a value): state the condition as a noun phrase: `unknown event type %q`, `empty template`.

The full message then has a grammar: gerunds naming the enclosing operations, down to the final noun phrase that is the actual fault. `unable to` and `cannot` disappear on their own, since neither a gerund nor a noun phrase contains them. An error string is not capitalized and carries no trailing punctuation, per the usual Go convention.

## Handle each error once

**Log an error or return it, never both.** Log it exactly where it stops propagating, which is where it is handled:

- a structural boundary: `main`/init, the outermost handler of an inbound request, or a goroutine with no way to hand its error back;
- or a deliberate match-and-degrade site mid-stack.

The boundary is logical, not a fixed list of places: a goroutine running in an `errgroup` or writing to an error channel *returns* its error instead of logging it, because it still has a way to hand it back. Lower-level library packages (parsers, storage, domain computations) never log an error they return.

```go
// Bad: logged here, then logged again by whoever handles the returned error.
if err != nil {
	s.logger.ErrorContext(ctx, "loading config", "path", path, "err", err)
	return fmt.Errorf("loading config %q: %v", path, err)
}

// Good: returned with its context; the site that handles it logs it once.
if err != nil {
	return fmt.Errorf("loading config %q: %v", path, err)
}
```

**Log at `Error` when the operation breaks for good, at `Warn` when the code degrades past an error someone should look at later, and at `Debug` when the degradation is expected and nobody needs to look at it.** An alert or an operator's filter keys on `Error`, so a handled error logged there raises an alarm for nothing broken, and a real breakage logged at `Warn` raises none. Likewise, an expected degradation logged at `Warn` fills what someone reviews later, and the one entry that needed a look gets lost among them.

**A logging site uses the injected logger and passes along the `context.Context` it has in scope.** The injected logger carries what wiring attached to it, such as a `component` field from `logger.With`, and it is the one a test replaces with a logger over a recorder to [count records per level](tests.md#what-to-test). A global logger is shared by the whole process: while a test points it at a recorder, every test running alongside writes into the same recorder, so that test cannot [run in parallel](tests.md#parallelism). The one exception is `main` before wiring completes: a fatal setup error there happens before the injected logger or any context exists.

## Switches over enums and sum types

**List every member; write a `default` only where a value outside the set can arrive or no linter checks the switch.**

For a set you declare, make it checkable and let the linter do the checking:

- Integer/string enum: a named type with declared constants, every one listed as a case; the `exhaustive` linter flags a missing one. On a value built in the program or already matched at the boundary, leave the `default` out: it is a branch that can only run on a bug, dead code no test exercises.

  A `String()` method is where that bug shows up: `fmt` calls it on every value of the type it prints, including the zero of an `iota + 1` enum left unset in a struct. Its `default` returns `T(n)`, the form `stringer` generates, so the log shows the stray number instead of hiding it:

  ```go
  func (p Priority) String() string {
  	switch p {
  	case PriorityLow:
  		return "low"
  	case PriorityHigh:
  		return "high"
  	default:
  		return fmt.Sprintf("Priority(%d)", p)
  	}
  }
  ```

- Interface: declare a sum type and switch on the concrete types with no `default`; `gochecksumtype` enforces exhaustiveness there. The shape is a directive plus an unexported method that only members implement:

  ```go
  //sumtype:decl
  type Command interface{ isCommand() }

  func (JoinCommand) isCommand()  {}
  func (LeaveCommand) isCommand() {}
  ```

The switch that first matches a value parsed from an external log, a wire format or a config string is [the boundary](type-design.md#converting-from-outside). It lists every member and has a `default` that returns an error or logs the value and drops it. Like any code, it [does not panic](#no-panic) on a value that came from outside the program. The `default` does not weaken the check: a member added later and left out still fails lint.

```go
func newPayload(raw string) (any, error) {
	switch EventKind(raw) {
	case EventKindJoin:
		return new(JoinPayload), nil
	// ... every other EventKind ...
	default:
		return nil, fmt.Errorf("unknown event kind %q", raw)
	}
}
```

Where no linter can check the switch (an `any` payload, a type switch over types another module owns and could extend), the `default` is the only thing that catches a missing case, so write it.

A switch that deliberately handles a subset of a shared stream, such as a webhook receiver acting on two event types out of all those the sender delivers, carries `//exhaustive:ignore` right above the `switch`, the reason on the comment line above it, and a `default` that ignores the rest. The directive stands alone on its line, since the linter rejects any text after it:

```go
// The CI runner builds on pushes and pull requests; the webhook delivers every repository event.
//exhaustive:ignore
switch delivery.Event {
case EventPush, EventPullRequest:
	enqueueBuild(delivery)
default:
	// not a build trigger
}
```
