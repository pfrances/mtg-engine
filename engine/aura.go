package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// AttachedTo returns the object the permanent is attached to (303.4b): what an Aura enchants. It returns 0 for a permanent attached to nothing,
// and for an ID that isn't a permanent's, a phased-out permanent's or one that has ceased to exist included, whose host [Game.Object] reads.
func (g *Game) AttachedTo(id model.ObjectID) model.ObjectID {
	return attaching.AttachedTo((*attachingPort)(g), id)
}

// targetingIn returns what an object with the characteristics targets as it is cast (601.2c): the spell ability of an instant or sorcery ([spellAbilityIn]),
// or, for an Aura spell, its enchant ability (303.4a); [cardtext.NoAbility] for another spell.
func targetingIn(c layers.Characteristics) objects.OnStack {
	if a := spellAbilityIn(c); a != nil {
		return a
	}
	if !layers.IsAura(c) {
		return cardtext.NoAbility{}
	}
	return enchantTargets{filter: c.Enchant}
}

// enchantTargets is an Aura spell's enchant ability, as what the spell targets (303.4a): one permanent the filter matches.
type enchantTargets struct{ filter *model.ObjectFilter }

func (e enchantTargets) Announcement(*model.Triggering) model.Announcement {
	return model.NotModal(model.OneTarget(model.TargetSpec{Kind: model.TargetKindPermanent, Filter: *e.filter}))
}

func (enchantTargets) Effect() *model.Effect { return nil }
