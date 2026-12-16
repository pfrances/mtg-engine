package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// AttachedTo returns the object the permanent is attached to (303.4b): what an Aura enchants. It returns 0 for a permanent attached to nothing,
// and for an ID that isn't a permanent's, a phased-out permanent's or one that has ceased to exist included, whose host [Game.Object] reads.
func (g *Game) AttachedTo(id ObjectID) ObjectID {
	return g.attachment.attachedTo((*attachmentPort)(g), id)
}

// targetingIn returns what an object with the characteristics targets as it is cast (601.2c): the spell ability of an instant or sorcery ([spellAbilityIn]),
// or, for an Aura spell, its enchant ability (303.4a); [cardtext.NoAbility] for another spell.
func targetingIn(c layers.Characteristics) objects.OnStack {
	if a := spellAbilityIn(c); a != nil {
		return a
	}
	if !isAura(c) {
		return cardtext.NoAbility{}
	}
	return enchantTargets{filter: c.Enchant}
}

// enchantTargets is an Aura spell's enchant ability, as what the spell targets (303.4a): one permanent the filter matches.
type enchantTargets struct{ filter *ObjectFilter }

func (e enchantTargets) Announcement(*model.Triggering) model.Announcement {
	return model.NotModal(model.OneTarget(TargetSpec{Kind: TargetKindPermanent, Filter: *e.filter}))
}

func (enchantTargets) Effect() *model.Effect { return nil }

// isAura reports whether an object with the characteristics is an Aura with an enchant ability (303.4, 702.5a).
func isAura(c layers.Characteristics) bool {
	return c.Subtypes.Has(model.SubtypeAura) && c.Enchant != nil
}
