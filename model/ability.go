package model

// Resolver is what a spell or ability does as it resolves: its instructions (608.2c). What surrounds them is the engine's:
// checking the targets first (608.2b), putting the spell into a graveyard or removing the ability from the stack last (608.2n).
// Resolve keeps no state of its own and is deterministic, as every game shares it: the choices it has players make go through ctx.
type Resolver interface {
	Resolve(ctx Ctx)
}

// Targeted is what a spell or ability targets.
type Targeted interface {
	// Targets returns one spec for each instance of the word "target" in the text, in order (115.1); nil for none.
	Targets() []TargetSpec
}

// SpellAbility is what an instant or sorcery spell does as it resolves (113.3a).
type SpellAbility interface {
	Targeted
	Resolver
}

// NoTargets is embedded by a spell ability that targets nothing.
type NoTargets struct{}

// Targets returns nil.
func (NoTargets) Targets() []TargetSpec { return nil }

// TriggeredAbility is a triggered ability (113.3c), usually built by embedding [TriggeredDefaults].
type TriggeredAbility interface {
	Targeted
	Resolver

	// FunctionsIn returns the zone its source must be in for it to function (113.6).
	FunctionsIn() Zone
	// Triggers returns the index of each event the ability triggers on (603.2c), in order, among the batch of those its source sees,
	// which all happened at once: an ability with "one or more" in its trigger condition returns only one of those that match.
	Triggers(v View, batch []Event) []int
	// If reports whether the condition of its intervening "if" clause holds (603.4): the engine asks as the event happens and again as the ability resolves.
	If(v View, e Event) bool
}

// TriggeredDefaults is embedded by a triggered ability for what most have in common: it functions on the battlefield (113.6),
// targets nothing and has no intervening "if" clause. It provides neither Triggers nor Resolve, which each ability must.
type TriggeredDefaults struct{ NoTargets }

// FunctionsIn returns the battlefield.
func (TriggeredDefaults) FunctionsIn() Zone { return ZoneBattlefield }

// If returns true.
func (TriggeredDefaults) If(View, Event) bool { return true }
