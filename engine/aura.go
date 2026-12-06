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

// resolveAura resolves the Aura spell (608.3b-c): with its target still legal (608.2b), it becomes a permanent attached to it, bestowed if the spell was,
// as it enters the battlefield, so that what triggers on it entering sees it so. Otherwise it doesn't resolve and is put into its owner's graveyard;
// but a bestowed spell ceases to be bestowed, and resolves as the creature spell it is then, unattached (702.103e).
func (g *Game) resolveAura(id ObjectID) {
	bestowed := g.objects[id].bestowed
	if _, legal := g.legalTargets(id, targetingIn(g.characteristics(id)), g.viewOf(id)); !legal {
		if bestowed {
			g.objects[id].bestowed = false
			g.move(zoneMove{id: id, to: zoneBattlefield, controller: g.controller(id), as: g.objects[id].form, altCost: g.objects[id].altCost}) // 608.3a
			return
		}
		g.move(zoneMove{id: id, to: zoneGraveyard})
		return
	}
	g.move(zoneMove{id: id, to: zoneBattlefield, controller: g.controller(id), as: g.objects[id].form, attachTo: g.objects[id].targets[0][0].Object, bestowed: bestowed,
		altCost: g.objects[id].altCost})
}

// illegalAuras returns the Auras on the battlefield attached to an illegal object or to none, which state-based actions put into their owners' graveyards (704.5m),
// but for the bestowed ones, which become unattached and cease to be bestowed instead (702.103f).
func (g *Game) illegalAuras() (unattached, unbestowed []ObjectID) {
	for _, id := range g.battlefield {
		if c := g.characteristics(id); isAura(c) && !g.legallyAttached(id, c) {
			if g.objects[id].bestowed {
				unbestowed = append(unbestowed, id)
			} else {
				unattached = append(unattached, id)
			}
		}
	}
	return unattached, unbestowed
}

// legallyAttached reports whether the Aura with the characteristics is attached to a permanent its enchant ability allows (303.4c, 702.5a), other than itself (303.4d).
func (g *Game) legallyAttached(id ObjectID, c characteristics) bool {
	to := g.objects[id].attachedTo
	return to != id && g.permanent(to) != nil && g.view(id, g.controller(id)).matches(c.enchant, to)
}

// bestowEffect is what bestow makes the spell or permanent (702.103b): an Aura enchantment with enchant creature. Every bestowed object shares it,
// so that its enchant ability is the same filter in every table of the layers.
var bestowEffect = model.LayeredEffect{ //nolint:gochecknoglobals // a read-only value, never written
	Become:     &model.TypeLine{Types: model.NewTypeSet(CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura)},
	AddEnchant: model.EnchantCreature(),
}

// bestowing returns [bestowEffect] for the bestowed spell or permanent on the row of the table, from the time it was put onto the stack, as it is,
// until it ceases to be bestowed. It affects that row only, so it has started, as a resolution's.
func bestowing(timestamp, row, rows int) layeredEffect {
	affected := make([]bool, rows)
	affected[row] = true
	return layeredEffect{timestamp: timestamp, source: row, static: &bestowEffect, started: true, exists: true, affected: affected}
}

// unbestow has the permanent cease to be bestowed (702.103f): it becomes unattached, and the effect that made it an Aura ends.
func (g *Game) unbestow(id ObjectID) {
	g.objects[id].attachedTo, g.objects[id].bestowed = 0, false
	g.layersChanged()
}

// castBestowed reports whether a spell cast for the alternative cost is cast bestowed (702.103a): for its bestow cost.
// It is then bestowed until it ceases to be (702.103e-f), while the permanent it became still had its bestow cost paid (400.7d).
func castBestowed(altCost string) bool { return altCost == model.BestowCost }
