# Judgment calls

Most of this guide is mechanical: a question with one right answer, argued once and applied everywhere. This file collects the exceptions: questions the guide deliberately leaves to judgment, each with a standing method for exercising that judgment, so the method is argued once here instead of at every site that needs it.

## Performance over simplicity

**A more complex form is justified only when its gain is shown, and only when that gain outweighs the added complexity.** The simple form is the default. Reaching for a faster-looking one on instinct (a pointer to dodge a copy, a bigger buffer to dodge a stall) trades a shape that is obviously correct for one that has to be verified, with nothing but a guess behind it. Show the gain before choosing the complex form, not after a review comment asks for it. Show it again when the toolchain or the shape of the data changes: what you showed holds for the toolchain and data you showed it on, and grants no standing exemption.

**The evidence required scales with the complication, and it is recorded where the complication lives.** A benchmark, a profile, a bug the change closes, and an input whose size nothing bounds each show a gain. The cheap ones count as fully as the expensive ones: the rule is met by whichever form answers the question you are asking. An unbounded input makes its own case: wherever the complex form starts to win, the input can grow past that size. A bounded one does not, and the form that looks asymptotically better is regularly the slower one at the sizes a program sees. Whatever the form, record it next to the complication it pays for, so the next reader can check it instead of taking it on trust. A number with no route back to how it was obtained cannot be checked, so it is not evidence.

## Reporting a cancellation alongside a real failure

A function whose context is canceled can hit a second error on its way out. The process it waits on exits with an error, or the file it writes fails to close. The function still returns a single `error`, so it has to choose what goes in it. The error's starting value is fixed: the context's error when the work has an end of its own, and `nil` when being stopped is its normal exit. The judgment is whether the second error tells the caller something new. Drop it if not, add it if so, and say in the doc comment which you did.

**Say in the doc comment what you return.** The signature doesn't show it, and a caller who guesses wrong writes the wrong `errors.Is`.

**When the work has an end of its own, return the context's error.** A download or a command [has an end of its own](concurrency.md#canceling-a-blocking-function). It finishes when the job is done, so a cancellation cuts it short, and that is worth reporting. A caller higher up can then match the cancellation, for instance a handler that turns `context.DeadlineExceeded` into a 504, as long as each layer in between wraps the error with `%w`.

**Drop a second error that only repeats the cancellation.** Here canceling closes the connection, so the read fails because of the cancellation and says nothing more:

```go
// Fetch reads the whole response from conn. If ctx is canceled first, Fetch
// returns ctx.Err(), since the read error that follows most likely only
// reports the connection the cancellation closed.
func Fetch(ctx context.Context, conn net.Conn) ([]byte, error) {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	data, err := io.ReadAll(conn)
	if err != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return data, err
}
```

**Add a second error that tells the caller something new.** That covers an error unrelated to the cancellation, such as a file that fails to close afterwards. It also covers an error the cancellation caused, when it shows what state the cancellation left behind. How you add it follows the [wrapping rule](error-handling.md#wrapping-and-propagation).

**Join the two with `errors.Join` when a caller matches the second error.** The caller of `Wait` reads the exit code from `*exec.ExitError`. Killing a process ends `Wait`, and so does the process exiting on its own just before the kill. Only the exit error tells the two apart.

```go
// Wait waits for the started cmd to exit. If ctx is canceled first, Wait
// kills the process and returns ctx.Err() joined with the exit error, which
// tells a killed process from one that had already exited.
func Wait(ctx context.Context, cmd *exec.Cmd) error {
	stop := context.AfterFunc(ctx, func() { _ = cmd.Process.Kill() })
	defer stop()

	err := cmd.Wait()
	if err != nil && ctx.Err() != nil {
		return errors.Join(ctx.Err(), err)
	}
	return err
}
```

**When no caller matches the second error, keep only its text.** Wrap the context's error with `%w` and format the other with `%v`. `Save` does this with a failed close:

```go
// Save writes recs to path. If ctx is canceled first, Save stops and returns
// ctx.Err(), with the error from closing the file in its text if that fails
// too.
func Save(ctx context.Context, path string, recs []string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	for _, r := range recs {
		if err := ctx.Err(); err != nil {
			if cerr := f.Close(); cerr != nil {
				return fmt.Errorf("%w (closing file: %v)", err, cerr)
			}
			return err
		}
		if _, err := fmt.Fprintln(f, r); err != nil {
			_ = f.Close()
			return err
		}
	}
	return f.Close()
}
```

**When being stopped is the work's normal exit, return `nil` in place of the context's error.** A stream subscriber works this way (`Run` in [Canceling a blocking function](concurrency.md#canceling-a-blocking-function)). Return the second error alone when it tells the caller something new, and `nil` when it only repeats the cancellation.
