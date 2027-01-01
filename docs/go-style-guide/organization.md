# Code organization

This file covers where files, declarations and packages go. Naming belongs in [`naming.md`](naming.md), and the shape of a type in [`type-design.md`](type-design.md).

## File names

No convention across the repo: `httpclient.go` and `http_client.go` are equally fine; [Google's guide](https://google.github.io/styleguide/go/decisions#underscores) states outright that filenames are not Go identifiers and need not follow identifier rules. Nothing here is worth a rule.

**In `model`, `X_words.go` declares words and every other non-test file card text** ([ADR 0004](../adr/0004-model-words-and-card-text.md)): a file's name says which of the two layers it holds.

**Move a package comment into its own `doc.go` once it outgrows a few lines.** This one holds in every package, and is stated because it is a choice and not a language rule.

## Declaration order

**A file is a sequence of type groups: the `type`, then its typed constants and variables, then the conformance assertion, then the constructor and the methods, each followed by its helpers. A function that belongs to no group goes after the last group.**

```go
type Priority int

const (
	PriorityLow Priority = iota + 1
	PriorityNormal
	PriorityHigh
)

func ParsePriority(s string) (Priority, error) { /* ... */ }

func (p Priority) String() string { /* ... */ }

type Queue struct {
	min Priority
}

func NewQueue(min Priority) *Queue { /* ... */ }

func (q *Queue) Push(item string, p Priority) { /* ... */ }
```

**A typed constant or variable sits with the type it names.** A type and the values it may hold are one fact written twice. When they are adjacent, a reader who reaches the type sees its members without going to look, and adding a member touches one place in the diff instead of two.

**A conformance assertion (`var _ Handler = (*X)(nil)`) sits with the type it pins, ahead of the constructor.** The assertion exists to break the build the moment a method signature drifts away from the interface. In some other file, the compiler still catches the drift but points at a line the change never touched, so the reader chases a failure into a file with no edit in it. The next person renaming a method also has no way to know, from the type's own declaration, that anything was promised about it. It goes ahead of the constructor because it is a claim about the type, while the constructor is about making one.

**Methods are grouped by receiver and ordered by call order, not exported-first.** A helper sits after its caller, whether it takes a receiver or not, and a caller's helpers follow it depth-first, in the order it calls them:

```go
func (im *Importer) Import(path string) error { /* calls readHeader, then decodeRows */ }

func readHeader(r *csv.Reader) (map[string]int, error) { /* calls columnIndex */ }

func columnIndex(header []string, name string) (int, error) { /* ... */ }

func decodeRows(r *csv.Reader, cols map[string]int) ([]Record, error) { /* ... */ }
```

A function and the helpers it calls then read as one unit: in a straight read-through, in a diff that touches both, and after a jump-to-definition that lands next to the related code. Exported-first sorts by visibility, which the identifier already shows on sight, and it pays for that by splitting a method from its own helpers.

Call order ranks a caller against its helpers. Two methods where neither calls the other, such as `Push` and `Pop`, keep the order the author gives them.

**A helper with several callers in one group is placed as a helper of the last one.** Every call to it then points down the file, and its position shows that it serves more than the function just above it:

```go
func (c *Cmd) Do() error { /* calls c.apply(c.diff) */ }

func (c *Cmd) Undo() error { /* calls c.apply(c.diff.inverse()) */ }

func (c *Cmd) apply(d diff) error { /* ... */ }
```

**A method stays in its receiver's group, even when another type's methods call it.** Reading a type's group then shows everything the type can do, and moving a caller never drags a method along with it.

**A function without a receiver joins a group when it returns that group's type, or else when only that group calls it.** A function that returns the type goes in the constructor slot, no matter who calls it, as `NewQueue` and `ParsePriority` do above. One that only the group calls sits after its caller like any helper. Any other function goes after the last group: called from two types, it belongs to neither, and placing it inside one would tell the reader that only that type uses it.

```go
func (p Priority) String() string { /* calls title */ }

// ... the Queue group ...

func (q *Queue) Describe() string { /* calls title */ }

// ... the Job group ...

func title(s string) string { /* ... */ }
```

Only callers in the same file count when a function is placed by its callers. One with no caller in this file goes after the last group.

[Uber's guide](https://github.com/uber-go/guide/blob/master/style.md#function-grouping-and-ordering) asks for both "rough call order" and "exported before unexported," which conflict as soon as a type has two exported methods with their own helpers:

```
call order:      Do, doStep, Undo, undoStep
exported-first:  Do, Undo, doStep, undoStep
```

`Do` and `Undo` don't call each other, so `Do` comes first only because the author put it there.

This repo resolves the conflict toward call order, which keeps `doStep` next to `Do`.

No tool can define call order, so this ordering is kept by hand or not at all. This repo accepts that cost.

## Package layout

No convention. No source prescribes one, and the only signal available, "split the package as it grows," restates the problem without answering it.

The package-naming rule in [`naming.md`](naming.md#package-names) already does the work: a name that must describe a shadow-resistant concern bounds what belongs in the directory.
