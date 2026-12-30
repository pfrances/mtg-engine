# Type design

The first three sections are not tied to one kind of type. They cover how a method's receiver is chosen, how a return or field signals "there is nothing here," and when a pointer parameter fills the caller's value in place. Structs, enums and interfaces then each get their own section. Naming rules live in [`naming.md`](naming.md) and are not repeated here.

## Receiver type

**A method's receiver is chosen by three considerations, in this order.** The receiver behaves exactly as if it were an argument to the method, so the question is the same one you would ask of any parameter (the [Go FAQ](https://go.dev/doc/faq#methods_on_values_or_pointers) frames it this way too):

1. **Does a method need to reassign the receiver?** If a call must change *what the receiver is* (replace the whole struct, or grow a slice with `append`), the receiver must be a pointer, or the caller sees nothing. Mutating the *contents* of what the receiver already refers to does not need one: `http.Header.Set` and `url.Values.Add` mutate through value receivers.
2. **Does the type hold something that breaks when copied?** A `sync.Mutex` or a `sync.WaitGroup` calls for a pointer, because copying the receiver copies the lock, and the copy no longer synchronizes with the original. Holding a *reference* (a map, a channel, or a pointer field) is *not* this case: copying the receiver copies the reference, and both copies still reach the same state. That is how `http.Header` (a map) mutates through a value receiver above.
3. **Otherwise, consistency.** If any method needs a pointer receiver, all of them take one. One exception: a decoding method (`UnmarshalJSON`, `UnmarshalText`, `UnmarshalBinary`, `UnmarshalXML`, `UnmarshalYAML`, `GobDecode`) has a pointer receiver, and the rest of the type may stay on values. Its pointer only says that it fills the value in place, like an [output parameter](#output-parameters); it says nothing about how the type travels. Its caller always passes `&v`, so no copy ever reaches it.

Consistency makes the receiver a single decision for the whole type, and the next rule depends on that: a type with both kinds (the decoding exception aside) has no single answer to how it travels. The compiler accepts a stray copy either way; what consistency changes is what the signatures suggest to whoever uses the type next. A value receiver read on its own suggests the type is copied freely:

```go
type Counter struct{ n int }

func (c *Counter) Inc()      { c.n++ }
func (c Counter) Value() int { return c.n } // reads as a value type

func record(c Counter) { c.Inc() } // increments a copy: the caller's Counter is unchanged
```

With every method on `*Counter`, each signature says the type travels as `*Counter`, and the parameter gets written `c *Counter`.

**Because the receiver is settled once for the whole type, it also settles how the type travels everywhere else.** A type whose methods take a pointer receiver is constructed and returned as `*T`, passed as `*T`, and held as `*T` in a field; a value-receiver type travels by value at every site. There is no separate rule for return types, parameters, or fields: you decide once, at the receiver. `bytes.Buffer` has pointer-receiver methods, so `bytes.NewBuffer` returns `*Buffer` and callers hold and pass `*Buffer`; a small immutable coordinate travels by value throughout. (A constructor returns the [concrete type, not an interface](#returning).)

**One exception: a component its owner holds whole, by value.** A type that is one part of its owner's state, never shared and never passed on its own, is held as `T` in the owner's field, its pointer-receiver methods called through that addressable field (`g.world.Objects.Add(spec)`); its constructor and its copy return `T`, for the owner's constructor and copy to store. It travels only inside its owner, which copying copies it with, so no signature suggests a copy that changes nothing: the engine's components of `Game` (`driver`, `world.State`) are held this way.

**A container holds `*T` when an element is changed in place after insertion, and `T` when it only ever replaces an element whole.** A container's element type is the exception: the receiver does not decide it; what happens to an element after it goes in does. A registry of live sessions holds `*session`, because `s.lastSeen = now` has to land where every other holder is looking. A table of config entries parsed at load holds `entry`, because nothing writes to one again.

None of the three considerations above is "avoid a copy". A pointer chosen for that reason alone is [a judgment call](judgment.md#performance-over-simplicity), not a receiver-type rule.

## Signaling absence

**A lookup that can fail for a reason other than the thing being absent is not on this scale: its absence is one of its errors.** A read that touches a disk, a network or another process can fail that way; a read of a value already in memory cannot. Such a function returns an `error` regardless, so a `bool` has nothing left to say and `(T, bool, error)` does not occur. [`error-handling.md`](error-handling.md#a-lookup-that-can-also-fail) covers that case and the form it takes.

**Everywhere else, when a return or a field may mean "there is nothing here," the form is fixed by whether the domain has a value that means "nothing".**

- If the zero value is itself a legitimate "nothing" in the domain, return the zero and handle it at the site. `filepath.Ext` returns `""` for a name with no extension, and a real extension always starts with a dot. This holds only where the zero cannot also be a meaningful present value, the same condition [the zero value](#the-zero-value) states for a zero enum member.
- Otherwise, return `(T, bool)`. `T` stays a value and the `bool` is a separate channel, needed precisely because no value of `T` is the domain's "nothing". A generic lookup such as `sync.Map.Load` has no other choice: its `T` is anyone's, so no value of it can be set aside. A lookup by a key or an identifier is this case even when its zero could be spared: when nothing is found, the true answer is "no such thing", and the zero `T` only stands in for it as a sentinel. `os.LookupEnv` returns `(string, bool)` beside `os.Getenv`'s `""`, because a variable set to `""` is a real value, which only the `bool` tells apart from an unset one. The cost is that a discarded `bool` (`v, _ := m[k]`) silently yields the zero `T`, so the check is up to the caller.
- `*T`/`nil` is never chosen for absence; it is inherited. When the type already travels by pointer *and* you return a reference you already hold, `nil` is a free "nothing": `flag.Lookup` returns `*Flag` because it looks up a stored `map[string]*Flag`, and a missing key is a nil entry. Boxing a fresh value in a pointer just to get a `nil` is the mistake. It adds an allocation and makes the pointer mean two things at once, indirection *and* absence. (The Go wiki treats a returned `nil` as an [in-band error](https://go.dev/wiki/CodeReviewComments#in-band-errors) and prefers a separate value. That warning is against *choosing* `nil` as the signal, which this rule also forbids. In the inherited case, the pointer and its `nil` are already there for their own reason.)

## Output parameters

**Pass a pointer to fill the caller's value in place; otherwise return the new value.** This is the one place a pointer parameter does something other than follow the type's receiver: `json.Unmarshal(data, &v)` and `rows.Scan(&dst)` take `*T` because the caller owns the destination and the callee writes into it. This is rare; prefer returning a value to taking an output parameter.

## Structs

There is deliberately no rule on anonymous vs. named structs or on flat vs. nested ones. The only honest criterion is to name a shape once it outlives its function or repeats, and a reader already applies it: a decoding scaffold tied to a wire format stays anonymous, and a value that crosses a package boundary is named because it is used in more than one place.

### Embedding

**Embed another module's type only where you accept its surface whole and it will not shift under you.** Embedding promotes the inner type's fields *and* methods into the outer type's public API, so you sign a contract you do not control: a method added to the inner type, in a release you did not write, silently widens your own type's method set. A narrow, frozen interface qualifies; another module's concrete type does not.

```go
// Fine: the embedded surface is one method, and io.Writer is frozen.
type countingWriter struct {
	io.Writer
	n int
}

// Not: Server's public API is now everything *log.Logger exports,
// and grows every time log does.
type Server struct {
	*log.Logger
}
```

Never embed a `sync.Mutex` (or any lock) into an exported struct, because that publishes `Lock` and `Unlock` to every caller.

### Constructor arguments

**A required dependency is a positional parameter; optional configuration is not.** A positional parameter says "you cannot build this without me". Reserve positional parameters for what the value cannot be built without, and route settings that have a sane default through one of the two shapes below. [Google's guide documents both](https://google.github.io/styleguide/go/best-practices#option-structure) because they fit different call sites, so the choice follows the call site.

**An options struct** when every caller sets something, when callers set many of them at once, or when several functions share the same set:

```go
type CopyOptions struct {
	Recursive bool
	Overwrite bool
}

func Copy(src, dst string, opts CopyOptions) error
```

**[Functional options](https://google.github.io/styleguide/go/best-practices#variadic-options)** when most callers take the defaults and there are many settings, each caller setting few. The call that takes every default then names none of them:

```go
NewServer(addr)
NewServer(addr, WithMaxConns(64)) // one caller overrides one setting of many

// The same calls with an options struct:
NewServer(addr, ServerOptions{})
NewServer(addr, ServerOptions{MaxConns: 64})
```

When both descriptions fit, or neither does, use an options struct. It is plain data, where functional options need an `Option` type, a `With…` function per setting and a loop to apply them; [Google's guide](https://google.github.io/styleguide/go/best-practices#variadic-options) keeps them for when "the advantages outweigh the overhead". Every caller of a constructor in this repo is in the same module, so switching shapes later is a local edit.

**Give each field of an options struct a zero that means its default.** A caller then writes only what it changes, and the empty struct is a valid call. Most fields get there in the constructor, which reads the zero as the default:

```go
Timeout time.Duration // 0 means 30s
```

Rename or retype a field when its zero is a value a caller needs to choose:

```go
// http.Transport: compression is on by default, so the field turns it off.
DisableCompression bool

// http.Server: a port int would make 0 mean both "unset" and "any free port";
// as a string, "" is unset (":http") and ":0" is any free port.
Addr string
```

## Enums

Go has no enum type: an enum is a named type plus a set of typed constants. That leaves three choices the language does not make for you: the underlying form, whether the zero is a member, and how a value arriving from outside becomes one of them. No primary source settles any of the three for the case that matters most here, a set whose value is a wire token, so most of what follows is argued from consequences and not cited.

### Choosing the form

**Default to `iota`, and pin an explicit value only when something outside the code reads the constant as that exact value.** With `iota` the underlying value is opaque: the compiler assigns `0, 1, 2, …` and nobody depends on which. The set is free to grow, and it never leaks a number anyone relies on. That is what you want whenever the value carries no meaning of its own:

```go
type Suit int

const (
	SuitSpades Suit = iota + 1
	SuitHearts
	SuitDiamonds
	SuitClubs
)
```

Move off `iota` as soon as the concrete value stops being an implementation detail, when a wire protocol, a persisted key, or a serialized log line reads it as a specific token. Then the constant *is* the contract, and it is written out. The underlying type is whatever that external contract requires, usually a string, sometimes an integer:

```go
type EventKind string

const (
	EventKindJoin  EventKind = "join"
	EventKindLeave EventKind = "leave"
)
```

### The zero value

**Unless a real meaning is forced onto the zero, start `iota` at `iota + 1` and keep the zero outside the set.** A variable of an enum type that no one assigned holds the zero value. If the zero is also a valid member, that mistake looks exactly like a deliberate choice: it reads as the first constant and passes through unnoticed. Keep the zero *outside* the set and the same mistake becomes detectable, because an unset value is visibly not any member. A string enum gets this for free, since its zero is `""`, which is no token, so the rule only matters for `iota`, where it costs one `+ 1`. [Uber states the rule.](https://github.com/uber-go/guide/blob/master/style.md#start-enums-at-one)

There are two cases where the zero is a member and should be. The first is a genuine domain default: the set has a member that legitimately *is* what "nothing chosen" should mean, so it takes the zero slot and an unset value correctly resolves to it. That is a real design claim about the domain, made per type, not a fallback for when writing `iota + 1` felt like effort. The second is a pinned value (above): if the external contract assigns a token the value `0`, you cannot renumber past it, and the zero is a member because the wire says so, not because the domain chose it. Without either, start at one.

### Converting from outside

**Match an external value against the members at the boundary; never cast it in blind.** A raw string or number off the wire is not yet a member of your set. It is a claim that has to be checked. `EventKind(raw)` compiles and produces a typed value for *any* input, including tokens your domain has never defined, and then carries that unchecked value inward, where the rest of the code trusts it. Convert by matching instead, at the entry point that owns the raw value:

```go
func parseEventKind(raw string) (EventKind, error) {
	switch k := EventKind(raw); k {
	case EventKindJoin, EventKindLeave:
		return k, nil
	default:
		return "", fmt.Errorf("unknown event kind %q", raw)
	}
}
```

The conversion in the `switch` is not a blind cast: no value leaves the function without matching a case, and the typed tag lets [`exhaustive`](error-handling.md#switches-over-enums-and-sum-types) flag a member added later and left out.

A value that matches no member is unknown, and nothing typed can be done with it, since you cannot act on a case your domain never defined. So the boundary either returns an error, when the code downstream cannot proceed correctly without that value, or logs the value and drops it, when the stream is best-effort and missing one entry is tolerable. It never panics, and it never invents a typed value to stand in for the unknown.

A *named catch-all* member is not the unknown case. If the domain deliberately defines an "everything else" member, an incoming token maps *to* that member like any other, because the domain planned for it. Unknown means only what the domain never anticipated at all.

Once a value has crossed the boundary as a matched member, it is valid, and code downstream does not re-check it. Enforcing invariants at the boundary and trusting them past it is [ADR 0001](../adr/0001-invariant-responsibility.md). An exhaustive `switch` over the members is checked by an external tool, since the type does not close the set ([error handling](error-handling.md#switches-over-enums-and-sum-types)): the set stays open at the type level, and a static check catches a member you forgot to handle.

## Interfaces

**The default is the concrete type.** An interface costs an extra layer of indirection and a contract to maintain, and it is worth that only when one of the cases below justifies it ([CodeReviewComments](https://go.dev/wiki/CodeReviewComments#interfaces)).

The word `interface` also names a type constraint (the generics meaning), which is a different thing and out of scope here; what to call one is in [naming.md](naming.md#interface-naming) with every other interface name. Everything below is about the method set used as a value.

### Declaring an interface

**Narrowing an existing dependency into an interface is allowed, and a test may be the motive.** The dependency was already in the signature; only its type shrinks to the methods the caller uses. This holds provided it is a dependency worth decoupling from, which is the [test-doubles question](tests.md#test-doubles): does the real collaborator hide the behavior under test, or weigh the test down (I/O, orchestration, timing, plumbing)? The question decides; the parenthetical only illustrates what weighs a test down.

**Adding a dependency, a parameter or a layer that production does not need, in order to test, is forbidden.** Every production caller then carries something only a test ever varies. The line is between narrowing and adding, not over whether a test may motivate the change.

**Non-determinism buys no exception.** A clock, a random source, a hostname: none of them turns an addition into a narrowing. `time.Now()` called directly sits in no signature, so injecting a `Clock` *adds* a dependency and the rule applies. In most cases a test reaches the determinism it needs without a `Clock`, through the emitted value or a virtual scheduler. Where neither route exists (an outside timestamp the test cannot set), use an unexported seam instead of a public one, so the cost lands on a hidden field and an `export_test.go` setter instead of on the API ([tests.md](tests.md#time-and-synchronization) works through each route). Uber's `now func() time.Time` in [Avoid Mutable Globals](https://github.com/uber-go/guide/blob/master/style.md#avoid-mutable-globals) argues against a *mutable global*, not for clock injection.

Narrowing is not the only way to substitute an existing dependency, though. When the behavior under test lives *in* the concrete type itself, wrapping it behind an interface would replace the very thing the test observes. So the value is swapped in place and the type stays concrete. [tests.md's package boundary](tests.md#package-boundary) works through that seam.

Two properties are easy to assume wrongly:

- An interface does not seal anything. The concrete methods stay reachable through a type assertion, so an interface signals a contract and is never a barrier.
- An interface [declared before it is used](https://google.github.io/styleguide/go/best-practices#avoid-unnecessary-interfaces) grows: it accumulates the methods its future consumers might want instead of the ones a caller has.

### Who declares it

**The consumer**, sized to the methods that package actually calls, on the input side as well as the output side. A package that receives a collaborator declares the interface it calls through; it does not import the provider's.

The producer declares it in one case: when the interface is the product. Some packages exist to *publish* a contract: the whole point of `io.Writer` or `hash.Hash` is that everyone writes to, and hashes through, one shared type. Exporting the interface gives every implementer and caller a single vocabulary to depend on, instead of each side redeclaring its own view. That is [Google's *"the interface is the product"*](https://google.github.io/styleguide/go/best-practices#interface-ownership-and-visibility).

Shipping a default implementation next to the contract does not change *why* the interface is exported. It is still the product; a ready-made default only spares every caller from writing one. So the test is the package's purpose, not where the implementations sit: a package that exists to *define* a contract passes even when it carries a default, and one that only *provides* an implementation does not. The stdlib's `log/slog` has this shape: it declares the `Handler` contract beside the `TextHandler`/`JSONHandler` it exports.

Reading the rule the other way, as *implementations must live elsewhere*, gains nothing and forces a split. The contract and its default end up in two packages, and the conformance assertion that was free beside its type now needs a cross-package import just to name the interface. Callers depend on the same exported interface either way, so the boundary is pure overhead.

Google allows a second producer-side shape, exporting [segregated interfaces to prevent bloat](https://google.github.io/styleguide/go/best-practices#interface-ownership-and-visibility), but scopes it to *"large codebases"*, which this repo is not, so no threshold is written here.

Repeating a *name* across packages is not duplication. Three packages each declaring `Publisher` with a different method signature are three correct consumer-defined interfaces, not a missing abstraction.

### Exporting

**An interface declared by its consumer is unexported.** Export it only when a caller must *name* the type: to declare a variable, a field, a result, a type argument, or a conformance assertion of it. Passing a value never requires the name, because structural typing lets an unexported parameter type accept an implementation from any package.

```go
type subscriber interface{ Subscribe() <-chan Event } // unexported…
func Run(ctx context.Context, s subscriber) error     // …in an exported signature
```

An interface declared by its producer is exported, since it is the package's product.

The accepted cost is that godoc for an exported constructor shows an unexported parameter type without showing what it requires. Document the requirement in the constructor's comment when it is not obvious from the parameter name.

### Returning

**Accept interfaces, return concrete types.** A constructor returns the concrete type. The caller [keeps the full functionality of the value](https://google.github.io/styleguide/go/best-practices#designing-effective-interfaces) instead of being locked into one abstraction, and the implementation [can gain methods without breaking callers](https://go.dev/wiki/CodeReviewComments#interfaces). [`slog.New(h Handler) *Logger`](https://cs.opensource.google/go/go/+/refs/tags/go1.27.1:src/log/slog/logger.go;l=151) has this shape.

Two exceptions:

- Returning an interface can encapsulate: it limits the default API surface, as when [`flate.NewReader`](https://cs.opensource.google/go/go/+/refs/tags/go1.27.1:src/compress/flate/inflate.go;l=807) returns an `io.ReadCloser`. It hides nothing by force (see above: no sealing), so Google sets a bar for it: *"Would a user calling these extra methods actually break the system's integrity or meaningfully limit maintainability? […] Do not rotely encapsulate without reason."* A concrete type whose exported method set is already exactly the interface's fails that bar, because there is nothing to encapsulate.
- The concrete type can be chosen at runtime. A function has one return type, so a function that returns different concrete types depending on runtime data has no choice:

  ```go
  func NewWriter(format string) io.Writer {
      switch format {
      case "json":
          return &jsonWriter{}
      case "xml":
          return &xmlWriter{}
      default:
          return &textWriter{}
      }
  }
  ```

  This does not extend to *anticipating* several implementations. Google's own counter-example is [`database/sql.DB`](https://pkg.go.dev/database/sql#DB), a single exported concrete type instead of an interface over `MySQLDB` and `OracleDB`.

### Injecting a dependency

**A dependency is passed in (a parameter, or a field the caller sets), never read from package-level state.** A dependency is a collaborator with state or effects of its own, such as a client, a store or a logger. A sentinel error, a read-only lookup table or a constant is a value, not a dependency, and stays at package level. A dependency read from a package variable shows in no signature, so a reader of the call cannot see what it depends on. [Uber argues the same against mutable globals.](https://github.com/uber-go/guide/blob/master/style.md#avoid-mutable-globals) The clock is outside this rule: whether to inject it is settled by [non-determinism buys no exception](#declaring-an-interface).
