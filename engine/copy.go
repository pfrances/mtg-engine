package engine

import "mtg-engine/model"

// A permanent may enter the battlefield as a copy of another (614.1c, 707.5): "You may have Chameleon enter as a copy of a creature you control". It becomes a copy
// as it enters, not after: its controller chooses what it copies as the replacement effect applies, and the copiable values it acquires (707.2) are those of the permanent
// copied once the layer 1 effects on it have applied (613.2c, 707.3), with the exceptions the effect makes (707.9). They are a face, which the object has
// ([objectState].copiedFace, made by a rule, for what reads its abilities and for layer 1a, which gives it the values (613.2a) and applies them to its characteristics like any other).
// What isn't copiable values isn't copied: counters, status, what is attached to it, the effects of other layers, a bestowed permanent's being an Aura (707.2, 702.103b).
//
// TODO(707.5): the replacement effects of the copy that modify how it enters ("enters with", "as this enters") take effect, as the copy enters.
// TODO(707.2c, 613.8a): a copy effect that a static ability generates, whose copiable values are determined as it starts to apply, and may depend on another effect of layer 1.
// TODO(707.4): a copy effect that has a permanent copy another, and the copy effects that apply to it in timestamp order (613.7).

// copyingAsItEnters has the player who puts the permanent onto the battlefield choose what it enters as a copy of, among the permanents on the battlefield that the effect allows
// (614.12a), not one entering at the same time, and returns the copiable values it acquires, or nil if they choose none, or there is none to choose (707.5). The permanent is read where it is until it enters (614.12).
func (g *Game) copyingAsItEnters(m zoneMove, as *model.EntersAsCopy) *face {
	v := g.view(m.id, m.enters.controller)
	var can []ObjectID
	for _, id := range g.beforeEvent().battlefield { // 614.12a: what is already there, not what enters with it
		if g.permanent(id) != nil && v.matches(&as.Of, id) {
			can = append(can, id)
		}
	}
	if len(can) == 0 {
		return nil
	}
	chose := Choice{Player: m.enters.controller, Object: m.id, Purpose: model.Purpose{Action: model.ActionCopy}, Options: objectOptions(can), Most: 1}
	chosen := g.choose(chose)
	if len(chosen) == 0 {
		return nil
	}
	values := g.characteristics(chosen[0].Object).values.CopiableValues // after layer 1 (613.2c), so the copy of a copy has the values copied (707.3)
	if as.Except != nil {
		as.Except(&values)
	}
	return newFace(values)
}

// copyCard creates a copy of the card in the zone the card is in, which the card doesn't leave (707.12), owned by the card's owner, and returns the object it is; 0 if the card isn't in a zone
// a card is in other than the stack and the battlefield. The copy has the copiable values of the card (707.2): it shares its definition. It isn't put there, so that nothing triggers on it.
func (g *Game) copyCard(id ObjectID) ObjectID {
	o := g.objects[id]
	if o.zone == zoneBattlefield || o.zone == zoneStack || o.zone == zoneNone || o.zone == zonePhasedOut { // a phased-out permanent is on the battlefield (702.26d)
		return 0
	}
	c := g.newCard(g.cards[o.card].entry, g.owner(id), false)
	g.cards[c].copy = true
	return g.putCard(c, o.zone, g.owner(id))
}
