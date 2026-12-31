package paying

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// reversal is what reverses the mana abilities a player activates for an action that turns out illegal (734.1), but those that can't be reversed ([irreversible]):
// their sources stay tapped or gone, their mana stays in the pool, what they triggered waits, and the game's observer is told of them. The game reverses every other one,
// though 734.1 leaves it to the player.
// A triggered ability that triggers only once each turn, which a reversed activation had triggered, stays untriggered by a kept one made after it (603.2):
// the game looks at what triggers as each ability is activated, and doesn't do so again.
type reversal struct {
	restorePool func() // returns the pool to what it was before the first activation
	reversible  []reversibleActivation
	kept        []manaAddition // what those that stay added to the pool
	stays       bool           // whether one that can't be reversed was activated
	// keptAskedMana is whether one that stays asked mana: which mana it spent isn't followed, so no ability is then reversed, as each may have added some of it (734.1).
	keptAskedMana bool
}

// reversibleActivation is a mana ability activated that can be reversed: its source, and what triggered and what was held for the game's observer as it was activated.
type reversibleActivation struct {
	source         model.ObjectID
	triggers, held span
}

// span is a range of the waiting triggered abilities, or of the held events, from its first up to but not including to.
type span struct{ from, to int }

// manaAddition is mana an ability added to a pool, with its terms (106.6) and its source.
type manaAddition struct {
	mana   model.Mana
	terms  model.ManaTerms
	source model.ObjectID
}

// activate has player p activate the mana ability ([activateManaAbility]), and notes what reversing it, or keeping it, takes.
func (r *reversal) activate(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, cost payment.Payment, resolve func() model.Mana, ability *cardtext.ManaDef) {
	if irreversible(ability) {
		r.stays = true
		r.keptAskedMana = r.keptAskedMana || ability.Cost.Mana != (model.ManaCost{})
		activateManaAbility(w, g, p, id, cost, resolve, ability, &r.kept)
		return
	}
	a := reversibleActivation{source: id, triggers: span{from: g.WaitingTriggers()}, held: span{from: g.HeldEvents()}}
	activateManaAbility(w, g, p, id, cost, resolve, ability, nil)
	a.triggers.to, a.held.to = g.WaitingTriggers(), g.HeldEvents()
	r.reversible = append(r.reversible, a)
}

// reverse reverses the abilities that player p activated and that can be, and reports whether that is all of them.
func (r *reversal) reverse(w *world.State, g Asks, p model.PlayerID) (all bool) {
	if r.keptAskedMana {
		return false
	}
	triggers, held := g.WaitingTriggers(), g.HeldEvents()
	for _, a := range r.reversible {
		g.SetTapped(a.source, false)
	}
	g.ForgetTriggersBetween(triggers, g.WaitingTriggers()) // what the untapping triggered and told is forgotten too
	g.ForgetHeldEvents(held, g.HeldEvents())
	for _, a := range slices.Backward(r.reversible) { // the later ones first, as forgetting moves them
		g.ForgetTriggersBetween(a.triggers.from, a.triggers.to)
		g.ForgetHeldEvents(a.held.from, a.held.to)
	}
	r.restorePool()
	for _, a := range r.kept {
		w.Players.AddMana(p, a.mana, a.terms, a.source)
	}
	w.Layers.ChangedIfRead(layers.ManaPools)
	return !r.stays
}
