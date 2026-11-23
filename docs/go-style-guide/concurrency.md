# Concurrency

This file covers cancellation, goroutine lifetimes, channels and contexts.

## Canceling a blocking function

**On cancellation, return `ctx.Err()` from work that has an end of its own and `nil` from work that does not.**

Work with an end of its own is the first case: a batch, a drain, a read that reaches EOF. Stopped midway means *partially done*, and a caller that cannot tell that from *done* records a partial run as a complete one. The cancellation carries information:

```go
// Import stores every record of recs in dst. If ctx is canceled first, it
// returns ctx.Err(): the import is then incomplete.
func Import(ctx context.Context, recs []Record, dst Store) error {
	for _, r := range recs {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := dst.Put(r); err != nil {
			return fmt.Errorf("storing record %s: %v", r.ID, err)
		}
	}
	return nil
}
```

When a genuine failure is in hand as well, [what to return](judgment.md#reporting-a-cancellation-alongside-a-real-failure) depends on whether the failure tells the caller something new.

A subscription to a message stream is the second case. A stream has no last message: nothing in the data says "that was everything", so it ends only because you stopped it or because it broke. Being stopped is its normal exit:

```go
// Run handles events from src until ctx is canceled, then returns nil.
// It returns an error when src fails, unless ctx is already canceled:
// by then the error is most likely the cancellation tearing down the
// connection, so it counts as the stop.
func (s *Subscriber) Run(ctx context.Context) error {
	for {
		e, err := s.src.Next(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("receiving event: %v", err)
		}
		s.handle(e)
	}
}
```

`Next` blocks until an event arrives or `ctx` is done, which works only because the client closes or sets a deadline on the connection when `ctx` is done ([blocking calls nothing can interrupt](#blocking-calls-nothing-can-interrupt)). The error is checked before the context so that an event `Next` already delivered is handled, not dropped. The doc comment's second sentence states what this loop returns when a failure and the stop coincide.

Returning `ctx.Err()` from `Run` would look harmless, since it is true: the context *was* canceled. The cost shows in how a caller collects the returns. The usual caller runs such loops in a group and turns whatever the group returns into the exit code:

```go
g, gctx := errgroup.WithContext(ctx) // ctx is canceled at shutdown
g.Go(func() error { return sub.Run(gctx) })
g.Go(func() error { return Import(gctx, recs, store) })

if err := g.Wait(); err != nil {
	return err // becomes the exit code
}
```

If `Run` returned `ctx.Err()`, every normal shutdown would end there, reported as a failure. Filtering at that site does not fix it:

```go
// Also swallows an Import stopped halfway.
if err := g.Wait(); err != nil && !errors.Is(err, context.Canceled) {
	return err
}
```

`Import` stopped halfway returns the same `context.Canceled`, and the first case says that one is worth reporting. Only the function that returns it knows which of the two it is. [`http.Server.Serve`](https://pkg.go.dev/net/http#Server.Serve) tells them apart with a dedicated sentinel, `ErrServerClosed`, at the price of a filter every caller must write and any caller can forget. Returning `nil` asks nothing of the caller.

There is also a rarer cost. A group keeps one error: [`errgroup.Wait`](https://pkg.go.dev/golang.org/x/sync/errgroup#Group.Wait) returns the *first* non-nil error and drops the rest. Picture a shutdown where, at that same moment, one goroutine is failing for a real reason, a write returning "no space left on device". If the stopped goroutines return `ctx.Err()`, whichever arrives first takes the slot, and the real failure is most likely lost. If they return `nil`, they drop out of the race. The slot doesn't automatically go to the failure, because a goroutine with a partial run to report also competes for it, and legitimately. But every return that had nothing to say is out of the running.

The race needs a cancellation from outside the group, such as a shutdown or a timeout you set. When nothing but the group's own first error cancels its context, `errgroup` stores that error before canceling. A worker woken by `<-ctx.Done()` then finds the slot already taken.

Take the errgroup documentation's [pipeline example](https://pkg.go.dev/golang.org/x/sync/errgroup#example-Group-Pipeline). Its `MD5All` hashes every file under a directory: one goroutine walks the tree and twenty others hash the files it finds. Each returns `ctx.Err()` when stopped, as the first case asks: the walk has an end, and so does the channel of paths. `MD5All` is called with a context nothing cancels, so only the group's first error can stop it, and the race never happens. Pass it a context a shutdown can cancel, and a hasher stopped midway can return at the same moment as a real failure elsewhere. That hasher is the legitimate competitor described above: whichever of the two takes the slot, `MD5All` returns an error and no map, so its caller knows the run is incomplete.

A function that takes a context cannot know whether the group running it can be canceled from outside, and does not need to. The rule at the top of this section looks only at the function's own work.

A loop that can only be stopped, and never fails, returns no `error` at all ([signal every failure](error-handling.md#signal-every-failure-with-an-error)).

When a function returns `nil` on cancellation, say so in its doc comment, as `Run`'s first sentence does. Callers assume the `ctx.Err()` contract ([Google](https://google.github.io/styleguide/go/best-practices#documentation-conventions-contexts)), so `nil` is the surprise worth stating.

`context.Canceled` is also a *matchable* sentinel: `net` and `os/signal` define error types whose `Is` method exists only to keep `errors.Is(err, context.Canceled)` working. On the branch where you *do* propagate it and a caller matches it, [`%w` is allowed](error-handling.md#wrapping-and-propagation) as for any other matched error.

## Waiting for goroutines

**Every goroutine is waited for on a path that reaches `main`.**

A goroutine is not garbage-collected; it runs until it returns ([Go blog](https://go.dev/blog/pipelines)). So every goroutine needs an observable end ([Google](https://google.github.io/styleguide/go/decisions#goroutine-lifetimes)) and someone who blocks until that end arrives: a [`sync.WaitGroup`](https://pkg.go.dev/sync#WaitGroup) for several, a done channel for one ([Uber](https://github.com/uber-go/guide/blob/master/style.md#wait-for-goroutines-to-exit)). The waiter need not be the function that started the goroutine, since the wait may move up the stack. But a waiter exists, and nothing outlives `main` unwaited, except for the one exclusion below.

The wait pays off twice, at different moments. While the process runs, it bounds cost. A goroutine holds its stack, an OS thread whenever it sits in a system call, and every heap object its frames still reach, and that cost grows without bound anywhere goroutines are started repeatedly. At `main`'s exit that cost no longer matters, since the kernel reclaims all of it. What the wait buys there is *completion*: a `defer` in a goroutine the process outruns never runs, so the buffer it meant to flush stays unflushed and the temporary file it meant to remove stays on disk. The exclusion below is allowed exactly where the wait buys neither.

Don't start a goroutine and forget it, and don't abandon goroutines on an early return. A well-known pipeline pattern abandons its workers when it returns early on error, and says so ([Go blog](https://go.dev/blog/pipelines)). That is a deliberate latency optimization, and this repo does not adopt it: an early return waits for its goroutines like any other.

## Blocking calls nothing can interrupt

**Start a goroutine on a blocking call only if something other than the goroutine can make the call return.**

[The wait](#waiting-for-goroutines) ends only when something makes the blocking call return, and a context cannot. It is a channel and a flag, so it preempts nothing, and `select` composes channel operations, not system calls. What ends an in-flight read is acting on the descriptor underneath it, with a deadline or a close: [`net.Conn`](https://pkg.go.dev/net#Conn) specifies that closing it unblocks any blocked `Read` or `Write`.

So the question is whether the call *can* be canceled, whether or not it ever *will* be. For a file, that is settled where the value is built, not where shutdown arrives:

- `os.Pipe` and anything from `net` return a descriptor registered with the poller, so `SetReadDeadline` and `Close` each unblock a blocked reader.
- `os.Open` does not, for a regular file or a directory: epoll does not take disk files, and kqueue misreports them (on macOS, FIFOs too). That costs nothing while the file is local, since such a read returns instead of blocking. On a network or FUSE mount it can hang, and then nothing ends it: [the proposal to give the runtime a way to terminate such a syscall](https://github.com/golang/go/issues/41054) was declined.
- [`os.NewFile`](https://pkg.go.dev/os#NewFile) over a descriptor you were handed (`os.Stdin`, a socket-activation fd, an `ExtraFiles` entry) is pollable only if that descriptor already carried `O_NONBLOCK`, which is the launcher's choice and not yours. A shell does not hand `os.Stdin` down that way, so `SetReadDeadline` returns [`ErrNoDeadline`](https://pkg.go.dev/os#ErrNoDeadline), and while a read is in flight, `Close` returns `nil` without closing the descriptor or unblocking the read. Setting the flag yourself doesn't help either: it lives on the open file description, which you share with whoever launched you.

Away from files the question is the same, and the API rarely answers it. A cgo call into a blocking C function cannot be interrupted at all: the runtime cannot preempt a thread that is inside C, and nothing in Go reaches into it. A missing `context` parameter, on the other hand, settles nothing: a receive ends when the sender closes the channel, and a lock is released by whoever holds it. What matters is whether you can name the party who ends the call, and a dependency that hides what it waits on leaves you unable to name one.

Ask when you start the goroutine, because by shutdown there is nothing left to reach for: getting an interruptible call is part of starting the goroutine. Where no interruptible call can be had, write the exclusion at the site. Name the call, say the wait does not cover it, and hand the responsibility back, the way [`http.Server.Shutdown`](https://pkg.go.dev/net/http#Server.Shutdown) excludes hijacked connections by name.

```go
// Excluded from the shutdown wait: fd 0 arrives blocking from the shell, so this
// read cannot be unblocked and the goroutine may outlive main. It defers no cleanup,
// so nothing is left half-done — but a line already read is dropped, and a caller
// that cannot afford that has to stop feeding it before shutdown, because the wait
// will not.
go readLines(os.Stdin, lines)
```

Only a goroutine started once per process, with nothing deferred, may be excluded: when the process exits before it returns, no cleanup is left undone. It can still drop a value it read and never delivered, and the exclusion comment says so, as the one above does. A goroutine started per request or per connection is never excluded: each one left running is a leak.

## Closing a channel

**Only the sender closes a channel, and only to signal that it is done.**

Closing is not cleanup: an unclosed channel is collected like any other value and does not leak. Closing tells receivers that no more values are coming ([Go blog](https://go.dev/blog/pipelines)). The sender is the only party that knows it has finished, so it is the one that may close. A receiver that closes is a bug, because a later send on a closed channel panics. And because closing is a signal and not an obligation, close only when a receiver needs the signal; otherwise leaving the channel open is fine.

## Channel direction

**A channel in a signature grants only the direction it uses:** `chan<-` to send, `<-chan` to receive.

This is the same move as sizing an interface to the methods a caller uses ([who declares it](type-design.md#who-declares-it)): give the collaborator exactly the capability you use. It also makes the previous rule mechanical, since `close` on a `<-chan` does not compile, so a receiver *cannot* close.

```go
func produce(out chan<- Event) // sends, may close
func consume(in <-chan Event)  // receives, cannot close
```

Where nothing crosses a boundary, the same rule gives a bare `chan T`. One case is a struct field on the type that owns the channel and both sends on it and closes it. Another is a type that only stores channels and hands them out for others to use, and so commits to no direction.

## Buffering and overflow

**A buffer is `0` or `1`, or a size its comment accounts for.** The [comment](comments.md#when-a-comment-earns-its-place) sits at the `make` and names a real quantity the size counts (the number of senders, a concurrency limit, a documented queue depth) or, for a size picked to smooth load, a [measured gain](judgment.md#performance-over-simplicity); without one, the number reads as a guess.

```go
// Good: sem holds one token per running download, so at most maxDownloads run at once.
sem := make(chan struct{}, maxDownloads)
```

Without that comment, the next reader cannot tell where the number comes from, so they cannot tell when it stops being right:

```go
// Bad: nothing says where 10 comes from.
results := make(chan Result, 10)
```

**A channel that can fill has an owned, observable overflow policy.** A smoothing buffer guarantees nothing about how full it gets, so this applies to it like any other. When a channel fills, the sender either blocks (back-pressure) or drops. Removing the bound, by growing a slice behind the channel or starting a goroutine per send, only trades a full channel for memory that grows without limit. Blocking and dropping are both legitimate, but a drop must be *counted*: a silent drop loses information without anyone seeing that it was lost. And only interchangeable values may be dropped at all. In the standard library, [`signal.Notify`](https://pkg.go.dev/os/signal#Notify) drops a signal it cannot deliver, which on a one-slot channel registered for one signal repeats the one already pending, and the [leaky buffer in Effective Go](https://go.dev/doc/effective_go#leaky_buffer) drops a spare buffer the GC can reclaim. Neither drops a unique fact.

Beyond its default of one or none, Uber's ["channel size is one or none"](https://github.com/uber-go/guide/blob/master/style.md#channel-size-is-one-or-none) is really a checklist: how the size is chosen, what keeps the channel from filling, and what happens when it does. The two rules above answer that checklist.

## Context

**`context.Context` is the first parameter of a function, and never a struct field.**

A context carries the caller's deadline and cancellation, so the caller is the one who sets it, which it can only do if the context arrives as an argument. Stored in a struct, the context is fixed at construction, and the call site hides it: the reader of `w.Fetch()` cannot see what deadline the call is subject to, and its caller cannot give it one. A struct that lives no longer than one call doesn't help: giving per-call control back still costs a copy of the whole struct, which is what [`http.Request.WithContext`](https://pkg.go.dev/net/http#Request.WithContext) exists for. Google [states the same rule flatly](https://google.github.io/styleguide/go/decisions#contexts).

The one case where the context cannot arrive as an argument is a signature you do not control, such as an interface you must satisfy, where there is no argument to put the context in. That takes a `//nolint:containedctx` with the reason written at the field.
