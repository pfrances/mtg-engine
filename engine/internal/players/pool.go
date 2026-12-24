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
	mana  model.Mana
	terms model.ManaTerms
}

// total returns all the mana in the pool.
func (mp *pool) total() model.Mana {
	mana := mp.plain
	for _, t := range mp.termed {
		mana.Add(t.mana)
	}
	return mana
}

func (mp *pool) add(mana model.Mana, terms model.ManaTerms) {
	if terms.IsZero() {
		mp.plain.Add(mana)
		return
	}
	mp.termed = append(mp.termed, termedMana{mana: mana, terms: terms})
}

// spend takes the mana, which the pool holds, out of it: of each type, the mana with no terms before that which the player keeps until the turn ends.
func (mp *pool) spend(mana model.Mana) {
	for color, n := range mana {
		plain := min(n, mp.plain[color])
		mp.plain[color] -= plain
		n -= plain
		for i := range mp.termed {
			taken := min(n, mp.termed[i].mana[color])
			mp.termed[i].mana[color] -= taken
			n -= taken
		}
	}
	mp.termed = slices.DeleteFunc(mp.termed, func(t termedMana) bool { return t.mana == model.Mana{} })
}

// empty empties the pool of the unspent mana as a step ends (500.5), but for what is kept until the turn ends, unless its effects end with the step (514.2).
func (mp *pool) empty(turnEnds bool) {
	mp.plain = model.Mana{}
	mp.termed = slices.DeleteFunc(mp.termed, func(t termedMana) bool { return turnEnds || !t.terms.UntilEndOfTurn })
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
	}
	w.Close()
}
