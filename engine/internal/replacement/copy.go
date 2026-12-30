package replacement

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// A permanent may enter the battlefield as a copy of another (614.1c, 707.5): "You may have Chameleon enter as a copy of a creature you control". It becomes a copy
// as it enters, not after: its controller chooses what it copies as the replacement effect applies, and the copiable values it acquires (707.2) are those of the permanent
// copied once the layer 1 effects on it have applied (613.2c, 707.3), or of the card in a graveyard copied, with the exceptions the effect makes (707.9). They are a face, which the object has
// ([layers.ObjectState].CopiedFace, made by a rule, for what reads its abilities and for layer 1a, which gives it the values (613.2a) and applies them to its characteristics like any other).
// One that enters as a copy until a point has that face only as it would exist: once it has entered, a continuous effect gives it the values until then (611.2a),
// over the face of the lasting copy it entered as too, if any ([model.EntersAsCopy].Lasting).
// What isn't copiable values isn't copied: counters, status, what is attached to it, the effects of other layers, a bestowed permanent's being an Aura (707.2, 702.103b).
//
// TODO(#125, 707.2c, 613.8a): a copy effect that a static ability generates, whose copiable values are determined as it starts to apply, and may depend on another effect of layer 1.

// copying is what working out the copiable values a permanent entering as a copy acquires asks (707.5).
type copying interface {
	Characteristics(id model.ObjectID) layers.Characteristics // of the permanent or card copied
}

// CopiedFace returns the copiable values a permanent entering as a copy acquires (707.5), which the player it enters under the control of chose before it entered
// (614.12a, [model.MayEnterAsCopy]): those of the permanent or card copied, with the exception the effect makes.
func CopiedFace(g copying, as *model.EntersAsCopy) *cardtext.Face {
	return cardtext.NewFace(layers.Copied(g.Characteristics(as.Of), as.Except))
}
