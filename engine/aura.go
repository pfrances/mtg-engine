package engine

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// AttachedTo returns the object the permanent is attached to (303.4b): what an Aura enchants. It returns 0 for a permanent attached to nothing,
// and for an ID that isn't a permanent's, a phased-out permanent's or one that has ceased to exist included, whose host [Game.Object] reads.
func (g *Game) AttachedTo(id ObjectID) ObjectID {
	if g.objects.permanent(id) == nil {
		return 0
	}
	return g.objects.byID[id].attachedTo
}

// targetingIn returns what an object with the characteristics targets as it is cast (601.2c): the spell ability of an instant or sorcery ([spellAbilityIn]),
// or, for an Aura spell, its enchant ability (303.4a); [noAbility] for another spell.
func targetingIn(c characteristics) onStack {
	if a := spellAbilityIn(c); a != nil {
		return a
	}
	if !isAura(c) {
		return noAbility{}
	}
	return enchantTargets{filter: c.enchant}
}

// enchantTargets is an Aura spell's enchant ability, as what the spell targets (303.4a): one permanent the filter matches.
type enchantTargets struct{ filter *ObjectFilter }

func (e enchantTargets) Announcement(*model.Triggering) model.Announcement {
	return model.NotModal(model.OneTarget(TargetSpec{Kind: TargetKindPermanent, Filter: *e.filter}))
}

func (enchantTargets) Effect() *model.Effect { return nil }

// isAura reports whether an object with the characteristics is an Aura with an enchant ability (303.4, 702.5a).
func isAura(c characteristics) bool { return c.subtypes.Has(model.SubtypeAura) && c.enchant != nil }

// isAuraSpell reports whether the spell on the stack is an Aura spell (303.4a).
func (g *Game) isAuraSpell(id ObjectID) bool { return isAura(g.characteristics(id)) }

// resolveAura resolves the Aura spell (608.3b-c): with its target still legal (608.2b), it becomes a permanent attached to it ([Game.attach]), bestowed if the spell was,
// as it enters the battlefield, so that what triggers on it entering sees it so. Otherwise it doesn't resolve and is put into its owner's graveyard;
// but a bestowed spell ceases to be bestowed, and resolves as the creature spell it is then, unattached (702.103e).
func (g *Game) resolveAura(id ObjectID) {
	if _, legal := g.legalTargets(id, targetingIn(g.characteristics(id)), g.viewOf(id)); !legal {
		if g.bestowed(id) {
			m := g.asPermanent(id)
			m.enters.becomes = nil // 702.103e: it ceases to be bestowed, and resolves as a creature spell
			g.move(m)
			return
		}
		g.move(zoneMove{id: id, enters: objectState{zone: zoneGraveyard}})
		return
	}
	m := g.asPermanent(id)
	m.attachTo = g.objects.byID[id].targets[0][0].Object
	g.move(m)
}

