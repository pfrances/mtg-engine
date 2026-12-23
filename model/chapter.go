package model

import "errors"

// SubtypeSaga is the enchantment type of a Saga (205.3h, 715).
const SubtypeSaga = "Saga"

// Chapter returns the chapter ability of the chapter symbol with the number and the effect (715.2b): "when one or more lore counters are put onto this Saga,
// if the number of lore counters on it was less than n and became at least n". "I, II" is the same as two chapter abilities of one paragraph (715.2c).
func Chapter(n int, effect Effect) TriggeredAbility {
	a := Whenever(Each(func(v View, e CountersPut) bool {
		return e.Object == v.Source() && e.Kind == CounterKindLore && e.Had < n && e.Has >= n
	}), effect)
	a.chapter = n
	if n < 1 {
		a = a.failing(errors.New("a chapter before the first"))
	}
	return a
}

// Chapter returns the number of its chapter symbol (715.2a); 0 for an ability that is no chapter ability.
func (a TriggeredAbility) Chapter() int { return a.chapter }
