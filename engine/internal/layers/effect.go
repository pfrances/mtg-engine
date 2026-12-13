package layers

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Effect is the part of a resolution's continuous effect that the layers read (613.1).
type Effect struct {
	ID        cardtext.EffectID
	Timestamp cardtext.Timestamp // its timestamp (613.7b)
	Source    model.ObjectID
	// You is the player its text calls "you" (109.5): the controller of what created it.
	You model.PlayerID
	// Objects is its scope: the objects whose characteristics or control it modifies, determined as it began (611.2c): an object that enters the battlefield later isn't one,
	// and an object that leaves becomes a new object (400.7), which isn't one either.
	Objects []model.ObjectID
	// Parts are its modifications of the characteristics and control of those objects, with a part in each layer some are in (613.6): the one effect, with one timestamp.
	Parts cardtext.Parts
}

// layeredEffect is a continuous effect that applies to a table: one a resolution generated, one a static ability of the permanent on a row of the table does,
// what its cast made the object on a row, or a counter on it. It has a part in each layer some of its modifications are in (613.6).
type layeredEffect struct {
	stamp  Stamp
	parts  *cardtext.Parts
	source int // the row of the object whose static ability it is, or that its cast made what it is; -1 for a resolution's
	// you is the player the effect's text calls "you" (109.5): a resolution's controller; unset for another effect, which [layeredEffect.appliedBy] reads from its row instead.
	// A static ability's is its object's controller as the layers have made it so far.
	you model.PlayerID
	// key is the static ability's, which its object has while it has the ability (604.2); effect is the resolution's effect it is, 0 for another.
	key     cardtext.AbilityKey
	effect  cardtext.EffectID
	objects func(v model.View, o model.Object) bool // what a static ability's text indicates (611.3a); nil for one that has started
	// started reports whether the effect has started to apply, in the first layer it has a part in. From then on it applies to the same objects,
	// affected, even once its source has lost its abilities (613.6), and exists, as it was then, which a static ability's does while its permanent has it (604.2).
	started  bool
	exists   bool
	affected []bool // by row of the table
	// seen is what [Layers.reachOn] found of the table as it is, until a part applies to it, once looked reports it did.
	seen   reach
	looked bool
}

// insertByStamp returns the pending effects with the effect at index added among them, after those whose stamps aren't later than its own (613.7).
func insertByStamp(effects []layeredEffect, pending []int, added int) []int {
	at := len(pending)
	for at > 0 && effects[pending[at-1]].stamp.Compare(effects[added].stamp) > 0 {
		at--
	}
	return slices.Insert(pending, at, added)
}

// canDepend reports whether the effect may depend on another one in the layer: one that has started doesn't, which applies to
// the same objects and exists as it did (613.6), unless what it does in the layer reads the game (613.8a), as the power and toughness a static ability sets
// with a [model.Dynamic] value, in 7a or 7b.
func (e *layeredEffect) canDepend(l cardtext.Layer) bool {
	return !e.started || e.exists && e.parts.Reads.Has(l)
}

// reach is whether an effect exists and, by row of the table, the objects it applies to.
type reach struct {
	exists   bool
	affected []bool
}

// appliedBy returns the effect as what applies a modification: what grants an ability (607.5, 613.7a), the resolution's effect, or the object of the table whose static ability it is,
// which grants it to the objects it applies to (113.7), with the effect's timestamp; and who is "you" (109.5): a resolution's controller, or for a static ability its object's
// controller as the layers have made it so far (613.1b).
func (e *layeredEffect) appliedBy(table []Row) appliedBy {
	if e.effect != 0 || e.source < 0 {
		return appliedBy{key: cardtext.AbilityKey{Effect: e.effect}, at: e.stamp.at, you: e.you}
	}
	return appliedBy{key: cardtext.AbilityKey{Grantor: table[e.source].ID, Part: e.key.Part}, at: e.stamp.at, you: table[e.source].State.Controller}
}

// applyEffect applies the resolution's effect's parts in the layer to the rows of the table it affects, in the order given (613.6). None reads the game: they are fixed (611.2d).
func applyEffect(e *Effect, l cardtext.Layer, table []Row) {
	for _, m := range e.Parts.Mods {
		if m.Layer() != l {
			continue
		}
		for i := range table {
			if slices.Contains(e.Objects, table[i].ID) {
				applyMod(m, &table[i].State, table[i].Characteristics, appliedBy{key: cardtext.AbilityKey{Effect: e.ID}, at: e.Timestamp, you: e.You})
			}
		}
	}
}

// countTrue returns how many of the flags are set.
func countTrue(flags []bool) int {
	n := 0
	for _, f := range flags {
		if f {
			n++
		}
	}
	return n
}

// becoming returns the effect what its cast made the spell or permanent on the row of the table ([ObjectState].Becomes), from the time it was put onto
// the stack, as it is, until it ends: bestow's Aura (702.103b). It affects that row only, so it has started, as a resolution's. The card's alternative cost
// holds the effect, so that its enchant ability is the same filter in every table of the layers.
// A keyword counter's effect is another that affects its object alone ([keywordCounterEffects]).
func becoming(p *cardtext.Parts, at cardtext.Timestamp, row, rows int) layeredEffect {
	affected := make([]bool, rows)
	affected[row] = true
	return layeredEffect{stamp: madeStamp(at), source: row, parts: p, started: true, exists: true, affected: affected}
}

// keywordCounterEffects returns the effects of the keyword counters with the stamps on the object on the row of the table: each kind of counter gives its keyword to the object alone
// in layer 6 (122.1b, 613.1f), with the timestamp of its counters (613.7c). The effects have started, as a resolution's have.
func keywordCounterEffects(stamps []CounterStamp, row, rows int) (effects []layeredEffect) {
	for _, s := range stamps {
		keyword, _ := s.Kind.Keyword()
		p := cardtext.NewParts(cardtext.AddKeywords{Keywords: model.NewKeywordSet(keyword)})
		effects = append(effects, becoming(&p, s.At, row, rows))
	}
	return effects
}
