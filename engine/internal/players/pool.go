package players

import (
	"slices"

	"mtg-engine/model"
)

// pool is a mana pool (106.4): its mana with no terms, and its mana with terms (106.6), each addition apart, in the order added.
type pool struct {
	plain  model.Mana
	termed []termedMana
}

type termedMana struct {
	mana   model.Mana
	terms  model.ManaTerms
	source model.ObjectID // the source of the ability that added it
}

// Spending is what says how mana with terms is spent on a cost.
type Spending struct {
	Allows   func(model.ManaTerms) bool                               // whether it may be spent on it (106.6)
	Triggers func(rider *model.ManaRider, source model.ObjectID) bool // whether spending it on it triggers its rider
	Fire     func(rider *model.ManaRider, source model.ObjectID)      // triggers the rider, as its mana is spent
}

// total returns all the mana in the pool.
func (mp *pool) total() model.Mana {
	mana := mp.plain
	for _, t := range mp.termed {
		mana.Add(t.mana)
	}
	return mana
}

func (mp *pool) add(mana model.Mana, terms model.ManaTerms, source model.ObjectID) {
	if terms.IsZero() {
		mp.plain.Add(mana)
		return
	}
	mp.termed = append(mp.termed, termedMana{mana: mana, terms: terms, source: source})
}

// spendable returns the mana in the pool that may be spent: that with no terms, and that with terms spends accepts.
func (mp *pool) spendable(spends func(model.ManaTerms) bool) model.Mana {
	mana := mp.plain
	for _, t := range mp.termed {
		if spends(t.terms) {
			mana.Add(t.mana)
		}
	}
	return mana
}

// spend takes the mana, which the pool holds as spendable, out of it, and fires the riders of the mana taken that trigger. Of each type, the restricted mana goes first,
// as fewer costs take it, then that whose rider triggers, then the mana with no terms, and last the rest of that with terms.
func (mp *pool) spend(mana model.Mana, spending Spending) {
	triggers := func(t *termedMana) bool { return t.terms.Spent != nil && spending.Triggers(t.terms.Spent, t.source) }
	for color, n := range mana {
		n = mp.takeTermed(color, n, spending.Fire, triggers, func(t *termedMana) bool { return t.terms.Only != nil && spending.Allows(t.terms) })
		n = mp.takeTermed(color, n, spending.Fire, triggers, triggers)
		plain := min(n, mp.plain[color])
		mp.plain[color] -= plain
		mp.takeTermed(color, n-plain, spending.Fire, triggers, func(t *termedMana) bool { return t.terms.Only == nil })
	}
	mp.termed = slices.DeleteFunc(mp.termed, func(t termedMana) bool { return t.mana == model.Mana{} })
}

// takeTermed takes up to n mana of the color out of the mana with terms that from accepts, and returns how much of n is left to take.
// The rider of what it takes, if it triggers, is fired, and triggers no more (603.7b).
func (mp *pool) takeTermed(color, n int, fire func(*model.ManaRider, model.ObjectID), triggers, from func(*termedMana) bool) int {
	for i := range mp.termed {
		t := &mp.termed[i]
		if n == 0 || t.mana[color] == 0 || !from(t) {
			continue
		}
		if triggers(t) {
			fire(t.terms.Spent, t.source)
			t.terms.Spent = nil
		}
		taken := min(n, t.mana[color])
		t.mana[color] -= taken
		n -= taken
	}
	return n
}

// empty empties the pool of the unspent mana as a step ends (500.5), but for that of the colors kept reports, and for what is kept until the turn ends,
// unless its effects end with the step (514.2).
func (mp *pool) empty(turnEnds bool, kept func(model.Color) bool) {
	lose(&mp.plain, kept)
	for i := range mp.termed {
		if t := &mp.termed[i]; turnEnds || !t.terms.UntilEndOfTurn {
			lose(&t.mana, kept)
		}
	}
	mp.termed = slices.DeleteFunc(mp.termed, func(t termedMana) bool { return t.mana == model.Mana{} })
}

// lose takes out of the mana that of each color kept doesn't report.
func lose(mana *model.Mana, kept func(model.Color) bool) {
	for c, n := range mana {
		if n > 0 && !kept(model.Color(c)) {
			mana[c] = 0
		}
	}
}

// copyInto returns a copy of the pool that shares with it no memory changed in place, made in what into holds where it is large enough.
func (mp *pool) copyInto(into pool) pool {
	return pool{plain: mp.plain, termed: append(into.termed[:0], mp.termed...)}
}

func (mp *pool) fingerprint(w fingerprintWriter) {
	w.Mana(mp.plain)
	if len(mp.termed) == 0 {
		return
	}
	w.Open()
	for _, t := range mp.termed {
		w.Mana(t.mana)
		w.Flag(t.terms.UntilEndOfTurn)
		w.Flag(t.terms.Spent != nil) // a rider triggers once (603.7b)
		w.Num(int(t.source))
	}
	w.Close()
}
