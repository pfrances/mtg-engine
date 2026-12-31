package model

import (
	"fmt"
	"iter"
	"slices"
)

// AlternativeCostKind is which alternative cost a spell is cast for (118.9, 601.2b): the keyword that gives it, or, for one no keyword names, how 118.9 phrases it.
// It is how the rules refer to the cost later: "if its warp cost was paid", "bestowed". 0 is none: the spell is cast for its mana cost.
type AlternativeCostKind int

const (
	AlternativeCostKindWarp      AlternativeCostKind = iota + 1 // [Warp] (702.185a)
	AlternativeCostKindBestow                                   // [Bestow] (702.103a)
	AlternativeCostKindDisturb                                  // [Disturb] (702.146a)
	AlternativeCostKindMayhem                                   // [Mayhem] (702.187b)
	AlternativeCostKindMadness                                  // [Madness] (702.35a)
	AlternativeCostKindFlashback                                // [Flashback] (702.34a)
	AlternativeCostKindImpending                                // [Impending] (702.176a)
	// AlternativeCostKindWithoutPayingManaCost is "cast [it] without paying its mana cost" (118.9): {0}, to which additional costs and increases apply (601.2f).
	// Omniscience, cascade, discover.
	AlternativeCostKindWithoutPayingManaCost
	// AlternativeCostKindFromAnotherEffect is a cost another effect applies to the spell rather than its mana cost, other than casting it without paying its mana cost,
	// which no keyword names (118.9: "applied to it from another effect"). The rules tell it apart only by the effect that applies it, as the engine does by the
	// permission ([CastPermission]): Bolas's Citadel's life. A cost listed in a card's own text that no keyword names is
	// [AlternativeCostKindRatherThanPayingManaCost], so the catalog refuses one of this kind among a card's [CopiableValues].AlternativeCosts, but not as the Instead
	// of a permission of its own, which it can't tell from an effect's.
	AlternativeCostKindFromAnotherEffect
	// AlternativeCostKindRatherThanPayingManaCost is "You may [pay a cost] rather than pay this spell's mana cost" (118.9), a cost of the card's own text that no keyword names:
	// [RatherThanPayingManaCost].
	AlternativeCostKindRatherThanPayingManaCost
	// AlternativeCostKindMorph is {3} to cast the card face down (702.37c), which [CopiableValues.CostsThrough] gives a face with [Morph].
	AlternativeCostKindMorph

	alternativeCostKindLast = AlternativeCostKindMorph // the last member: [alternativeCostKinds] walks up to it
)

// String returns the name the rules give the cost, "none" for the mana cost.
func (k AlternativeCostKind) String() string {
	switch k {
	case 0:
		return "none"
	case AlternativeCostKindWarp:
		return "warp"
	case AlternativeCostKindBestow:
		return "bestow"
	case AlternativeCostKindDisturb:
		return "disturb"
	case AlternativeCostKindMayhem:
		return "mayhem"
	case AlternativeCostKindMadness:
		return "madness"
	case AlternativeCostKindFlashback:
		return "flashback"
	case AlternativeCostKindImpending:
		return "impending"
	case AlternativeCostKindWithoutPayingManaCost:
		return "without paying its mana cost"
	case AlternativeCostKindFromAnotherEffect:
		return "from another effect"
	case AlternativeCostKindRatherThanPayingManaCost:
		return "rather than paying its mana cost"
	case AlternativeCostKindMorph:
		return "morph"
	}
	return fmt.Sprintf("AlternativeCostKind(%d)", k)
}

// keyword reports whether a keyword gives the cost (702), which is what "using its [keyword] ability" can name in the rules' words.
func (k AlternativeCostKind) keyword() bool {
	switch k {
	case AlternativeCostKindWarp, AlternativeCostKindBestow, AlternativeCostKindDisturb, AlternativeCostKindMayhem, AlternativeCostKindMadness, AlternativeCostKindFlashback,
		AlternativeCostKindImpending, AlternativeCostKindMorph:
		return true
	case AlternativeCostKindWithoutPayingManaCost, AlternativeCostKindFromAnotherEffect, AlternativeCostKindRatherThanPayingManaCost:
	}
	return false
}

