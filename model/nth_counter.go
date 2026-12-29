package model

import "errors"

// NthCounterPutOnThis is "when the [n]th [kind] counter is put on this [object]" (122.7): one or more counters of the kind are put on it, which had fewer than n of them
// before and has n or more after.
func NthCounterPutOnThis(n int, kind CounterKind) TriggerCondition[CountersPut] {
	c := Each(func(v View, e CountersPut) bool { return e.putsNth(n, kind, v.Source()) })
	if n < 1 {
		c = c.failing(errors.New("a counter before the first"))
	}
	return c
}

// putsNth reports whether these are counters of the kind put on the object that had fewer than n of them before and has n or more after (122.7, 715.2b).
func (e CountersPut) putsNth(n int, kind CounterKind, on ObjectID) bool {
	return e.Object == on && e.Kind == kind && e.Had < n && e.Has >= n
}
