package model

import "errors"

// TriggerCondition is the trigger condition of a triggered ability (603.1), with its intervening "if" clause (603.4), if it has one.
// T is what an occurrence of its trigger event determines: the event itself, or what the text goes on calling "that player".
// It is what the event determined, which stays; what the "if" clause asks about the game, it asks the [View], as it holds or not at the time.
//
// [Each], [EachThat], [OncePer] and [InGroups] build it, or a constructor named after a wording of the rules, such as [Dies], made of them.
// Its zero value, which nothing triggers, isn't one. The functions it is built from keep no state of their own and are deterministic, as every game shares them.
type TriggerCondition[T any] struct {
	kinds       EventKinds
	zones       ZoneSet
	text        string
	occurrences func(v View, b Batch) []occurrence[T]
	onlyIf      func(v View, determined T) bool
	err         error // why it isn't a trigger condition, if it isn't
}

// occurrence is one occurrence of a trigger event (603.2c), for which the ability triggers once.
type occurrence[T any] struct {
	first      int     // the index in the batch of the first of its causes
	causes     []Event // the events that cause the ability to trigger (603.2d): one, or several for "one or more"
	determined T
}

// Batch is the events that happened at once (603.2), as a source sees them. Nothing changes the events once they happened.
type Batch struct {
	Events []Event
	Hidden []bool // whether the source doesn't see the event of the index; nil if it sees them all
}

// seen yields the events the source sees, with their indexes.
func (b Batch) seen(yield func(int, Event) bool) {
	for i, e := range b.Events {
		if (b.Hidden == nil || !b.Hidden[i]) && !yield(i, e) {
			return
		}
	}
}

// comparableEvent is an event a copy of which shares nothing with it.
type comparableEvent interface {
	Event
	comparable
}

// Each is the trigger condition each event of the type that matches is an occurrence of (603.2c), "whenever [it happens]", which determines the event.
func Each[E comparableEvent](matches func(View, E) bool) TriggerCondition[E] {
	if matches == nil {
		return TriggerCondition[E]{err: errNoMatch}
	}
	return EachThat(func(v View, e E) (E, bool) { return e, matches(v, e) })
}

// EachThat is the trigger condition each event of the type that matches is an occurrence of (603.2c), as [Each], which determines what the function says of the event.
// The function reports false for an event that doesn't match.
func EachThat[E comparableEvent, T comparable](determine func(View, E) (T, bool)) TriggerCondition[T] {
	if determine == nil {
		return TriggerCondition[T]{err: errNoMatch}
	}
	kinds, ok := kindsOf[E]()
	if !ok {
		return TriggerCondition[T]{err: errNoEvent}
	}
	return TriggerCondition[T]{kinds: kinds, occurrences: func(v View, b Batch) []occurrence[T] {
		var occurrences []occurrence[T]
		for i, e := range b.seen {
			e, ok := e.(E)
			if !ok {
				continue
			}
			if t, ok := determine(v, e); ok {
				occurrences = append(occurrences, occurrence[T]{first: i, causes: b.Events[i : i+1 : i+1], determined: t})
			}
		}
		return occurrences
	}}
}

// OncePer is the trigger condition the events of the type with the same key are one occurrence of, which determines that key:
// "whenever one or more [of them happen]" (603.2c), once for each "that player", say; 700.1 has one ability treat as one event what another treats as several.
// The function reports false for an event that doesn't match. A key is compared as the game goes on: one of a slice, map or function type doesn't compile,
// but one of an interface type that holds such a value panics then, so a key isn't of an interface type.
func OncePer[E comparableEvent, K comparable](key func(View, E) (K, bool)) TriggerCondition[K] {
	if key == nil {
		return TriggerCondition[K]{err: errNoMatch}
	}
	return inGroups(
		func(v View, e E) (K, struct{}, bool) {
			k, ok := key(v, e)
			return k, struct{}{}, ok
		},
		func(k K, _ []struct{}) K { return k },
	)
}

// Group is what the events of an occurrence have in common, and what each of them says, in order.
type Group[K, M comparable] struct {
	Key     K
	Members List[M]
}

// InGroups is the trigger condition the events of the type with the same key are one occurrence of, as [OncePer], which determines the key with what each of the events says:
// "whenever one or more creatures attack, [...] those creatures".
func InGroups[E comparableEvent, K, M comparable](member func(View, E) (K, M, bool)) TriggerCondition[Group[K, M]] {
	if member == nil {
		return TriggerCondition[Group[K, M]]{err: errNoMatch}
	}
	return inGroups(member, func(k K, members []M) Group[K, M] { return Group[K, M]{k, ListOf(members...)} })
}

func inGroups[E comparableEvent, K, M comparable, T any](member func(View, E) (K, M, bool), determine func(K, []M) T) TriggerCondition[T] {
	kinds, ok := kindsOf[E]()
	if !ok {
		return TriggerCondition[T]{err: errNoEvent}
	}
	return TriggerCondition[T]{kinds: kinds, occurrences: func(v View, b Batch) []occurrence[T] {
		var occurrences []occurrence[T]
		var members [][]M
		index := map[K]int{}
		var keys []K
		for i, e := range b.seen {
			event, ok := e.(E)
			if !ok {
				continue
			}
			k, m, ok := member(v, event)
			if !ok {
				continue
			}
			n, known := index[k]
			if !known {
				n = len(keys)
				index[k] = n
				keys = append(keys, k)
				occurrences = append(occurrences, occurrence[T]{first: i})
				members = append(members, nil)
			}
			occurrences[n].causes = append(occurrences[n].causes, e)
			members[n] = append(members[n], m)
		}
		for n := range occurrences {
			occurrences[n].determined = determine(keys[n], members[n])
		}
		return occurrences
	}}
}

// errNoMatch is why a trigger condition built without a function that says what matches isn't one.
var errNoMatch = errors.New("a trigger condition without what its trigger event is")

// errNoEvent is why a trigger condition built for a type that isn't one of the events isn't one.
var errNoEvent = errors.New("a trigger condition on a type no event is of")

// If returns the trigger condition with the intervening "if" clause (603.4), "[trigger event], if [condition]",
// which the engine checks as the trigger event occurs and again as the ability resolves. A trigger condition has only one.
func (c TriggerCondition[T]) If(holds func(v View, determined T) bool) TriggerCondition[T] {
	switch {
	case holds == nil:
		c = c.failing(errors.New("an \"if\" clause without a condition"))
	case c.onlyIf != nil:
		c = c.failing(errors.New("two \"if\" clauses"))
	}
	c.onlyIf = holds
	return c
}

// TriggeringFrom returns the trigger condition functioning in the zones it can trigger from, none of which is the battlefield (113.6k).
func (c TriggerCondition[T]) TriggeringFrom(zones ...Zone) TriggerCondition[T] {
	if err := checkZones(zones); err != nil {
		c = c.failing(err)
	} else if c.zones != 0 {
		c = c.failing(errors.New("a trigger condition with its zones given twice"))
	}
	c.zones = NewZoneSet(zones...)
	return c
}

// Described returns the trigger condition with the description, for logs and for what chooses.
func (c TriggerCondition[T]) Described(text string) TriggerCondition[T] {
	c.text = text
	return c
}

// failing returns it with why it isn't one, unless a reason is already known.
func (c TriggerCondition[T]) failing(err error) TriggerCondition[T] {
	if c.err == nil {
		c.err = err
	}
	return c
}
