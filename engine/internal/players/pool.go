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
	Allows   func(model.ManaTerms, model.ObjectID) bool               // whether it may be spent on it (106.6)
	Triggers func(rider *model.ManaRider, source model.ObjectID) bool // whether spending it on it triggers its rider
	Fire     func(rider *model.ManaRider, source model.ObjectID)      // triggers the rider, as its mana is spent
	Grants   func(grant *model.ManaGrant, source model.ObjectID) bool // whether spending it on it grants something (106.6)
	Grant    func(grant *model.ManaGrant, source model.ObjectID)      // grants it, once for each mana spent (106.6a)
}

func (s Spending) triggers(t *termedMana) bool {
	return t.terms.Spent != nil && s.Triggers(t.terms.Spent, t.source)
}

func (s Spending) grants(t *termedMana) bool {
	return t.terms.Grant != nil && s.Grants(t.terms.Grant, t.source)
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

// spendable returns the mana in the pool that may be spent: that with no terms, and that with terms spends accepts, which is told its source.
func (mp *pool) spendable(spends func(model.ManaTerms, model.ObjectID) bool) model.Mana {
	mana := mp.plain
	for _, t := range mp.termed {
		if spends(t.terms, t.source) {
			mana.Add(t.mana)
		}
	}
	return mana
}

// spend takes the mana, which the pool holds as spendable, out of it, fires the riders of the mana taken that trigger and grants what it grants. Of each type, the restricted mana
// goes first, as fewer costs take it, then that which spending it does something with, then the mana with no terms, and last the rest of that with terms.
func (mp *pool) spend(mana model.Mana, spending Spending) {
	does := func(t *termedMana) bool { return spending.triggers(t) || spending.grants(t) }
	for color, n := range mana {
		n = mp.takeTermed(color, n, spending, func(t *termedMana) bool { return t.terms.Only != nil && spending.Allows(t.terms, t.source) })
		n = mp.takeTermed(color, n, spending, does)
		plain := min(n, mp.plain[color])
		mp.plain[color] -= plain
		mp.takeTermed(color, n-plain, spending, func(t *termedMana) bool { return t.terms.Only == nil })
	}
	mp.termed = slices.DeleteFunc(mp.termed, func(t termedMana) bool { return t.mana == model.Mana{} })
}

// takeTermed takes up to n mana of the color out of the mana with terms that from accepts, and returns how much of n is left to take.
// The rider of what it takes, if it triggers, is fired, and triggers no more (603.7b). What it takes grants, if it does, once for each mana (106.6).
func (mp *pool) takeTermed(color, n int, spending Spending, from func(*termedMana) bool) int {
	for i := range mp.termed {
		t := &mp.termed[i]
		if n == 0 || t.mana[color] == 0 || !from(t) {
			continue
		}
		if spending.triggers(t) {
			spending.Fire(t.terms.Spent, t.source)
			t.terms.Spent = nil
		}
		taken := min(n, t.mana[color])
		if spending.grants(t) {
			for range taken {
				spending.Grant(t.terms.Grant, t.source)
			}
		}
		t.mana[color] -= taken
		n -= taken
	}
	return n
}

// empty empties the pool of the unspent mana as a step ends (500.5): mana of each type becomes of the type becomes returns, or is lost for 0. What is kept until the turn ends stays
// as it is, unless its effects end with the step (514.2), and they keep it no longer.
func (mp *pool) empty(turnEnds bool, becomes func(model.Color) model.Color) {
	mp.plain = unspent(mp.plain, becomes)
	for i := range mp.termed {
		if t := &mp.termed[i]; turnEnds || !t.terms.UntilEndOfTurn {
			t.mana, t.terms.UntilEndOfTurn = unspent(t.mana, becomes), false
		}
	}
	mp.termed = slices.DeleteFunc(mp.termed, func(t termedMana) bool { return t.mana == model.Mana{} })
}

// unspent returns what the mana is once the step it wasn't spent in ends.
func unspent(mana model.Mana, becomes func(model.Color) model.Color) (left model.Mana) {
	for c, n := range mana {
		if n == 0 {
			continue
		}
		if to := becomes(model.Color(c)); to != 0 {
			left[to] += n
		}
	}
	return left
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
		w.Flag(t.terms.Grant != nil)
		w.Num(int(t.source))
	}
	w.Close()
}
