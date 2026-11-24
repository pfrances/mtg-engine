package model

import (
	"errors"
	"reflect"
	"slices"
)

// The trigger conditions named after a wording, which a triggered ability embeds, each of which says where the object its filter is of is (109.2).
// Their type parameter is a type without fields, as it is never given a value.

// Filter is what a text says of an object, as a type: "another nontoken creature you control".
type Filter interface {
	Filter() ObjectFilter
}

// wording is the trigger condition the function makes of what the type parameter of a wording says, or why that type can't say it.
func wording[P, T any](condition func(P) TriggerCondition[T]) TriggerCondition[T] {
	if t := reflect.TypeFor[P](); t.Size() != 0 {
		return TriggerCondition[T]{err: errors.New("a trigger condition of the type " + t.String() + ", which has a value")}
	}
	var said P
	return condition(said)
}

// BeginningOfYour is "at the beginning of your [step]" (603.2b).
type BeginningOfYour[S interface{ Step() Step }] struct{ Whenever[StepBegan] }

// Condition returns the trigger condition (603.1).
func (BeginningOfYour[S]) Condition() TriggerCondition[StepBegan] {
	return wording(func(s S) TriggerCondition[StepBegan] {
		step := s.Step()
		return Each(func(v View, e StepBegan) bool { return e.Step == step && e.Active == v.You() }).Described("at the beginning of your " + step.String())
	})
}

type (
	// Upkeep is the upkeep step (503), for [BeginningOfYour].
	Upkeep struct{}
	// EndStep is the end step (513), for [BeginningOfYour].
	EndStep struct{}
)

// Step returns the step.
func (Upkeep) Step() Step { return StepUpkeep }

// Step returns the step.
func (EndStep) Step() Step { return StepEnd }

// Enters is "whenever [a permanent] enters" (603.6a).
type Enters[F Filter] struct{ Whenever[EnteredZone] }

// Condition returns the trigger condition (603.1).
func (Enters[F]) Condition() TriggerCondition[EnteredZone] {
	return wording(func(f F) TriggerCondition[EnteredZone] {
		filter := f.Filter()
		return Each(func(v View, e EnteredZone) bool {
			return e.To == ZoneBattlefield && filter.Matches(v, v.Object(e.Object))
		}).Described("whenever a permanent enters")
	})
}

// Dies is "whenever [a permanent] dies" (700.4).
type Dies[F Filter] struct{ Whenever[LeftZone] }

// Condition returns the trigger condition (603.1).
func (Dies[F]) Condition() TriggerCondition[LeftZone] {
	return wording(func(f F) TriggerCondition[LeftZone] {
		filter := f.Filter()
		return Each(func(v View, e LeftZone) bool { return e.Dies() && filter.Matches(v, v.Object(e.Object)) }).Described("whenever a permanent dies")
	})
}

// Attacks is "whenever [a creature] attacks" (508.3a).
type Attacks[F Filter] struct{ Whenever[AttackerDeclared] }

// Condition returns the trigger condition (603.1).
func (Attacks[F]) Condition() TriggerCondition[AttackerDeclared] {
	return wording(func(f F) TriggerCondition[AttackerDeclared] {
		filter := f.Filter()
		return Each(func(v View, e AttackerDeclared) bool { return filter.Matches(v, v.Object(e.Attacker)) }).Described("whenever a creature attacks")
	})
}

// PlayerAttacked is a player attacking another (508.3e).
type PlayerAttacked struct{ Attacking, Attacked PlayerID }

// APlayerAttacksOneOfYourOpponents is "whenever a player attacks one of your opponents", once for each opponent they attack (508.3e),
// and not for a planeswalker or battle.
type APlayerAttacksOneOfYourOpponents struct{ Whenever[PlayerAttacked] }