// usable reports whether the engine can cast a spell "using" the cost: warp and bestow, whose cost is all their ability does as the spell is cast.
// Disturb isn't: its ability also casts the card transformed (702.146a, 712.8d), which [CastPermission.checkCost] says is the engine's limit.
// Nor is mayhem: its ability also asks that the card was discarded this turn (702.187b). Nor madness, whose cost only its triggered ability lets a card be cast for (702.35a).
// Nor flashback: its ability also asks that the spell is an instant or sorcery (702.34a). Nor morph, which no permission names.
func (k AlternativeCostKind) usable() bool {
	switch k {
	case AlternativeCostKindWarp, AlternativeCostKindBestow:
		return true
	case AlternativeCostKindDisturb, AlternativeCostKindMayhem, AlternativeCostKindMadness, AlternativeCostKindFlashback, AlternativeCostKindImpending, AlternativeCostKindWithoutPayingManaCost,
		AlternativeCostKindFromAnotherEffect, AlternativeCostKindRatherThanPayingManaCost, AlternativeCostKindMorph:
	}
	return false
}

// alternativeCostKinds returns every kind of alternative cost, from the first to the last.
func alternativeCostKinds() iter.Seq[AlternativeCostKind] {
	return func(yield func(AlternativeCostKind) bool) {
		for k := AlternativeCostKindWarp; k <= alternativeCostKindLast; k++ {
			if !yield(k) {
				return
			}
		}
	}
}

// AlternativeCost is a cost a spell may be cast for rather than its mana cost (118.9): one listed in a card's text, which a face has ([CopiableValues].AlternativeCosts),
// or the one a permission applies ([CastPermission].Instead). Only the constructor of its mechanic makes one, so its kind, its cost,
// what the spell becomes and the replacement effects it comes with go together.
// The zero AlternativeCost is none: it is the Instead of a permission that applies no cost, and the mana cost among [CopiableValues.CostsThrough]'s,
// and never an entry of AlternativeCosts.
type AlternativeCost struct {
	kind     AlternativeCostKind
	of       func(spell Object) Cost
	becomes  []Mod
	replaces []Replacement[ProposedZoneChange]
	onlyIf   func(v View) bool // nil for a cost its caster may always choose
}

// If returns the cost that may be chosen only if the condition holds as the spell is cast (601.2b, 601.2e): "If you control a commander, you may cast this spell
// without paying its mana cost". The condition sees the game as the card to be cast and the player who would cast it do. It is for a face's own
// [CopiableValues].AlternativeCosts: [CastRules.Check] refuses it on the cost a permission applies.
func (a AlternativeCost) If(condition func(v View) bool) AlternativeCost {
	a.onlyIf = condition
	return a
}

// Allowed reports whether the cost may be chosen as the view's "you" cast its source: the condition [AlternativeCost.If] gave holds, if it has one.
// The view is built only for a cost with a condition.
func (a AlternativeCost) Allowed(view func() View) bool { return a.onlyIf == nil || a.onlyIf(view()) }

// Kind returns which alternative cost it is; 0 for none.
func (a AlternativeCost) Kind() AlternativeCostKind { return a.kind }

// Cost returns the cost, given the spell as it would be on the stack (Bolas's Citadel reads its mana value). For none it is the spell's mana cost.
func (a AlternativeCost) Cost(spell Object) Cost {
	if a.of == nil {
		return Cost{Mana: spell.ManaCost}
	}
	return a.of(spell)
}

// constant returns the cost if it is the same for every spell, as a keyword's is, and ok false for none and for one another effect computes ([CostFromAnotherEffect]).
func (a AlternativeCost) constant() (cost Cost, ok bool) {
	if a.of == nil || a.kind == AlternativeCostKindFromAnotherEffect {
		return Cost{}, false
	}
	return a.of(Object{}), true
}

// Becomes returns what the spell cast for it becomes as it is put on the stack (601.2a, 611.2f, 702.103b): the modifications of an effect the rules apply to it alone,
// which lasts as long as the rule says, and the permanent the spell becomes keeps (400.7a); nil for none. Each has a [Fixed] value, if it has one.
func (a AlternativeCost) Becomes() []Mod { return slices.Clone(a.becomes) }

// Replaces returns the replacement effects the spell it is paid for comes with, which apply to it for as long as it is that object (614.1a, 702.34a); nil for none.
func (a AlternativeCost) Replaces() []Replacement[ProposedZoneChange] {
	return slices.Clone(a.replaces)
}

// alternative returns the alternative cost of the kind that is the same cost for every spell: the mechanics' helper.
func alternative(kind AlternativeCostKind, cost Cost) AlternativeCost {
	return AlternativeCost{kind: kind, of: func(Object) Cost { return cost }}
}

// WithoutPayingManaCost returns "cast [it] without paying its mana cost" (118.9, 601.2f): {0}, to which additional costs and cost increases still apply.
// Omniscience gives it, and a resolving spell or ability that has a card cast ([Ctx.MayCastWithoutPaying]): cascade, discover.
func WithoutPayingManaCost() AlternativeCost {
	return alternative(AlternativeCostKindWithoutPayingManaCost, Cost{})
}

