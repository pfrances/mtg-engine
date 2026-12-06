package model

import "slices"

// The trigger conditions named after a wording, each of which says where the object its filter is of is (109.2).

// stepWording is how the rules name the step in a trigger condition (500.1, 513): "end step", "precombat main phase".
func stepWording(s Step) string {
	switch s {
	case StepUntap:
		return "untap step"
	case StepUpkeep:
		return "upkeep step"
	case StepDraw:
		return "draw step"
	case StepPrecombatMain:
		return "precombat main phase"
	case StepBeginningOfCombat:
		return "beginning of combat step"
	case StepDeclareAttackers:
		return "declare attackers step"
	case StepDeclareBlockers:
		return "declare blockers step"
	case StepCombatDamage:
		return "combat damage step"
	case StepEndOfCombat:
		return "end of combat step"
	case StepPostcombatMain:
		return "postcombat main phase"
	case StepEnd:
		return "end step"
	case StepCleanup:
		return "cleanup step"
	default:
		return s.String()
	}
}

// BeginningOfYour is "at the beginning of your [step]" (603.2b).
func BeginningOfYour(step Step) TriggerCondition[StepBegan] {
	return Each(func(v View, e StepBegan) bool { return e.Step == step && e.Active == v.You() }).Described("at the beginning of your " + stepWording(step))
}

// BeginningOfThe is "at the beginning of the [step]" (603.2b): of every such step, whoever's turn it is, as "at the beginning of the end step".
func BeginningOfThe(step Step) TriggerCondition[StepBegan] {
	return Each(func(_ View, e StepBegan) bool { return e.Step == step }).Described("at the beginning of the " + stepWording(step))
}

// Enters is "whenever [a permanent] enters" (603.6a).
func Enters(f ObjectFilter) TriggerCondition[EnteredZone] {
	return Each(func(v View, e EnteredZone) bool { return e.To == ZoneBattlefield && f.Matches(v, v.Object(e.Object)) }).Described("whenever a permanent enters")
}

// Dies is "whenever [a permanent] dies" (700.4).
func Dies(f ObjectFilter) TriggerCondition[LeftZone] {
	return Each(func(v View, e LeftZone) bool { return e.Dies() && f.Matches(v, v.Object(e.Object)) }).Described("whenever a permanent dies")
}

// LeavesTheBattlefield is "whenever [a permanent] leaves the battlefield" (603.6c), which looks back at it as it was there (603.10a).
func LeavesTheBattlefield(f ObjectFilter) TriggerCondition[LeftZone] {
	return Each(func(v View, e LeftZone) bool { return e.From == ZoneBattlefield && f.Matches(v, v.Object(e.Object)) }).Described("whenever a permanent leaves the battlefield")
}

// TransformsInto is "whenever [a permanent] transforms into a permanent with a quality" (701.27f): the ability triggers if the permanent transforms and matches the filter
// immediately after it does so.
func TransformsInto(f ObjectFilter) TriggerCondition[Transformed] {
	return Each(func(v View, e Transformed) bool { return f.Matches(v, v.Object(e.Object)) }).Described("whenever a permanent transforms")
}

// Attacks is "whenever [a creature] attacks" (508.3a).
func Attacks(f ObjectFilter) TriggerCondition[AttackerDeclared] {
	return Each(func(v View, e AttackerDeclared) bool { return f.Matches(v, v.Object(e.Attacker)) }).Described("whenever a creature attacks")
}

// PlayerAttacked is a player attacking another (508.3e).
type PlayerAttacked struct{ Attacking, Attacked PlayerID }

// APlayerAttacksOneOfYourOpponents is "whenever a player attacks one of your opponents", once for each opponent they attack (508.3e),
// and not for a planeswalker or battle.
func APlayerAttacksOneOfYourOpponents() TriggerCondition[PlayerAttacked] {
	return OncePer(func(v View, e AttackerDeclared) (PlayerAttacked, bool) {
		attacked, ok := e.Attacked.Player()
		return PlayerAttacked{e.Player, attacked}, ok && slices.Contains(v.Opponents(), attacked)
	}).Described("whenever a player attacks one of your opponents")
}

// APlayerAttacks is "whenever a player attacks", once for all the creatures they attack with (508.3d): the group has the attacking player, and what each creature attacks.
func APlayerAttacks() TriggerCondition[Group[PlayerID, Recipient]] {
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
func DealsCombatDamageToAPlayer(f ObjectFilter) TriggerCondition[PlayerDamaged] {
	return EachThat(func(v View, e DamageDealt) (PlayerDamaged, bool) {
		p, ok := e.To.Player()
		return PlayerDamaged{e.Source, p, e.Amount}, ok && e.Combat && f.Matches(v, v.Object(e.Source))
	}).Described("whenever a creature deals combat damage to a player")
}

// OneOrMoreDealCombatDamageToPlayers is "whenever one or more [creatures] deal combat damage to one or more players" (603.2c):
// once for all the combat damage dealt at the same time by the creatures the filter matches, which the description names: "creatures you control".
func OneOrMoreDealCombatDamageToPlayers(creatures string, f ObjectFilter) TriggerCondition[struct{}] {
	return OncePer(func(v View, e DamageDealt) (struct{}, bool) {
		_, toPlayer := e.To.Player()
		return struct{}{}, e.Combat && toPlayer && f.Matches(v, v.Object(e.Source))
	}).Described("whenever one or more " + creatures + " deal combat damage to one or more players")
}

// BecomesTargetOfASpell is "whenever [a permanent] becomes the target of a spell" (115.1, 112.1).
func BecomesTargetOfASpell(f ObjectFilter) TriggerCondition[BecameTarget] {
	return Each(func(v View, e BecameTarget) bool {
		target := v.Object(e.Object)
		return target.Kind == ObjectKindPermanent && f.Matches(v, target) && v.Object(e.Of).Kind == ObjectKindSpell
	}).Described("whenever a permanent becomes the target of a spell")
}

// YouCast is "whenever you cast [a spell]" (601.2i).
func YouCast(f ObjectFilter) TriggerCondition[SpellCast] {
	return Each(func(v View, e SpellCast) bool {
		spell := v.Object(e.Spell)
		return spell.Controller == v.You() && f.Matches(v, spell)
	}).Described("whenever you cast a spell")
}

// ThisIsCast is "when you cast this spell", which can trigger only from the stack (113.6k).
func ThisIsCast() TriggerCondition[SpellCast] {
	return Each(func(v View, e SpellCast) bool { return e.Spell == v.Source() }).TriggeringFrom(ZoneStack).Described("when you cast this spell")
}

// YouProliferate is "whenever you proliferate" (701.34a).
func YouProliferate() TriggerCondition[Proliferated] {
	return Each(func(v View, e Proliferated) bool { return e.Player == v.You() }).Described("whenever you proliferate")
}
