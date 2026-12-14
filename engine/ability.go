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
		for _, id := range g.objects.battlefield {
			c := g.characteristics(id)
			if !yield(permanentInForce{id: id, abilities: c.Abilities, keywords: c.Keywords}) {
				return
			}
		}
	}
}

// onStack is what an ability on the stack is (113.1c), or what a spell targets as it is cast and resolves: what is chosen of it as it is put on the stack, and what it does
// as it resolves (608.2). An activated, triggered or spell ability is one, as are an Aura spell's enchant ability ([enchantTargets]) and [noAbility].
type onStack interface {
	// Announcement returns what is chosen of it as it is put on the stack (601.2b-c, 603.3c-d), the triggering being the time it triggered, for a triggered ability.
	Announcement(t *model.Triggering) model.Announcement
	// Effect returns what it does as it resolves; nil for what does nothing the engine doesn't do itself, or for a triggered ability, whose triggering has its effect.
	Effect() *model.Effect
}

// noAbility is what a triggered ability that isn't an ability of its source is on the stack, a reflexive (603.12) or a delayed (603.7) one, whose triggering is all of it;
// and what a spell without a spell ability or an enchant ability targets as it is cast: nothing.
type noAbility struct{}

func (noAbility) Announcement(t *model.Triggering) model.Announcement {
	if t != nil {
		return t.Effect().Announcement()
	}
	return model.NotModal()
}

func (noAbility) Effect() *model.Effect { return nil }
