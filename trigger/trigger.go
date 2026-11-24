// Package trigger holds the trigger conditions several cards have (603.1), named after their wording. Each says where the object its filter is of is (109.2).
// It is written against what the engine exports, as a card is: the engine doesn't know it, and a card may write a trigger condition of its own as well.
package trigger

import (
	"slices"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// BeginningOfYour is "at the beginning of your [step]" (603.2b).
func BeginningOfYour(step model.Step) engine.TriggerCondition[model.StepBegan] {
	return engine.Each(func(v engine.View, e model.StepBegan) bool { return e.Step == step && e.Active == v.You() }).Described("at the beginning of your " + step.String())
}

// Enters is "whenever [a permanent] enters" (603.6a).
func Enters(f engine.ObjectFilter) engine.TriggerCondition[model.EnteredZone] {
	return engine.Each(func(v engine.View, e model.EnteredZone) bool {
		return e.To == model.ZoneBattlefield && f.Matches(v, v.Object(e.Object))
	}).Described("whenever a permanent enters")
}

// Dies is "whenever [a permanent] dies" (700.4).
func Dies(f engine.ObjectFilter) engine.TriggerCondition[model.LeftZone] {
	return engine.Each(func(v engine.View, e model.LeftZone) bool { return e.Dies() && f.Matches(v, v.Object(e.Object)) }).Described("whenever a permanent dies")
}

// Attacks is "whenever [a creature] attacks" (508.3a).
func Attacks(f engine.ObjectFilter) engine.TriggerCondition[model.AttackerDeclared] {
	return engine.Each(func(v engine.View, e model.AttackerDeclared) bool { return f.Matches(v, v.Object(e.Attacker)) }).Described("whenever a creature attacks")
}

// PlayerAttacked is a player attacking another (508.3e).
type PlayerAttacked struct{ Attacking, Attacked model.PlayerID }

// APlayerAttacksOneOfYourOpponents is "whenever a player attacks one of your opponents", once for each opponent they attack (508.3e),
// and not for a planeswalker or battle.
func APlayerAttacksOneOfYourOpponents() engine.TriggerCondition[PlayerAttacked] {
	return engine.OncePer(func(v engine.View, e model.AttackerDeclared) (PlayerAttacked, bool) {
		attacked, ok := e.Attacked.Player()
		return PlayerAttacked{e.Player, attacked}, ok && slices.Contains(v.Opponents(), attacked)
	}).Described("whenever a player attacks one of your opponents")
}

// APlayerAttacks is "whenever a player attacks", once for all the creatures they attack with (508.3d): the group has the attacking player, and what each creature attacks.
func APlayerAttacks() engine.TriggerCondition[engine.Group[model.PlayerID, model.Recipient]] {
	return engine.InGroups(func(_ engine.View, e model.AttackerDeclared) (attacking model.PlayerID, attacked model.Recipient, ok bool) {
		return e.Player, e.Attacked, true
	}).Described("whenever a player attacks")
}

// PlayerDamaged is damage dealt to a player (120.1).
type PlayerDamaged struct {
	Source model.ObjectID
	Player model.PlayerID
	Amount int
}

// DealsCombatDamageToAPlayer is "whenever [a creature] deals combat damage to a player" (510.2).
func DealsCombatDamageToAPlayer(f engine.ObjectFilter) engine.TriggerCondition[PlayerDamaged] {
	return engine.EachThat(func(v engine.View, e model.DamageDealt) (PlayerDamaged, bool) {
		p, ok := e.To.Player()
		return PlayerDamaged{e.Source, p, e.Amount}, ok && e.Combat && f.Matches(v, v.Object(e.Source))
	}).Described("whenever a creature deals combat damage to a player")
}

// BecomesTargetOfASpell is "whenever [a permanent] becomes the target of a spell" (115.1, 112.1).
func BecomesTargetOfASpell(f engine.ObjectFilter) engine.TriggerCondition[model.BecameTarget] {
	return engine.Each(func(v engine.View, e model.BecameTarget) bool {
		target := v.Object(e.Object)
		return target.Kind == model.ObjectKindPermanent && f.Matches(v, target) && v.Object(e.Of).Kind == model.ObjectKindSpell
	}).Described("whenever a permanent becomes the target of a spell")
}

// YouCast is "whenever you cast [a spell]" (601.2i).
func YouCast(f engine.ObjectFilter) engine.TriggerCondition[model.SpellCast] {
	return engine.Each(func(v engine.View, e model.SpellCast) bool {
		spell := v.Object(e.Spell)
		return spell.Controller == v.You() && f.Matches(v, spell)
	}).Described("whenever you cast a spell")
}

// ThisIsCast is "when you cast this spell", which can trigger only from the stack (113.6k).
func ThisIsCast() engine.TriggerCondition[model.SpellCast] {
	return engine.Each(func(v engine.View, e model.SpellCast) bool { return e.Spell == v.Source() }).TriggeringFrom(model.ZoneStack).Described("when you cast this spell")
}

// YouProliferate is "whenever you proliferate" (701.34a).
func YouProliferate() engine.TriggerCondition[model.Proliferated] {
	return engine.Each(func(v engine.View, e model.Proliferated) bool { return e.Player == v.You() }).Described("whenever you proliferate")
}
