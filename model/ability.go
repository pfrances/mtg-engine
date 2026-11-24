package model

// Resolver is what the engine has resolve: a spell's instructions, or an ability's effect (608.2c). What surrounds them is the engine's:
// checking the targets first (608.2b), putting the spell into a graveyard or removing the ability from the stack last (608.2n).
// Resolve keeps no state of its own and is deterministic, as every game shares it: the choices it has players make go through ctx.
type Resolver interface {
	Resolve(ctx Ctx)
}

// SpellAbility is the spell ability of an instant or sorcery (113.3a) as a card writes it: a type that embeds [Spell] and has the instructions followed as it resolves.
type SpellAbility interface {
	Resolver
	// Targets returns what it targets, one spec for each instance of the word "target" in its text, in order (115.1).
	Targets() []TargetSpec

	spell()
}

// Spell is embedded by a spell ability. It targets nothing.
type Spell struct{}

// Targets returns none: the text doesn't have the word "target" (115.1).
func (Spell) Targets() []TargetSpec { return nil }

func (Spell) spell() {}

var _ interface{ spell() } = Spell{} // which every [SpellAbility] has from it
