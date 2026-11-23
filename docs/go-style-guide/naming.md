# Naming

**Every naming rule lives here, whatever it names.** Structs, enums, interfaces and sentinel errors each have their own file for shape and behavior ([`type-design.md`](type-design.md), [`error-handling.md`](error-handling.md)), and none of those files has a Naming section. As soon as a rule is about what something is called, it belongs in this file, cross-linked from wherever the thing itself is designed. A reader asking "how do I name this" gets one place to look, whatever the thing is. And two naming rules for related kinds can never end up in different files and quietly disagree, which is what happens once naming rules scatter by kind.

## Variables and constants

**Use `MixedCaps` / `mixedCaps` everywhere; never `snake_case`.**

**Name length grows with scope size and shrinks with how often the name is used.** `count` fits a tight loop; package scope wants a fuller name. Omit what the declaration already shows: `users`, not `userSlice`; `config`, not `configMap`. Restating the type in the name gives the reader nothing they can't get from a hover, and it goes stale when the type changes.

## Receivers

**Short: usually one to three letters, abbreviating what the type is, used consistently across every method on that type.** Write `func (c *Cookie)`, not `func (cookie *Cookie)` or `func (this *Cookie)`.

The receiver is the most frequently used identifier in a method body, and its scope is a single method where nothing competes with it. A long name there repeats information at every use and disambiguates nothing. Where the name comes from matters more than which word it lands on. Usually it is the type's initials; sometimes it is the domain's word for the thing, where that is what the code says (`net/netip` writes `func (ip Addr)`, not `func (a Addr)`). It is never arbitrary, because an arbitrary name reads like some variable the method happened to be handed. Consistency matters for its own reason: a reader tracks one identifier across all of a type's methods, and a receiver that changes name partway through a type reads as a second variable.

## Initialisms

**Keep an initialism's case uniform: `ID`, `URL`, `JSON`, `UUID`, `HTTP` when exported; `id`, `url`, `json` when not.** Never `Id`, `Url`, `Json`. The first letter carries the export.

Irregular-cased proper terms keep their conventional spelling (`iOS`, `gRPC`, `DDoS`), adjusting only the leading letter for export.

This applies to structs that mirror a wire format too. A Go field name never reaches the wire: `UserID` and `UserId` both marshal to `user_id` when the field carries `json:"user_id"`. Serialization is the tag's job, so a field name has no reason to imitate the remote format. Rename freely; the tag stays put.

## Getters

