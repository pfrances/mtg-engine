package model

import (
	"iter"
	"slices"
)

// AbilityCategory is one of the four general categories of abilities (113.3).
type AbilityCategory int

const (
	AbilityCategorySpell     AbilityCategory = iota + 1 // 113.3a
	AbilityCategoryActivated                            // 113.3b
	AbilityCategoryTriggered                            // 113.3c
	AbilityCategoryStatic                               // 113.3d
)

// Ability is an ability (113.1): a [SpellAbility], an [ActivatedAbility] or a [ManaAbility], a [TriggeredAbility], a [StaticAbility], or a keyword ability (702.1), a [Keyword] or a [Toxic],
// which is of one of the four categories as well. A card has no other, which its check says.
type Ability interface {
	Category() AbilityCategory
}

// Abilities are the abilities of an object (109.3), in order. Nothing changes them once built, so that games, their clones and the cards can share them.
// What combat and state-based actions ask of them at each turn, their keywords, is worked out as they are built.
type Abilities struct {
	list     []Ability
	keywords KeywordSet
	toxic    int
}

// AbilitiesOf returns the abilities, in the order printed.
func AbilitiesOf(abilities ...Ability) Abilities { return Abilities{}.Plus(abilities...) }

// Plus returns the abilities with others after them, as an effect adds them (613.1f).
func (a Abilities) Plus(abilities ...Ability) Abilities {
	return a.joined(Abilities{list: abilities, keywords: keywordsOf(abilities), toxic: toxicOf(abilities)})
}

// PlusAll is [Abilities.Plus] for abilities already built.
func (a Abilities) PlusAll(b Abilities) Abilities { return a.joined(b) }

// Without returns the abilities without any instance of the keyword ability (113.10b).
func (a Abilities) Without(k Keyword) Abilities {
	if !a.keywords.Has(k) {
		return a
	}
	list := slices.DeleteFunc(slices.Clone(a.list), func(b Ability) bool { return keywordOf(b) == k })
	return Abilities{list: list, keywords: keywordsOf(list), toxic: toxicOf(list)}
}

// withoutSpell returns the abilities without spell abilities, which a permanent has none of (113.3a).
func (a Abilities) withoutSpell() Abilities {
	a.list = slices.DeleteFunc(slices.Clone(a.list), func(b Ability) bool { _, ok := b.(SpellAbility); return ok })
	return a
}

// Len returns the number of abilities, 0 for an object with none.
func (a Abilities) Len() int { return len(a.list) }

// At returns the ability of the index.
func (a Abilities) At(i int) Ability { return a.list[i] }

// All yields the abilities, in order, with their indexes.
func (a Abilities) All() iter.Seq2[int, Ability] { return slices.All(a.list) }

// Keywords returns the keywords there is an instance of.
func (a Abilities) Keywords() KeywordSet { return a.keywords }

// Has reports whether there is an instance of the keyword ability (702.1d).
func (a Abilities) Has(k Keyword) bool { return a.keywords.Has(k) }

// ToxicValue returns the total toxic value (702.164b).
func (a Abilities) ToxicValue() int { return a.toxic }

func (a Abilities) joined(b Abilities) Abilities {
	list := make([]Ability, 0, len(a.list)+len(b.list))
	list = append(append(list, a.list...), b.list...)
	return Abilities{list: list, keywords: a.keywords | b.keywords, toxic: a.toxic + b.toxic}
}

// Resolver is what the engine has resolve: a spell's instructions, or an ability's effect (608.2c). What surrounds them is the engine's:
// checking the targets first (608.2b), putting the spell into a graveyard or removing the ability from the stack last (608.2n).
// Resolve keeps no state of its own and is deterministic, as every game shares it: the choices it has players make go through ctx.
type Resolver interface {
	Resolve(ctx Ctx)
}

// SpellAbility is the spell ability of an instant or sorcery (113.3a): the instructions followed as it resolves. [NewSpellAbility] builds it;
// its zero value, which has no instructions, isn't one.
type SpellAbility struct {
	instructions func(Ctx)
	targets      []TargetSpec
}

var (
	_ Resolver = SpellAbility{}
	_ Ability  = SpellAbility{}
)

// NewSpellAbility returns the spell ability with the instructions, which targets nothing.
func NewSpellAbility(instructions func(Ctx)) SpellAbility {
	return SpellAbility{instructions: instructions}
}

// Targeting returns the ability with the targets, one for each instance of the word "target" in its text, in order (115.1).
func (a SpellAbility) Targeting(targets ...TargetSpec) SpellAbility {
	a.targets = slices.Clone(targets)
	return a
}

// Targets returns what it targets, one spec for each instance of the word "target" in its text, in order (115.1).
func (a SpellAbility) Targets() []TargetSpec { return slices.Clone(a.targets) }

func (a SpellAbility) Category() AbilityCategory { return AbilityCategorySpell }

func (a SpellAbility) Resolve(ctx Ctx) { a.instructions(ctx) }

// ActivatedAbility is an activated ability (113.3b, 602.1) whose cost is mana alone. [Activated] builds it; its zero value, which has no effect, isn't one.
// TODO(#42): have the other costs (118) and the activation instructions (602.5).
type ActivatedAbility struct {
	cost    ManaCost
	effect  func(Ctx)
	targets []TargetSpec
}

var _ Resolver = ActivatedAbility{}

// Activated returns the activated ability "[cost]: [effect]", which targets nothing.
func Activated(cost ManaCost, effect func(Ctx)) ActivatedAbility {
	return ActivatedAbility{cost: cost, effect: effect}
}

// Targeting returns the ability with the targets, one for each instance of the word "target" in its text, in order (115.1).
func (a ActivatedAbility) Targeting(targets ...TargetSpec) ActivatedAbility {
	a.targets = slices.Clone(targets)
	return a
}

func (a ActivatedAbility) Category() AbilityCategory { return AbilityCategoryActivated }

// Cost returns the mana in its activation cost (602.1a).
func (a ActivatedAbility) Cost() ManaCost { return a.cost }

// Targets returns what it targets, one spec for each instance of the word "target" in its text, in order (115.1).
func (a ActivatedAbility) Targets() []TargetSpec { return slices.Clone(a.targets) }

func (a ActivatedAbility) Resolve(ctx Ctx) { a.effect(ctx) }

// ManaAbility is the activated mana ability (605.1a) "{T}: Add one mana of any color", or, if it has its source sacrificed, "{T}, Sacrifice this: Add one mana of any color".
// TODO(#42): have the others; these two are those an effect of the spike's cards adds.
type ManaAbility struct{ Sacrifice bool }

func (ManaAbility) Category() AbilityCategory { return AbilityCategoryActivated }
