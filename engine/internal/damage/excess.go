package damage

import (
	"math"

	"mtg-engine/model"
)

// lethality is what tells the damage beyond which it is excess damage to a permanent (120.4a).
type lethality interface {
	characteristics
	Damage(id model.ObjectID) int // the damage marked on it (120.6)
	CountersOn(id model.ObjectID) model.Counters
}

// SplitExcess returns the shares of n damage from the source when what is excess to the permanent is dealt to excessTo instead (120.4a): the permanent's, then
// excessTo's, one of which may be of none.
func SplitExcess(g lethality, source model.ObjectID, n int, permanent model.ObjectID, excessTo model.Recipient) []model.Share[model.Recipient] {
	kept := min(n, lethalTo(g, source, permanent))
	return []model.Share[model.Recipient]{{To: model.RecipientObject(permanent), Amount: kept}, {To: excessTo, Amount: n - kept}}
}

// lethalTo returns the damage from the source beyond which it is excess damage to the permanent (120.4a): what is lethal to a creature ([model.LethalDamage]), the
// loyalty of a planeswalker, the least of the two for one that is both. No damage is excess to another permanent, as the engine deals none to a battle.
func lethalTo(g lethality, source, permanent model.ObjectID) int {
	lethal := math.MaxInt
	ch := g.Characteristics(permanent)
	if ch.Types.Has(model.CardTypeCreature) {
		lethal = model.LethalDamage(ch.Toughness, g.Damage(permanent), g.Characteristics(source).Keywords.Has(model.KeywordDeathtouch))
	}
	if ch.Types.Has(model.CardTypePlaneswalker) {
		lethal = min(lethal, g.CountersOn(permanent).Of(model.CounterKindLoyalty))
	}
	return lethal
}
