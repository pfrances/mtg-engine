package model

// The vocabulary trigger conditions are written in, after the rules' own decomposition of a trigger event (603.2, 700.1):
// what or who it happens to, with a quantifier ("a", "one or more", "this"), what happens, and to whom.
// The text of the ability is the card's Oracle text ([TriggeredAbility.Paragraph]), not words made from these parts.

// PlayerAttacked is a player attacking another (508.3e).
type PlayerAttacked struct{ Attacking, Attacked PlayerID }

// PlayerDamaged is damage dealt to a player (120.1).
type PlayerDamaged struct {
	Source ObjectID
	Player PlayerID
	Amount int
}

// AnObject is an object a trigger event happens to, the ability triggering for each object it happens to (603.2c):
// "a creature you control", "another nontoken creature you control", "this creature".
type AnObject struct{ filter ObjectFilter }

// A is "a [filter]", or "another [filter]" for a filter that says so.
func A(f ObjectFilter) AnObject { return AnObject{f} }

// This is "this [object]": the source of the ability itself, even if it no longer has the quality the text names it by (700.7).
func This() AnObject { return AnObject{ObjectFilter{This: true}} }

// OneOrMoreObjects is "one or more [objects]": the ability triggers once for all the objects the event happens to at once (603.2c).
type OneOrMoreObjects struct{ filter ObjectFilter }

// OneOrMore is "one or more [filter]".
func OneOrMore(f ObjectFilter) OneOrMoreObjects { return OneOrMoreObjects{f} }

// Players is the players a trigger event names, relative to the controller of the ability, "you" (109.5): "you", "an opponent", "a player", "one or more players".
type Players struct {
	relation  ControllerFilter // whom the players are, relative to you
	oneOrMore bool             // "one or more players": the ability triggers once for all of them (603.2c), not for each
}

// You is "you": the controller of the ability (109.5).
func You() Players { return Players{relation: ControllerYou} }

// AnOpponent is "an opponent" (102.3).
func AnOpponent() Players { return Players{relation: ControllerOpponent} }

// APlayer is "a player", any of them.
func APlayer() Players { return Players{} }

// OneOrMorePlayers is "one or more players".
func OneOrMorePlayers() Players { return Players{oneOrMore: true} }

// Enters is "[an object] enters" (603.6a).
func (o AnObject) Enters() TriggerCondition[EnteredZone] {
	return Each(func(v View, e EnteredZone) bool {
		return e.To == ZoneBattlefield && o.filter.Matches(v, v.Object(e.Object))
	})
}

// Dies is "[an object] dies" (700.4), which looks back at it as it was on the battlefield (603.10a).
func (o AnObject) Dies() TriggerCondition[LeftZone] {
	return Each(func(v View, e LeftZone) bool { return e.Dies() && o.filter.Matches(v, v.Object(e.Object)) })
}

// LeavesTheBattlefield is "[an object] leaves the battlefield" (603.6c), which looks back at it as it was there (603.10a).
func (o AnObject) LeavesTheBattlefield() TriggerCondition[LeftZone] {
	return Each(func(v View, e LeftZone) bool {
		return e.From == ZoneBattlefield && o.filter.Matches(v, v.Object(e.Object))
	})
}

// Transforms is "[a permanent] transforms" (701.27): the permanent is matched as it is immediately after it does so,
// so "this creature transforms into [its back face]" is This on that face (701.27f).
func (o AnObject) Transforms() TriggerCondition[Transformed] {
	return Each(func(v View, e Transformed) bool { return o.filter.Matches(v, v.Object(e.Object)) })
}

// Attacks is "[a creature] attacks" (508.3a).
func (o AnObject) Attacks() TriggerCondition[AttackerDeclared] {
	return Each(func(v View, e AttackerDeclared) bool { return o.filter.Matches(v, v.Object(e.Attacker)) })
}