**An accessor that takes no arguments drops the `Get` prefix**: name it `Owner()`, not `GetOwner()` ([Effective Go](https://go.dev/doc/effective_go#Getters)).

The rule is deliberately narrow. A bare `Get(key)` for keyed lookup is idiomatic and common in the standard library (`http.Header.Get`, `url.Values.Get`, `sync.Pool.Get`). The rule only forbids the `GetXxx` prefix on a plain accessor.

A function that parses instead of accessing follows the standard library's `Parse` idiom (`time.ParseDuration`, `strconv.ParseInt`): `ParseColor(s)`, not `GetColorFromString(s)`.

## Package names

**Lowercase, one word, no underscores, no `mixedCaps`; the package name matches its directory's base name.**

**Choose a name that a common local variable will not shadow.** This is the rule that does the work, taken from [Google's guide](https://google.github.io/styleguide/go/decisions#package-names). `usercount` is a better package name than `count`, because a caller will reasonably want `count` for a local, and once they use it, the package is unreachable in that scope.

Prefer singular where it reads naturally (`net/url`, not `net/urls`). That preference follows from the shadowing rule and is not a rule of its own. `urls` is a poor package name because someone will write `for _, u := range urls`; that it is plural is beside the point.

**Never `util`, `common`, `helper`, `shared`, or `lib`.** A package whose name does not describe a concern has no boundary to defend, so it grows without limit. Both [Google](https://google.github.io/styleguide/go/decisions#package-names) and [Uber](https://github.com/uber-go/guide/blob/master/style.md#package-names) ban these by name.

## Don't restate the package name

**An exported symbol is read qualified, so it should not repeat its package.**

```go
widget.Service        // not widget.WidgetService — reads "widget widget service"
widget.StartedPayload // not widget.WidgetStartedPayload
widget.NewService()   // not widget.NewWidgetService()
```

[Effective Go's examples](https://go.dev/doc/effective_go#package-names): `bufio.Reader`, not `bufio.BufReader`; `ring.New`, not `ring.NewRing`.

The exception is the package's central type, which may carry the package's own name: `time.Time`, `url.URL`, `log.Logger`.

Stutter also costs something concrete beyond reading. It pushes callers into import aliases to avoid the repetition, and an alias is one rename away from being shadowed by a local of the same name.

## Enum naming

**Prefix every constant with the type's name.** The use site then says what it is on sight: `pkg.EventKindJoin` names its set, where a bare `pkg.Join` could be anything. Typing `pkg.EventKind` completes to the whole set, and a `grep EventKind` finds every member and every use. The prefix also keeps each set to itself: when another type in the package needs a `Join` of its own, neither set has to be renamed after the fact.

```go
type EventKind string

const (
	EventKindJoin  EventKind = "join"  // not: Join
	EventKindLeave EventKind = "leave"
)
```

The prefix must be the type's own name, spelled the same. A constant prefixed `EventType…` under a type named `EventName` is a defect: the reader cannot tell whether one is a typo or a second set. Rename one to match the other.

## Interface naming

**The shape of the method set picks the form of the name.** There is no single test. One operation, several operations, a set assembled by embedding, a set nobody outside the package can implement, a list of types with no methods at all: each is a different thing to name, and a question that fits one of them misreads the rest.

**One method that performs an operation takes that operation's name as an agent noun.** The method is the whole contract, so the name can restate it without hiding anything: everything the value does is in the name. In the ordinary case the name comes from the method's own verb, reordered object-first when the verb is compound.

```go
type Validator interface {
	Validate(Record) error // Validate → Validator
}

type SizeParser interface {
	ParseSize(string) (int64, error) // ParseSize → SizeParser, not ParseSizer
}
```

Where the method's name carries a protocol, a format or a transport that the operation itself does not, name the operation instead. A caller holding a value with a `ServeHTTP` method wants a request handled, so the interface is a `Handler` and not an `HTTPServer`: the method name says what the operation runs over, and the interface name says what the operation is. You can choose which word names the operation, but there must be an operation. The result is still an agent noun for something the value *does*, which is what rules out the invented adjective covered at the end of this section.

**More than one operation takes the concept's own noun.** No single method is the contract any more, so a name lifted from one method hides the others. `Sizer` below announces a value for measuring and drops `Name` and `UpdatedAt`, so a reader looking for a modification time never opens the type. A name for what the value *is* hides nothing, because it claims nothing about any one method.

```go
// Entry, not Sizer — Size is one method of three, and a name lifted from it hides the other two
type Entry interface {
	Name() string
	Size() int64
	UpdatedAt() time.Time
}
```

This gap is also where the invented adjective gets in: with no honest agent noun available, `Auditable` starts to look reasonable. Reaching for the concept's noun avoids that from the start.

**Keep the agent noun when the set holds several methods but only one operation.** Method count is only a symptom; what decides is how many things a caller can hold the value *for*. Several methods collapse to one operation in two ways. They can be variants of the same verb (a logger's `Debug`, `Info` and `Warn` all log). Or one method performs the operation and the rest are subordinate to it: an accessor describing the actor, the inverse operation, a `Close`. Either way the agent noun still tells the whole truth, because there was never a second thing to tell.

```go
type Signer interface {
	Sign(digest []byte) ([]byte, error)
	PublicKey() []byte // describes the signer; not a second reason to hold one
}
```

So check why a caller holds the value instead of counting methods. Nobody takes a `Signer` in order to call `PublicKey`, but somebody does take the `Entry` above in order to call `UpdatedAt`, and that puts the two on opposite sides.

**An interface built by embedding is named the way it is built (the added method, then the base), however many operations that comes to.** The name then describes the method set, so a reader can work it out without opening the declaration, and the name and the parts can't drift out of step. That is worth more here than naming the concept, because the concept already has a name: the base. When the base ends in `-er`, the composed name inherits that suffix without choosing it. [`io.ReadCloser`](https://cs.opensource.google/go/go/+/refs/tags/go1.27.1:src/io/io.go;l=137) is a `Closer` that also has `Read`, and [the io/fs design draft](https://github.com/golang/proposal/blob/master/design/draft-iofs.md) reads its own construction the same way (a `File` with `ReadDir` is a `ReadDirFile`).

```go
type Store interface {
	Get(id string) ([]byte, error)
}

type ListStore interface { // a Store that can also List
	Store
	List() ([]string, error)
}
```

**An interface with an unexported method takes the concept's own noun, however many operations it holds.** The unexported method makes it impossible to implement outside its package, so there is no outside agent to name. The value is a member of a closed set, and the name is the set.

```go
type Node interface { // not Positioner
	Position() int
	isNode() // seals the set
}
```

**A constraint written as a type set takes an adjective or the category itself.** A type set is satisfied by a list of types, with no agent implementing it, so `-er` has nothing to attach to. The name is a property those types share. This is the one family named by an adjective, and it earns it, because the adjective describes the types without claiming someone might act on a value.

```go
type Numeric interface { // or Signed, Ordered — never Numberer
	~int | ~int64 | ~float64
}
```

Being used as a constraint changes nothing on its own. A constraint that is a *method set* is named by the rules above, like any other method set. The type set is what allows the adjective; the type parameter does not.

**Never an `I` prefix, an `Interface` suffix, or an invented `-able`.** The declaration already says `interface`, so `IStore` and `StoreInterface` copy into the name what the compiler shows, and they force the implementation into a second name that means nothing (`IStore`/`Store`). `-able` fails differently. *A type that can be audited* is true of any type something audits, so the adjective names the caller's plan instead of the value, and every method set satisfies it equally. Write the operation (`Marshaler`, not `Marshalable`) or write the thing (`Record`).

Finally, a noun already used by a struct elsewhere is still free. Whether a name denotes an interface or a concrete type follows the package's role, not the name: [`io/fs.File`](https://cs.opensource.google/go/go/+/refs/tags/go1.27.1:src/io/fs/fs.go;l=95) is an interface, [`os.File`](https://cs.opensource.google/go/go/+/refs/tags/go1.27.1:src/os/types.go;l=18) a struct.

## Error naming

**Prefix sentinels with `Err` (`ErrTemplateNotFound`); suffix error types with `Error` (`ValidationError`).** The prefix groups them for autocompletion: typing `pkg.Err` lists every sentinel the package exposes, the way a shared prefix groups an [enum's members](#enum-naming). A call site also reads plainly, since `errors.Is(err, ErrClosed)` is visibly matching an exposed sentinel. Beyond that, it is the near-universal Go convention (`io.ErrUnexpectedEOF`, `os.PathError`, `fs.ErrNotExist`).

This binds only *named* errors: an inline `fmt.Errorf` needs no name and no prefix. The rare sentinel that idiomatically drops the prefix, `io.EOF` itself, takes a line-level `//nolint:errname` with a reason instead of a repo-wide exception.
