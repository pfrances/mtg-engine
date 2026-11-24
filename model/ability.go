package model

import "slices"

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

var _ Resolver = SpellAbility{}

// NewSpellAbility returns the spell ability with the instructions, which targets nothing.
func NewSpellAbility(instructions func(Ctx)) SpellAbility {
	return SpellAbility{instructions: instructions}
}

// Targeting returns the ability with the targets, one for each instance of the word "target" in its text, in order (115.1).
func (a SpellAbility) Targeting(targets ...TargetSpec) SpellAbility {
	a.targets = cloneTargets(targets)
	return a
}

// Targets returns what it targets, one spec for each instance of the word "target" in its text, in order (115.1).
func (a SpellAbility) Targets() []TargetSpec { return cloneTargets(a.targets) }

func (a SpellAbility) Resolve(ctx Ctx) { a.instructions(ctx) }

func cloneTargets(specs []TargetSpec) []TargetSpec {
	specs = slices.Clone(specs)
	for i := range specs {
		specs[i].Filter.Subtypes = slices.Clone(specs[i].Filter.Subtypes)
	}
	return specs
}
