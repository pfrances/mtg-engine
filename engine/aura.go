package engine

import (
	"slices"

	"mtg-engine/model"
)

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

// resolveAura resolves the Aura spell (608.3b-c): with its target still legal (608.2b), it becomes a permanent attached to it ([Game.attach]), bestowed if the spell was,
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

// illegalAttachments returns the permanents on the battlefield attached illegally ([Game.canBeAttached]) or, for an Aura, to nothing:
// the Auras that state-based actions put into their owners' graveyards (704.5m, 303.4c-d), and the others, which become unattached (704.5n, 301.5c),
// as a bestowed Aura does, which ceases to be bestowed then (702.103f).
func (g *Game) illegalAttachments() (graveyard, unattached []ObjectID) {
	for _, id := range g.battlefield {
		o := &g.objects[id]
		aura := isAura(g.characteristics(id))
		if o.attachedTo == 0 && !aura || o.attachedTo != 0 && g.canBeAttached(id, o.attachedTo) {
			continue
		}
		if aura && !o.bestowed {
			graveyard = append(graveyard, id)
		} else {
			unattached = append(unattached, id)
		}
	}
	return graveyard, unattached
}

// attach attaches the Aura or Equipment to the permanent (701.3a), and reports whether it moved: it doesn't if it can't be attached to it (701.3b, [Game.canBeAttached]),
// nor if it is already attached to it, the effect then doing nothing (701.3b). Attached to a new object, it receives a new timestamp (701.3c, 613.7e).
func (g *Game) attach(id, to ObjectID) bool {
	o := g.permanent(id)
	if o == nil || o.attachedTo == to || !g.canBeAttached(id, to) {
		return false
	}
	g.clock++
	o.attachedTo, o.timestamp = to, g.clock
	g.layersChanged()
	return true
}

// canBeAttached reports whether the object, as it is, can be attached to the permanent (701.3a): an Aura to what its enchant ability allows (303.4a, 303.4c),
// unless it is also a creature (303.4d); an Equipment to a creature, unless it is also one (301.5, 301.5c); neither to itself (303.4d, 301.5c).
// Anything else can't be attached (701.3b). It reads the object in whatever zone it is, so that an Aura about to enter the battlefield attached is checked as it is there.
// TODO: a player as what an Aura enchants (303.4b), and reconfigure (702.151), once a card needs them.
func (g *Game) canBeAttached(id, to ObjectID) bool {
	if id == to || g.permanent(to) == nil {
		return false
	}
	c := g.characteristics(id)
	if c.types.Has(CardTypeCreature) {
		return false // 303.4d, 301.5c
	}
	switch {
	case isAura(c):
		return g.view(id, g.controller(id)).matches(c.enchant, to)
	case c.subtypes.Has(model.SubtypeEquipment):
		return g.characteristics(to).types.Has(CardTypeCreature) // 301.5
	default:
		return false
	}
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

// attachingAsItEnters settles what the Aura about to enter the battlefield will enchant (303.4b): what the move says, as the target of an Aura spell resolving,
// or else what the player putting it there chooses among what it could enchant, without targeting it (303.4f). It reports whether it enters: an Aura with nothing
// it can enchant stays where it is, or, from the stack, is put into its owner's graveyard instead, which left then says (303.4g, 303.4i). Any other move enters.
// This is a rule of the zone change, not a replacement effect (614.1): [Game.move] runs it once the replacements have settled where the object goes and under
// whose control, so that no choice is made for a move a replacement sends elsewhere. The Aura is read as it is before it moves.
// TODO: read it as it would exist on the battlefield (614.12), and an Aura token isn't created (303.4g), once either matters.
func (g *Game) attachingAsItEnters(m *zoneMove) (left model.LeftZone, enters bool) {
	if m.to != zoneBattlefield || !isAura(g.characteristics(m.id)) {
		return model.LeftZone{}, true
	}
	if m.attachTo == 0 {
		var can []ObjectID
		for _, to := range g.battlefield {
			if g.canBeAttached(m.id, to) {
				can = append(can, to)
			}
		}
		if len(can) > 0 {
			chose := Choice{Player: m.controller, Object: m.id, Purpose: model.Purpose{Action: model.ActionAttach}, Options: objectOptions(can), Least: 1, Most: 1}
			m.attachTo = g.choose(chose)[0].Object
		}
	}
	if m.attachTo != 0 && g.canBeAttached(m.id, m.attachTo) {
		return model.LeftZone{}, true
	}
	if g.objects[m.id].zone == zoneStack {
		return g.move(zoneMove{id: m.id, to: zoneGraveyard}), false
	}
	return model.LeftZone{}, false
}

// unattach has the permanent become unattached (701.3d); a bestowed Aura ceases to be bestowed as it does, and the effect that made it an Aura ends (702.103f).
func (g *Game) unattach(id ObjectID) {
	g.objects[id].attachedTo, g.objects[id].bestowed = 0, false
	g.layersChanged()
}

// unattachFromLeft has what is attached to the permanents that left the battlefield in the batch of events that just closed become unattached (701.3d):
// a bestowed Aura ceases to be bestowed (702.103f), and another Aura is then attached to nothing (704.5m). It happens as the event ends, once its triggered abilities
// are found: one looking back sees what the Aura enchanted as the permanent left (603.10a), and an Aura that leaves in the same event leaves as the Aura it was.
func (g *Game) unattachFromLeft() {
	hosts := g.leftHosts
	g.leftHosts = nil
	for _, a := range g.battlefield {
		if slices.Contains(hosts, g.objects[a].attachedTo) {
			g.unattach(a)
		}
	}
}

// castBestowed reports whether a spell cast for the alternative cost is cast bestowed (702.103a): for its bestow cost.
// It is then bestowed until it ceases to be (702.103e-f), while the permanent it became still had its bestow cost paid (400.7d).
func castBestowed(altCost string) bool { return altCost == model.BestowCost }
