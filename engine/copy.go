package engine

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// A permanent may enter the battlefield as a copy of another (614.1c, 707.5): "You may have Chameleon enter as a copy of a creature you control". It becomes a copy
// as it enters, not after: its controller chooses what it copies as the replacement effect applies, and the copiable values it acquires (707.2) are those of the permanent
// copied once the layer 1 effects on it have applied (613.2c, 707.3), with the exceptions the effect makes (707.9). They are a face, which the object has
// ([layers.ObjectState].CopiedFace, made by a rule, for what reads its abilities and for layer 1a, which gives it the values (613.2a) and applies them to its characteristics like any other).
// What isn't copiable values isn't copied: counters, status, what is attached to it, the effects of other layers, a bestowed permanent's being an Aura (707.2, 702.103b).
//
// TODO(#125, 707.2c, 613.8a): a copy effect that a static ability generates, whose copiable values are determined as it starts to apply, and may depend on another effect of layer 1.
// TODO(#125, 707.4): a copy effect that has a permanent copy another, and the copy effects that apply to it in timestamp order (613.7).

// copiedFace returns the copiable values a permanent entering as a copy acquires (707.5), which the player it enters under the control of chose before it entered
// (614.12a, [model.MayEnterAsCopy]): those of the permanent copied, with the exception the effect makes.
func (g *Game) copiedFace(as *model.EntersAsCopy) *cardtext.Face {
	values := g.characteristics(as.Of).Values.CopiableValues // after layer 1 (613.2c), so the copy of a copy has the values copied (707.3)
	if as.Except != nil {
		as.Except(&values)
	}
	return cardtext.NewFace(values)
}

// copyCard creates a copy of the card in the zone the card is in, which the card doesn't leave (707.12), owned by the card's owner, and returns the object it is; 0 if the card isn't in a zone
// a card is in other than the stack and the battlefield. The copy has the copiable values of the card (707.2): it shares its definition. It isn't put there, so that nothing triggers on it.
func (g *Game) copyCard(id ObjectID) ObjectID {
	o := g.objects.byID[id]
	if o.Zone == zoneBattlefield || o.Zone == zoneStack || o.Zone == zoneNone || o.Zone == zonePhasedOut { // a phased-out permanent is on the battlefield (702.26d)
		return 0
	}
	c := g.newCard(g.objects.cards[o.card].entry, g.objects.owner(id), false)
	g.objects.cards[c].copy = true
	return g.putCard(c, o.Zone, g.objects.owner(id))
}
