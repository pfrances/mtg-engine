# ADR 0001 — Who is responsible for a type's invariants

- Status: Accepted
- Context: [Map: Go code style guide (#69)](https://github.com/pfrances/pick-better/issues/69), resolving [enforcing invariants in Go types (#104)](https://github.com/pfrances/pick-better/issues/104), informed by [idiomatic Go type-design conventions (#102)](https://github.com/pfrances/pick-better/issues/102) and [the useful-zero-value idiom and its boundaries (#107)](https://github.com/pfrances/pick-better/issues/107)

## Context

An **invariant** is a predicate on a value that must hold for the value to mean anything in the domain, whether it constrains one field (an address must be well-formed) or several (a range's minimum must not exceed its maximum).

Go gives no way to guarantee one. A struct is always constructible by literal, every type has an always-constructible zero value, and a defined type is always reachable by conversion.

The starting ambition was the familiar mantra, *make impossible states unrepresentable*. The language refuses it explicitly: Go's type system [does not go to great lengths to prevent the creation of invalid values (#19412)](https://github.com/golang/go/issues/19412#issuecomment-352557848), and the obstacle is structural, not a gap waiting on some proposal: [the always-constructible zero (#19412)](https://github.com/golang/go/issues/19412#issuecomment-1676460782) is the price paid for a freshly-made slice and a ready-to-use mutex working without initialization. A convention promising more than the compiler delivers is worse than none, because reviewers stop checking what they believe is guaranteed.

Practice agrees. Two AST censuses over ten large Go applications find [genuine closed invariant carriers vanishingly rare among defined scalar types (#104)](https://github.com/pfrances/pick-better/issues/104#issuecomment-5015963151), and [most prose-stated invariants unenforced by the type (#104)](https://github.com/pfrances/pick-better/issues/104#issuecomment-5016040601). In Go, closing a type is the rare exception. And where those applications do write down why they give a scalar its own type, the reason is [type confusability, never validity (#102)](https://github.com/pfrances/pick-better/issues/102). Naming a type and closing a type are separate acts, and only the second is about invariants.

This ADR therefore fixes **responsibility**, the question that comes up on every change, and deliberately leaves the **mechanism** open ([section 3](#3-the-mechanism-is-deliberately-not-decided)).

## Decision

### 1. Whoever instantiates or modifies a value is responsible for its invariants

The code that brings a value into existence, or mutates an existing one, is responsible for the invariants of its type holding. Code that merely receives a value does not re-check it.

The rule is deliberately not phrased as "the boundary validates". Most instantiation does happen where the system meets the outside world (log ingestion, storage reads, the frontend), and each such entry point must parse what it receives regardless. But some values are never received: they are computed inside the domain from other values, and no boundary ever sees them. Tying the rule to instantiation covers both without a special case. Unlike "boundary", it also names something a reviewer can locate exactly: whoever wrote the construction.

Mutation counts as instantiation. A setter or a reassigned exported field re-establishes the value, so it takes on the responsibility again; otherwise the rule would have an obvious loophole.

**The zero value is an instantiation like any other.** A bare declaration brings a value into existence, and so does a composite literal that omits a field. That includes a field whose own type is closed, which is how a never-constructed value ends up deep inside a struct that looks harmless. In every case the answer is the same: whoever wrote the declaration or the literal answers for what it produced. Whether a given type's zero is a legitimate member is a per-type question. Where the answer is not obvious, it is stated at the type, because silence would look the same as a question nobody asked.

**Persisted storage is an entry point, not a trusted interior.** Nothing guarantees that a stored value is still represented the way the writer intended: the schema may have changed, a migration may have run, a row may have been edited by hand. Reading from storage is therefore an instantiation like any other, and the **repository owns that responsibility**: it is the layer that turns stored bytes into domain values, so it is the layer accountable for their invariants. The same holds for values arriving from the frontend.

This settles the *placement* of the wire/domain boundary. It does not settle its **mechanism**: whether domain types carry their own decoding hooks so the decoder goes through validation, or whether wire-shaped structs decode first and are converted afterwards. That is a mechanism question and follows [section 3](#3-the-mechanism-is-deliberately-not-decided). The objection that unexported fields break decoding is narrower than it looks: it binds only the leaf wire structs, which carry no invariants, so nothing is at stake for them either way.

### 2. Downstream code trusts the precondition — no defensive programming

A function that takes a type carrying an invariant may assume the invariant holds. It does not re-validate, and it does not carry an error return for a case that its own callers were responsible for preventing.

Consequently **an invalid value found downstream is a bug, not a runtime condition to handle**. Bugs are not addressed by threading an "impossible" error through every signature in the chain.

This is the corollary that makes the rule actionable, because it says what *not* to write. When responsibility is left unstated, the usual result is defensive re-validation at every layer, which is the cost this ADR exists to avoid.

### 3. The mechanism is deliberately not decided

**Close by exception, not by default.** Most types are, and should remain, open bags of fields filled by composite literal, which is how Go is meant to be written. Closing a type (hiding its fields so only its own package can fill them) is reserved for types that genuinely carry an invariant. It does not *ban* composite literals; it scopes them to the package that owns the invariant, where they stay freely available.

Beyond that posture, everything is open: whether a type carrying an invariant *must* have a constructor, whether its fields *must* be hidden, and whether a custom analysis should forbid conversions from outside the declaring package. The mechanism varies widely across Go codebases with no convergence. This project has not yet measured how many of its own types genuinely carry an invariant. And a premature mechanism rule creates retrofit churn that a later correction would have to undo. Imposing one now buys little, since nothing enforces it either way. Revisit once the project is more mature.

**One mechanism is ruled out instead of deferred: a general-purpose validation method as the default.** Exposing one is *evidence against* the guarantee: if a caller can usefully ask "are you valid?", the answer can be no, so the type does not carry validity. Worse, a validated and an unvalidated instance are identical bits of an identical type, which reduces "validated upstream" to a convention about call order. And the layer where both states coexist is the entry point itself, which has the most reason to confuse them. That is incompatible with [section 2](#2-downstream-code-trusts-the-precondition--no-defensive-programming).

**What this does not answer.** The *signal* telling which side a new type falls on is not decided here. "Close the ones that genuinely carry an invariant" restates the question without answering it. With the mechanism left open, such a signal would have nothing to choose between, so deciding it now would mean deciding it in the abstract. It comes back with the mechanism. Until then the definition in the [Context section](#context), a predicate that must hold for the value to mean anything in the domain, is the working test, applied in review and not by a rule.

## Consequences

- The Go style guide gains no new aspect. Type design is decided here instead, because what is being fixed is a responsibility for correctness and not a style rule, and it is expected to be amended as the project matures. An ADR supports that kind of amendment; a style-guide section does not.
- Two rules in the guide follow from this decision and cite it: invalid input is tested where a value is parsed or constructed and not downstream, where it cannot reach; and a type carrying an invariant states the status of its zero when that isn't obvious.
- The linter config gains no linter. The rule assigns a **responsibility**, and no linter can know who *ought* to have checked. A struct-completeness linter, which flags any composite literal omitting a field, was considered for the zero-value leak and rejected: it fires on every such literal in the repo, including the many where omitting a field is legitimate, which fights the language instead of using it. An identifier-forbidding linter was tested against the narrower goal of forbidding conversions to a closed type from outside its package, and it cannot express that. It matches identifier usage, so it flags a function that merely *returns* the closed type exactly as it flags a conversion *into* it. A custom analysis pass could distinguish them, but that belongs to the mechanism left open in [section 3](#3-the-mechanism-is-deliberately-not-decided).
- No retrofit ticket follows. With the mechanism left open ([section 3](#3-the-mechanism-is-deliberately-not-decided)), there is no mechanical criterion to retrofit against.
- This does **not** decide [must a failure be an error? (#106)](https://github.com/pfrances/pick-better/issues/106). The two are complementary. This ADR makes functions *total* by narrowing their input type: a function that takes the email-address type is total over it, where the same function taking a bare string was partial. #106 governs what a function must do when it is genuinely partial and no type can make it total. This ADR shrinks that population without deciding the rule for it.
- It does not override [externally-sourced enum values as open sets (#76)](https://github.com/pfrances/pick-better/issues/76). An entry point instantiating from an outside value still handles the unknown case instead of panicking. That is the instantiator meeting its responsibility, not an exception to it.