// Condition returns the trigger condition (603.1).
func (APlayerAttacksOneOfYourOpponents) Condition() TriggerCondition[PlayerAttacked] {
	return OncePer(func(v View, e AttackerDeclared) (PlayerAttacked, bool) {
		attacked, ok := e.Attacked.Player()
		return PlayerAttacked{e.Player, attacked}, ok && slices.Contains(v.Opponents(), attacked)
	}).Described("whenever a player attacks one of your opponents")
}

// APlayerAttacks is "whenever a player attacks", once for all the creatures they attack with (508.3d): the group has the attacking player, and what each creature attacks.
type APlayerAttacks struct {
	Whenever[Group[PlayerID, Recipient]]
}

// Condition returns the trigger condition (603.1).
func (APlayerAttacks) Condition() TriggerCondition[Group[PlayerID, Recipient]] {
	return InGroups(func(_ View, e AttackerDeclared) (attacking PlayerID, attacked Recipient, ok bool) {
		return e.Player, e.Attacked, true
	}).Described("whenever a player attacks")
}

// PlayerDamaged is damage dealt to a player (120.1).
type PlayerDamaged struct {
	Source ObjectID
	Player PlayerID
	Amount int
}

// DealsCombatDamageToAPlayer is "whenever [a creature] deals combat damage to a player" (510.2).
type DealsCombatDamageToAPlayer[F Filter] struct{ Whenever[PlayerDamaged] }

// Condition returns the trigger condition (603.1).
func (DealsCombatDamageToAPlayer[F]) Condition() TriggerCondition[PlayerDamaged] {
	return wording(func(f F) TriggerCondition[PlayerDamaged] {
		filter := f.Filter()
		return EachThat(func(v View, e DamageDealt) (PlayerDamaged, bool) {
			p, ok := e.To.Player()
			return PlayerDamaged{e.Source, p, e.Amount}, ok && e.Combat && filter.Matches(v, v.Object(e.Source))
		}).Described("whenever a creature deals combat damage to a player")
	})
}

// BecomesTargetOfASpell is "whenever [a permanent] becomes the target of a spell" (115.1, 112.1).
type BecomesTargetOfASpell[F Filter] struct{ Whenever[BecameTarget] }

// Condition returns the trigger condition (603.1).
func (BecomesTargetOfASpell[F]) Condition() TriggerCondition[BecameTarget] {
	return wording(func(f F) TriggerCondition[BecameTarget] {
		filter := f.Filter()
		return Each(func(v View, e BecameTarget) bool {
			target := v.Object(e.Object)
			return target.Kind == ObjectKindPermanent && filter.Matches(v, target) && v.Object(e.Of).Kind == ObjectKindSpell
		}).Described("whenever a permanent becomes the target of a spell")
	})
}

// YouCast is "whenever you cast [a spell]" (601.2i).
type YouCast[F Filter] struct{ Whenever[SpellCast] }

// Condition returns the trigger condition (603.1).
func (YouCast[F]) Condition() TriggerCondition[SpellCast] {
	return wording(func(f F) TriggerCondition[SpellCast] {
		filter := f.Filter()
		return Each(func(v View, e SpellCast) bool {
			spell := v.Object(e.Spell)
			return spell.Controller == v.You() && filter.Matches(v, spell)
		}).Described("whenever you cast a spell")
	})
}

// ThisIsCast is "when you cast this spell", which can trigger only from the stack (113.6k).
type ThisIsCast struct{ Whenever[SpellCast] }

// Condition returns the trigger condition (603.1).
func (ThisIsCast) Condition() TriggerCondition[SpellCast] {
	return Each(func(v View, e SpellCast) bool { return e.Spell == v.Source() }).TriggeringFrom(ZoneStack).Described("when you cast this spell")
}

// YouProliferate is "whenever you proliferate" (701.34a).
type YouProliferate struct{ Whenever[Proliferated] }

// Condition returns the trigger condition (603.1).
func (YouProliferate) Condition() TriggerCondition[Proliferated] {
	return Each(func(v View, e Proliferated) bool { return e.Player == v.You() }).Described("whenever you proliferate")
}