// DealsCombatDamageTo is "[a creature] deals combat damage to [players]" (510.2), once for each player it deals damage to.
func (o AnObject) DealsCombatDamageTo(p Players) TriggerCondition[PlayerDamaged] {
	return EachThat(func(v View, e DamageDealt) (PlayerDamaged, bool) {
		d, ok := combatDamageTo(v, e, p)
		return d, ok && o.filter.Matches(v, v.Object(e.Source))
	})
}

// BecomesTheTargetOf is "[a permanent] becomes the target of [a spell]" (115.1, 112.1).
func (o AnObject) BecomesTheTargetOf(spell AnObject) TriggerCondition[BecameTarget] {
	return Each(func(v View, e BecameTarget) bool {
		target, of := v.Object(e.Object), v.Object(e.Of)
		return target.Kind == ObjectKindPermanent && o.filter.Matches(v, target) && of.Kind == ObjectKindSpell && spell.filter.Matches(v, of)
	})
}

// DealCombatDamageTo is "[one or more creatures] deal combat damage to [players]" (510.2, 603.2c): once for all the combat damage they deal at once,
// or once for each player dealt some for "to a player". It determines the damage dealt, for "that player".
func (o OneOrMoreObjects) DealCombatDamageTo(p Players) TriggerCondition[List[PlayerDamaged]] {
	return inGroups(func(v View, e DamageDealt) (PlayerID, PlayerDamaged, bool) {
		d, ok := combatDamageTo(v, e, p)
		if !ok || !o.filter.Matches(v, v.Object(e.Source)) {
			return 0, d, false
		}
		if p.oneOrMore {
			return 0, d, true // one occurrence for every player
		}
		return d.Player, d, true
	}, func(_ PlayerID, dealt []PlayerDamaged) List[PlayerDamaged] { return ListOf(dealt...) })
}

// combatDamageTo returns the combat damage the event is to one of the players; ok is false if it isn't.
func combatDamageTo(v View, e DamageDealt, p Players) (d PlayerDamaged, ok bool) {
	player, toPlayer := e.To.Player()
	return PlayerDamaged{e.Source, player, e.Amount}, e.Combat && toPlayer && p.relation.Allows(player, v.You())
}

// Cast is "[players] cast [a spell]" (601.2i); "when you cast this spell" can trigger only from the stack (113.6k).
func (p Players) Cast(spell AnObject) TriggerCondition[SpellCast] {
	c := Each(func(v View, e SpellCast) bool {
		cast := v.Object(e.Spell)
		return p.relation.Allows(cast.Controller, v.You()) && spell.filter.Matches(v, cast)
	})
	if spell.filter.This {
		c = c.TriggeringFrom(ZoneStack)
	}
	return c
}

// Proliferate is "[players] proliferate" (701.34a).
func (p Players) Proliferate() TriggerCondition[Proliferated] {
	return Each(func(v View, e Proliferated) bool { return p.relation.Allows(e.Player, v.You()) })
}

// Attack is "[a player] attacks", once for all the creatures they attack with (508.3d): the group has the attacking player, and what each creature attacks.
func (p Players) Attack() TriggerCondition[Group[PlayerID, Recipient]] {
	return InGroups(func(v View, e AttackerDeclared) (attacking PlayerID, attacked Recipient, ok bool) {
		return e.Player, e.Attacked, p.relation.Allows(e.Player, v.You())
	})
}

// AttackPlayer is "[a player] attacks [another player]", once for each player they attack (508.3e), and not for a planeswalker or battle.
func (p Players) AttackPlayer(attacked Players) TriggerCondition[PlayerAttacked] {
	return OncePer(func(v View, e AttackerDeclared) (PlayerAttacked, bool) {
		player, ok := e.Attacked.Player()
		return PlayerAttacked{e.Player, player}, ok && p.relation.Allows(e.Player, v.You()) && attacked.relation.Allows(player, v.You())
	})
}

// BeginningOf is "at the beginning of [whose] [step]" (603.2b): "your end step", "each opponent's upkeep", or "the end step" of every turn for a player.
func BeginningOf(whose Players, step Step) TriggerCondition[StepBegan] {
	return Each(func(v View, e StepBegan) bool { return e.Step == step && whose.relation.Allows(e.Active, v.You()) })
}
