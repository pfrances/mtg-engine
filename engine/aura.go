package engine

import "mtg-engine/model"

// AttachedTo returns the object the permanent is attached to (303.4b): what an Aura enchants. It returns 0 for a permanent attached to nothing,
// and for an ID that isn't a permanent's.
func (g *Game) AttachedTo(id ObjectID) ObjectID {
	if g.permanent(id) == nil {
		return 0
	}
	return g.objects[id].attachedTo
}

// targetingIn returns what an object with the characteristics targets as it is cast (601.2c): the spell ability of an instant or sorcery ([spellAbilityIn]),
// or, for an Aura spell, its enchant ability (303.4a); nil for another spell.
func targetingIn(c characteristics) *Ability {
	if a := spellAbilityIn(c); a != nil {
		return a
	}
	if !isAura(c) {
		return nil
	}
	return &Ability{Targets: []TargetSpec{{Kind: TargetKindPermanent, Filter: *c.enchant}}}
}

// isAura reports whether an object with the characteristics is an Aura with an enchant ability (303.4, 702.5a).
func isAura(c characteristics) bool { return c.subtypes.Has(model.SubtypeAura) && c.enchant != nil }

// isAuraSpell reports whether the spell on the stack is an Aura spell (303.4a).
func (g *Game) isAuraSpell(id ObjectID) bool { return isAura(g.characteristics(id)) }

// resolveAura resolves the Aura spell (608.3b-c): with its target still legal (608.2b), it becomes a permanent attached to it, as it enters the battlefield,
// so that what triggers on it entering sees it attached; otherwise it doesn't resolve and is put into its owner's graveyard.
func (g *Game) resolveAura(id ObjectID) {
	if _, legal := g.legalTargets(id, targetingIn(g.characteristics(id)), g.viewOf(id)); !legal {
		g.moveObject(id, zoneGraveyard, g.owner(id))
		return
	}
	g.beginSimultaneous()
	perm := g.moveObjectAs(id, zoneBattlefield, g.controller(id), g.objects[id].form)
	g.objects[perm].attachedTo = g.objects[id].targets[0][0].Object
	g.layersChanged() // an effect's filter may read it
	g.endSimultaneous()
}

// illegalAuras returns the Auras on the battlefield attached to an illegal object or to none, which state-based actions put into their owners' graveyards (704.5m).
func (g *Game) illegalAuras() []ObjectID {
	var unattached []ObjectID
	for _, id := range g.battlefield {
		if c := g.characteristics(id); isAura(c) && !g.legallyAttached(id, c) {
			unattached = append(unattached, id)
		}
	}
	return unattached
}

// legallyAttached reports whether the Aura with the characteristics is attached to a permanent its enchant ability allows (303.4c, 702.5a), other than itself (303.4d).
func (g *Game) legallyAttached(id ObjectID, c characteristics) bool {
	to := g.objects[id].attachedTo
	return to != id && g.permanent(to) != nil && g.view(id, g.controller(id)).matches(c.enchant, to)
}