// illegalAttachments returns the permanents on the battlefield attached illegally ([Game.canBeAttached]) or, for an Aura, to nothing:
// the Auras that state-based actions put into their owners' graveyards (704.5m, 303.4c-d), and the others, which become unattached (704.5n, 301.5c),
// as a bestowed Aura does, which ceases to be bestowed then (702.103f).
func (g *Game) illegalAttachments() (graveyard, unattached []ObjectID) {
	for _, id := range g.objects.battlefield {
		o := &g.objects.byID[id]
		aura := isAura(g.characteristics(id))
		if o.attachedTo == 0 && !aura || o.attachedTo != 0 && g.canBeAttached(id, o.attachedTo) {
			continue
		}
		if aura && !g.bestowed(id) {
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
	o := g.objects.permanent(id)
	if o == nil || o.attachedTo == to || !g.canBeAttached(id, to) {
		return false
	}
	defer g.changingLayers()()
	o.attachedTo = to
	g.restamp(id)
	return true
}

// canBeAttached reports whether the object, as it is, can be attached to the permanent (701.3a): an Aura to what its enchant ability allows (702.5a, 303.4j),
// unless it is also a creature (303.4d); an Equipment to a creature, unless it is also one (301.5, 301.5c); neither to itself (303.4d, 301.5c).
// Anything else can't be attached (701.3b). It reads the object in whatever zone it is, so that an Aura about to enter the battlefield attached is checked as it is there.
// "You" in an enchant ability is the controller of the Aura as the layers make it (109.5, 613.1b): a permanent's is that of layer 2, as a control effect changes it.
// A player as what an Aura enchants (303.4b) and reconfigure (702.151) are not supported: no card of the catalog needs them.
func (g *Game) canBeAttached(id, to ObjectID) bool {
	return g.canBeAttachedIn(id, g.objects.byID[id].objectState, g.controller(id), to)
}

// canBeAttachedIn reports whether the object, in the state, could be attached to the permanent, as [Game.canBeAttached] does, if player you controlled it: an Aura about to enter
// the battlefield is read as it would exist there (614.12), under the control of the player who would control it, which no effect has changed yet.
func (g *Game) canBeAttachedIn(id ObjectID, st objectState, you PlayerID, to ObjectID) bool {
	if id == to || g.objects.permanent(to) == nil {
		return false
	}
	c := g.characteristicsIn(id, st)
	return g.view(id, you).canBeAttachedAs(&c, g.characteristics(to).types, to)
}

// canBeAttachedAs reports whether the attachment, which is as c and which the view is of, can be attached to the permanent to, which has the types: the one decision (701.3a),
// whichever the state the attachment and the permanent are read in, the game's or the table of the layers'.
func (v *view) canBeAttachedAs(c *characteristics, types TypeSet, to ObjectID) bool {
	if c.types.Has(CardTypeCreature) {
		return false // 303.4d, 301.5c
	}
	switch {
	case isAura(*c):
		return v.matches(c.enchant, to)
	case c.subtypes.Has(model.SubtypeEquipment):
		return types.Has(CardTypeCreature) // 301.5
	default:
		return false
	}
}

// becoming returns the effect what its cast made the spell or permanent on the row of the table ([objectState].becomes), from the time it was put onto
// the stack, as it is, until it ends: bestow's Aura (702.103b). It affects that row only, so it has started, as a resolution's. The card's alternative cost
// holds the effect, so that its enchant ability is the same filter in every table of the layers.
// A keyword counter's effect is another that affects its object alone ([keywordCounterEffects]).
func becoming(p *cardtext.Parts, at cardtext.Timestamp, row, rows int) layeredEffect {
	affected := make([]bool, rows)
	affected[row] = true
	return layeredEffect{stamp: madeStamp(at), source: row, parts: p, started: true, exists: true, affected: affected}
}

// attachingAsItEnters settles what the Aura about to enter the battlefield will enchant (303.4b): what the move says, as the target of an Aura spell resolving,
// or else what the player putting it there chooses among what it could enchant on the battlefield as it was before the event, without targeting it (303.4f):
// not a permanent entering with it, which the rulings of Open the Vaults (2020-08-07) say. It reports whether it enters: an Aura with nothing
// it can enchant stays where it is, or, from the stack, is put into its owner's graveyard instead, which left then says (303.4g, 303.4i). Any other move enters.
// This is a rule of the zone change, not a replacement effect (614.1): [Game.move] runs it once the replacements have settled where the object goes and under
// whose control, so that no choice is made for a move a replacement sends elsewhere. The Aura is read as it would exist on the battlefield (614.12):
// a bestowed spell that ceased to be bestowed as it resolves enters as the creature it then is (702.103e).
// An Aura token is not created (303.4g).
func (g *Game) attachingAsItEnters(m *zoneMove) (left model.LeftZone, enters bool) {
	if m.enters.zone != zoneBattlefield || !isAura(g.characteristicsIn(m.id, m.enters)) {
		return model.LeftZone{}, true
	}
	if m.attachTo == 0 {
		var can []ObjectID
		for _, to := range g.beforeEvent().battlefield { // 303.4f: not what enters with it; canBeAttachedIn leaves out what has left
			if g.canBeAttachedIn(m.id, m.enters, m.enters.controller, to) {
				can = append(can, to)
			}
		}
		if len(can) > 0 {
			chose := Choice{Player: m.enters.controller, Object: m.id, Purpose: model.Purpose{Action: model.ActionAttach}, Options: choosing.ObjectOptions(can), Least: 1, Most: 1}
			m.attachTo = g.choose(chose)[0].Object
		}
	}
	if m.attachTo != 0 && g.canBeAttachedIn(m.id, m.enters, m.enters.controller, m.attachTo) {
		return model.LeftZone{}, true
	}
	if g.objects.byID[m.id].zone == zoneStack {
		return g.move(zoneMove{id: m.id, enters: objectState{zone: zoneGraveyard}}), false
	}
	return model.LeftZone{}, false
}

// unattach has the permanent become unattached (701.3d); a bestowed Aura ceases to be bestowed as it does, and the effect that made it an Aura ends (702.103f).
func (g *Game) unattach(id ObjectID) {
	if g.bestowed(id) {
		g.objects.byID[id].becomes = nil
	}
	defer g.changingLayers()()
	g.objects.byID[id].attachedTo = 0
}

// unattachFromLeft has what is attached to the permanents that left the battlefield in the batch of events that just closed become unattached (701.3d):
// a bestowed Aura ceases to be bestowed (702.103f), and another Aura is then attached to nothing (704.5m). It happens as the event ends, once its triggered abilities
// are found: one looking back sees what the Aura enchanted as the permanent left (603.10a), and an Aura that leaves in the same event leaves as the Aura it was.
func (g *Game) unattachFromLeft() {
	hosts := g.leftHosts
	g.leftHosts = nil
	g.unattachFrom(hosts)
}

// unattachFrom has what is attached to one of the hosts, which have left the battlefield, become unattached.
func (g *Game) unattachFrom(hosts []ObjectID) {
	for _, a := range g.objects.battlefield {
		if slices.Contains(hosts, g.objects.byID[a].attachedTo) {
			g.unattach(a)
		}
	}
}

// bestowed reports whether the spell or permanent is bestowed (702.103b): its cast record says its bestow cost was paid, which the permanent keeps
// (400.7d), and its state still has the effect that made it an Aura, until it ceases to be bestowed (702.103e-f).
func (g *Game) bestowed(id ObjectID) bool {
	o := &g.objects.byID[id]
	return o.alternativeCost == model.AlternativeCostKindBestow && o.becomes != nil
}
