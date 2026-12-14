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

// isAuraSpell reports whether the spell on the stack is an Aura spell (303.4a).
func (g *Game) isAuraSpell(id ObjectID) bool { return isAura(g.characteristics(id)) }

// resolveAura resolves the Aura spell (608.3b-c): with its target still legal (608.2b), it becomes a permanent attached to it ([attachment.attach]), bestowed if the spell was,
// as it enters the battlefield, so that what triggers on it entering sees it so. Otherwise it doesn't resolve and is put into its owner's graveyard;
// but a bestowed spell ceases to be bestowed, and resolves as the creature spell it is then, unattached (702.103e).
func (g *Game) resolveAura(id ObjectID) {
	if _, legal := g.legalTargets(id, targetingIn(g.characteristics(id)), g.viewOf(id)); !legal {
		if g.attachment.bestowed((*attachmentPort)(g), id) {
			m := g.asPermanent(id)
			m.Enters.Becomes = nil // 702.103e: it ceases to be bestowed, and resolves as a creature spell
			g.zoneChanges.move((*zoneChangesPort)(g), m)
			return
		}
		g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneGraveyard}})
		return
	}
	m := g.asPermanent(id)
	m.AttachTo = g.objects.Object(id).Cast().Targets[0][0].Object
	g.zoneChanges.move((*zoneChangesPort)(g), m)
}