// CostFromAnotherEffect returns a cost another effect applies to the spell rather than its mana cost, other than casting it without paying its mana cost (118.9):
// Bolas's Citadel's "pay life equal to its mana value rather than pay its mana cost". It is the cost for the spell as it would be on the stack.
func CostFromAnotherEffect(of func(spell Object) Cost) AlternativeCost {
	return AlternativeCost{kind: AlternativeCostKindFromAnotherEffect, of: of}
}

// RatherThanPayingManaCost returns "You may [pay the cost] rather than pay this spell's mana cost" (118.9), an alternative cost a card's own text lists
// ([CopiableValues].AlternativeCosts), which its caster may pay wherever they may cast it for its mana cost.
func RatherThanPayingManaCost(cost Cost) AlternativeCost {
	return alternative(AlternativeCostKindRatherThanPayingManaCost, cost)
}

// Warp returns "Warp [cost]" (702.185a): "You may cast this card from your hand by paying [cost] rather than its mana cost", a permission of the card's own,
// whose cost another permission can name ("using its warp ability"); the engine exiles the permanent at the next end step.
func Warp(cost Cost) CastPermission {
	return CastPermission{From: ZoneHand, Spells: AnySpell, Instead: alternative(AlternativeCostKindWarp, cost)}
}

// Mayhem returns "Mayhem [cost]" (702.187b): "As long as you discarded this card this turn, you may cast it from your graveyard by paying [cost] rather than paying its
// mana cost", a permission of the card's own.
func Mayhem(cost Cost) CastPermission {
	return CastPermission{From: ZoneGraveyard, Spells: discardedThisTurn, Instead: alternative(AlternativeCostKindMayhem, cost)}
}

// discardedThisTurn is the filter of a card its owner discarded this turn, for a permission of its own (702.187b).
func discardedThisTurn(_ View, c Casting) bool { return c.Spell.DiscardedTurn == c.Turn }

// CastUsing returns "You may cast this card from [zone] using its [keyword] ability": a permission of the card's own, for the cost of that keyword of the face cast.
func CastUsing(from Zone, k AlternativeCostKind) CastPermission {
	return CastPermission{From: from, Spells: AnySpell, Using: k}
}

// bestowedTypeLine returns what a spell cast bestowed becomes, besides gaining enchant creature: an Aura enchantment (702.103b).
// [Bestow]'s becomes and the bestow sample ([sampleCastings]) read it.
func bestowedTypeLine() TypeLine {
	return TypeLine{Types: NewTypeSet(CardTypeEnchantment), Subtypes: ListOf(SubtypeAura)}
}

// CostsThrough returns the costs the permission lets a spell with these values be cast for (118.9, 601.2b):
//   - the one it applies, if it applies one ([CastPermission].Instead);
//   - the one of the kind it uses, if this face has it ("using its warp ability"), and none if the face hasn't;
//   - otherwise the mana cost, which is the zero [AlternativeCost], the face's own costs and, for a face with morph, {3} to cast it face down (702.37a).
//
// Only this face's costs count, never another object's (Bolas's Citadel's) nor another face's (712.8c, 716.3a): the engine passes the values of the form cast.
func (v *CopiableValues) CostsThrough(p CastPermission) []AlternativeCost {
	if p.Instead.kind != 0 {
		return []AlternativeCost{p.Instead}
	}
	if p.Using != 0 {
		if a, ok := v.costUsing(p.Using); ok {
			return []AlternativeCost{a}
		}
		return nil
	}
	costs := append([]AlternativeCost{{}}, v.AlternativeCosts...)
	if v.hasMorph() {
		costs = append(costs, alternative(AlternativeCostKindMorph, Cost{Mana: ManaCost{Generic: 3}}))
	}
	return costs
}

// hasMorph reports whether the face has morph (702.37a).
func (v *CopiableValues) hasMorph() bool {
	return slices.ContainsFunc(v.Abilities, func(a Ability) bool {
		k, ok := a.(ParameterizedKeyword)
		return ok && k.Keyword == KeywordMorph
	})
}

// costUsing returns the alternative cost of the kind that the face has (bestow) or that a permission of its own applies (warp) (118.9).
func (v *CopiableValues) costUsing(k AlternativeCostKind) (a AlternativeCost, ok bool) {
	for _, p := range v.Own.Permissions {
		if p.Instead.kind == k {
			return p.Instead, true
		}
	}
	for _, a := range v.AlternativeCosts {
		if a.kind == k {
			return a, true
		}
	}
	return AlternativeCost{}, false
}
