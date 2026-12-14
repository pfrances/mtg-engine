package engine

import (
	"iter"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// permanentInForce is a permanent on the battlefield with the abilities and the keyword abilities it has once the layers are applied (613.1f).
type permanentInForce struct {
	id        ObjectID
	abilities []cardtext.Held
	keywords  model.KeywordSet
}

// permanentsInForce returns the permanents on the battlefield in the order they entered, each with what it has once the layers are applied: the walk the rules in force are read from
// ([Game.rulesEffectsInto]), those of the static abilities and of the keyword abilities alike (604.2, 113.3d); the replacement effects are collected by a walk of their own
// ([replacement.BeforeEvent]). The characteristics are the table's rows while a permanent has a static ability that applies in a layer or an effect adds or removes abilities
// (see [layers.Layers.Characteristics]), and are each read alone otherwise.
func (g *Game) permanentsInForce() iter.Seq[permanentInForce] {
	return func(yield func(permanentInForce) bool) {
		if sum := g.layers.Summary((*layerInput)(g)); sum.Layered.Has(zoneBattlefield) || sum.Abilities {
			for _, r := range g.layers.BattlefieldLayers((*layerInput)(g)) {
				if !yield(permanentInForce{id: r.ID, abilities: r.Characteristics.Abilities, keywords: r.Characteristics.Keywords}) {
					return
				}
			}
			return
		}
		for _, id := range g.objects.Battlefield() {
			c := g.characteristics(id)
			if !yield(permanentInForce{id: id, abilities: c.Abilities, keywords: c.Keywords}) {
				return
			}
		}
	}
}
