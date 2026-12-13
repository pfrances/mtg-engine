package engine

import (
	"iter"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// staticsIn returns the static abilities an object with the characteristics has that function in the zone (113.6, 604.2).
func staticsIn(c *characteristics, z zone) iter.Seq2[*cardtext.Held, *cardtext.StaticDef] {
	return func(yield func(*cardtext.Held, *cardtext.StaticDef) bool) {
		for i := range c.abilities {
			h := &c.abilities[i]
			if s, ok := h.Def.(*cardtext.StaticDef); ok && s.Zones.Has(z) && !yield(h, s) {
				return
			}
		}
	}
}

// staticInForce is a static ability in force (604.2) and the permanent that has it, whose controller its "you" is (109.5), granted or not (113.7).
type staticInForce struct {
	holder ObjectID
	key    cardtext.AbilityKey
	s      *cardtext.StaticDef
}

// permanentInForce is a permanent on the battlefield with the abilities and the keyword abilities it has once the layers are applied (613.1f).
type permanentInForce struct {
	id        ObjectID
	abilities []cardtext.Held
	keywords  model.KeywordSet
}

// permanentsInForce returns the permanents on the battlefield in the order they entered, each with what it has once the layers are applied: the one walk over them that what has
// abilities in force reads, the static abilities and the keyword abilities alike (604.2, 113.3d). The characteristics are the table's rows while a permanent has a static ability that applies
// in a layer or an effect adds or removes abilities (see [layerState.Characteristics]), and are each read alone otherwise.
func (g *Game) permanentsInForce() iter.Seq[permanentInForce] {
	return func(yield func(permanentInForce) bool) {
		if sum := g.layers.Summary((*layerInput)(g)); sum.layered.Has(zoneBattlefield) || sum.abilities {
			for _, r := range g.layers.BattlefieldLayers((*layerInput)(g)) {
				if !yield(permanentInForce{id: r.id, abilities: r.c.abilities, keywords: r.c.keywords}) {
					return
				}
			}
			return
		}
		for _, id := range g.objects.battlefield {
			c := g.characteristics(id)
			if !yield(permanentInForce{id: id, abilities: c.abilities, keywords: c.keywords}) {
				return
			}
		}
	}
}

// staticsInForce returns the static abilities of the permanents on the battlefield that have them once the layers are applied (604.2, 613.1f), in the order the permanents entered,
// each with the permanent that has it: a copy's are what it copied (707.2).
func (g *Game) staticsInForce() iter.Seq[staticInForce] {
	return func(yield func(staticInForce) bool) {
		for p := range g.permanentsInForce() {
			for i := range p.abilities {
				h := &p.abilities[i]
				if s, ok := h.Def.(*cardtext.StaticDef); ok && s.Zones.Has(zoneBattlefield) && !yield(staticInForce{holder: p.id, key: h.Key, s: s}) {
					return
				}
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
