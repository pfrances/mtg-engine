package model

import "errors"

// The vocabulary trigger conditions are written in, after the rules' own decomposition of a trigger event (603.2, 700.1):
// what happens ([Dies], [DealCombatDamage]), to what or whom, each part named with its quantifier: "a creature" ([A]), "this creature" ([This]),
// "one or more creatures" ([OneOrMore]), "you" ([You]), "a player" ([APlayer]), "one or more players" ([OneOrMorePlayers]).
// Each event is defined once, for every quantifier: the ability triggers once for the events that name the same objects and players (603.2c),
// "a creature" naming each creature, "one or more creatures" none in particular. What it determines is those events, in order.
// The text of the ability is the card's Oracle text ([TriggeredAbility.Paragraph]), not words made from these parts.

// Objects is objects a trigger event names, with their quantifier: [A], [This] or [OneOrMore].
type Objects interface {
	Recipients

	// object reports whether the object is one of them, with what the occurrence it is of is told apart by: the object for "a", nothing for "one or more".
	object(v View, id ObjectID) (key Recipient, ok bool)
	// triggeringFrom returns the zones the ability triggers from as it names an object in the zone: the zone, if the object is its source, "this" (113.6k); none otherwise.
	triggeringFrom(z Zone) []Zone
	// asksNothing reports whether any card is one of them, whatever its characteristics. It reports false too of a filter that asks only who controls the card,
	// or that it is another or no token, which a card discarded into a hidden zone could answer: no card of the catalog words a discard so.
	asksNothing() bool
}

// Players is players a trigger event names, relative to the controller of the ability, "you" (109.5), with their quantifier:
// [You], [AnOpponent], [APlayer] or [OneOrMorePlayers].
type Players interface {
	Recipients

	// player reports whether the player is one of them, with what the occurrence it is of is told apart by: the player for "a", nothing for "one or more".
	player(v View, p PlayerID) (key Recipient, ok bool)
}

// Recipients is players or objects a trigger event names as what is dealt damage (120.1) or attacked (508.1b): [Objects] or [Players].
type Recipients interface {
	recipient(v View, r Recipient) (key Recipient, ok bool)
	// check returns why it names nothing, if it doesn't.
	check() error
}

// AnObject is "a [filter]", "another [filter]" or "this [object]": the ability triggers for each object the event happens to (603.2c).
type AnObject struct{ filter ObjectFilter }

// A is "a [filter]", or "another [filter]" for a filter that says so.
func A(f ObjectFilter) AnObject { return AnObject{f} }

// This is "this [object]": the source of the ability itself, even if it no longer has the quality the text names it by (700.7).
func This() AnObject { return AnObject{ObjectFilter{This: true}} }

func (o AnObject) object(v View, id ObjectID) (Recipient, bool) {
	return RecipientObject(id), o.filter.Matches(v, v.Object(id))
}

func (o AnObject) triggeringFrom(z Zone) []Zone {
	if o.filter.This {
		return []Zone{z}
	}
	return nil
}

func (o AnObject) check() error {
	if o.filter.This && o.filter.Another {
		return errors.New("\"this\" and \"another\" object at once")
	}
	return nil
}

func (o AnObject) asksNothing() bool { return o.filter.IsZero() }

func (o AnObject) recipient(v View, r Recipient) (Recipient, bool) { return objectRecipient(o, v, r) }

// SomeObjects is "one or more [filter]": the ability triggers once for all the objects the event happens to at once (603.2c),
// or once for each player its controller part names: "one or more creatures an opponent controls", "that opponent".
type SomeObjects struct {
	filter     ObjectFilter
	controller Players // who controls them, as a part of the event that names players; nil if it isn't one
}

// OneOrMore is "one or more [filter]".
func OneOrMore(f ObjectFilter) SomeObjects { return SomeObjects{filter: f} }

// ControlledBy returns the objects controlled by the players, which tell apart the occurrences as any part of the event does:
// "one or more creatures an opponent controls" is OneOrMore(creature).ControlledBy(AnOpponent()), triggering once for each opponent,
// and "one or more creatures you control" OneOrMore(creature).ControlledBy(You()). The filter's own Controller is rejected, so there is one way to say it.
func (o SomeObjects) ControlledBy(p Players) SomeObjects {
	o.controller = p
	return o
}

func (o SomeObjects) object(v View, id ObjectID) (Recipient, bool) {
	obj := v.Object(id)
	if !o.filter.Matches(v, obj) {
		return Recipient{}, false
	}
	if o.controller == nil {
		return Recipient{}, true
	}
	return o.controller.player(v, obj.Controller)
}

func (SomeObjects) triggeringFrom(Zone) []Zone { return nil }

func (o SomeObjects) check() error {
	switch {
	case o.filter.Controller != playerFilterAny:
		return errors.New("one or more objects whose controller the filter says: it is a part of the event, ControlledBy")
	case o.filter.This:
		return errors.New("\"one or more\" of \"this\" object")
	case o.controller != nil:
		return o.controller.check()
	}
	return nil
}

func (o SomeObjects) asksNothing() bool { return o.filter.IsZero() }

func (o SomeObjects) recipient(v View, r Recipient) (Recipient, bool) {
	return objectRecipient(o, v, r)
}

// objectRecipient is what the objects say of the recipient: nothing of a player.
func objectRecipient(o Objects, v View, r Recipient) (Recipient, bool) {
	if id, ok := r.Object(); ok {
		return o.object(v, id)
	}
	return Recipient{}, false
}

// SomePlayers is "one or more players": the ability triggers once for all the players the event happens to at once (603.2c).
type SomePlayers struct{}

// OneOrMorePlayers is "one or more players".
func OneOrMorePlayers() SomePlayers { return SomePlayers{} }

func (SomePlayers) player(View, PlayerID) (Recipient, bool) { return Recipient{}, true }

func (SomePlayers) check() error { return nil }

func (s SomePlayers) recipient(v View, r Recipient) (Recipient, bool) {
	return playerRecipient(s, v, r)
}

// EnchantedPlayer is "enchanted player" (303.4b, 303.4m): the player the source is attached to.
func EnchantedPlayer() Players { return enchantedPlayer{} }

type enchantedPlayer struct{}

func (enchantedPlayer) player(v View, p PlayerID) (Recipient, bool) {
	return RecipientPlayer(p), v.Object(v.Source()).AttachedPlayer.Is(p)
}

func (enchantedPlayer) check() error { return nil }

func (e enchantedPlayer) recipient(v View, r Recipient) (Recipient, bool) {
	return playerRecipient(e, v, r)
}

// playerRecipient is what the players say of the recipient: nothing of an object.
func playerRecipient(s Players, v View, r Recipient) (Recipient, bool) {
	if p, ok := r.Player(); ok {
		return s.player(v, p)
	}
	return Recipient{}, false
}

// Enters is "[objects] enter" (603.6a).
func Enters(o Objects) TriggerCondition[List[EnteredZone]] {
	return occurrences(func(v View, e EnteredZone) (k key, _ EnteredZone, ok bool) {
		k[0], ok = o.object(v, e.Object)
		return k, e, ok && e.To == ZoneBattlefield
	}, o)
}

// Dies is "[objects] die" (700.4), which looks back at them as they were on the battlefield (603.10a).
func Dies(o Objects) TriggerCondition[List[LeftZone]] {
	return occurrences(func(v View, e LeftZone) (k key, _ LeftZone, ok bool) {
		k[0], ok = o.object(v, e.Object)
		return k, e, ok && e.Dies()
	}, o)
}

// LeavesTheBattlefield is "[objects] leave the battlefield" (603.6c), which looks back at them as they were there (603.10a).
func LeavesTheBattlefield(o Objects) TriggerCondition[List[LeftZone]] {
	return occurrences(func(v View, e LeftZone) (k key, _ LeftZone, ok bool) {
		k[0], ok = o.object(v, e.Object)
		return k, e, ok && e.From == ZoneBattlefield
	}, o)
}

// Transforms is "[permanents] transform" (701.27), each as it is immediately after it does so:
// "this creature transforms into [its back face]" is This on that face (701.27f).
func Transforms(o Objects) TriggerCondition[List[Transformed]] {
	return occurrences(func(v View, e Transformed) (k key, _ Transformed, ok bool) {
		k[0], ok = o.object(v, e.Object)
		return k, e, ok
	}, o)
}

// BecomesTapped is "[permanents] become tapped" (603.2e), each as it does.
func BecomesTapped(o Objects) TriggerCondition[List[Tapped]] {
	return occurrences(func(v View, e Tapped) (k key, _ Tapped, ok bool) {
		k[0], ok = o.object(v, e.Object)
		return k, e, ok
	}, o)
}

// BecomesTappedForTheFirstTime is "[permanents] become tapped for the first time each turn": a permanent's first tapping of the turn, whether or not the ability was there
// for it. One that entered tapped didn't become tapped (603.2e), and a new object hasn't been (400.7).
func BecomesTappedForTheFirstTime(o Objects) TriggerCondition[List[Tapped]] {
	return BecomesTapped(o).seeingOnly(func(_ View, e Event) bool {
		tapped, ok := e.(Tapped)
		return ok && tapped.First
	})
}

// BecomesUntapped is "[permanents] become untapped" (603.2e), each as it does.
func BecomesUntapped(o Objects) TriggerCondition[List[Untapped]] {
	return occurrences(func(v View, e Untapped) (k key, _ Untapped, ok bool) {
		k[0], ok = o.object(v, e.Object)
		return k, e, ok
	}, o)
}

// DuringStep is the condition as it happens during [step], whoever's turn it is: "enters during the declare attackers step". It reads the step under way, where
// [During] reads what an untapping records, as it also asks whose turn it was.
func DuringStep[T any](step Step, condition TriggerCondition[T]) TriggerCondition[T] {
	return condition.seeingOnly(func(v View, _ Event) bool { return v.Step() == step })
}

// While is the condition as it happens while the state holds: "attacks while you don't control another Dinosaur". The state is read as the event happens only,
// where [TriggerCondition.If] is read again as the ability resolves (603.4).
func While[T any](state func(View) bool, condition TriggerCondition[T]) TriggerCondition[T] {
	return condition.seeingOnly(func(v View, _ Event) bool { return state(v) })
}

// During is the condition as it happens during [whose] [step]: "becomes untapped during your untap step".
func During(whose Players, step Step, condition TriggerCondition[List[Untapped]]) TriggerCondition[List[Untapped]] {
	return condition.seeingOnly(func(v View, e Event) bool {
		u, ok := e.(Untapped)
		if ok {
			_, ok = whose.player(v, u.Active)
		}
		return ok && u.Step == step
	})
}

// Attacks is "[creatures] attack [whom]" (508.3a): whom is at most one, what the creatures attack, any player, planeswalker or battle if it isn't said.
func Attacks(creatures Objects, whom ...Recipients) TriggerCondition[List[AttackerDeclared]] {
	return attacks(creatures, func(v View, e AttackerDeclared) (Recipient, bool) { return creatures.object(v, e.Attacker) }, whom)
}

// AttacksForTheFirstTime is "[creatures] attack for the first time each turn": a creature's first declaration as an attacker of the turn (508.3a), whether or not the
// ability was there for it. A new object hasn't attacked (400.7), and one put onto the battlefield attacking never attacked (508.4).
func AttacksForTheFirstTime(creatures Objects) TriggerCondition[List[AttackerDeclared]] {
	return Attacks(creatures).seeingOnly(func(_ View, e Event) bool {
		declared, ok := e.(AttackerDeclared)
		return ok && declared.Nth == 1
	})
}

// PlayerAttacks is "[a player] attacks [whom]" (508.3d-e), once for all the creatures they attack with: whom is at most one, as for [Attacks].
func PlayerAttacks(who Players, whom ...Recipients) TriggerCondition[List[AttackerDeclared]] {
	return attacks(who, func(v View, e AttackerDeclared) (Recipient, bool) { return who.player(v, e.Player) }, whom)
}

// attacks is the trigger condition of the declarations of attackers whose attacker the function names, attacking whom.
func attacks(who Recipients, named func(View, AttackerDeclared) (Recipient, bool), whom []Recipients) TriggerCondition[List[AttackerDeclared]] {
	if len(whom) > 1 {
		return TriggerCondition[List[AttackerDeclared]]{err: errTooManyRecipients}
	}
	return occurrences(func(v View, e AttackerDeclared) (k key, _ AttackerDeclared, ok bool) {
		k[0], ok = named(v, e)
		if ok && len(whom) == 1 {
			k[1], ok = whom[0].recipient(v, e.Attacked)
		}
		return k, e, ok
	}, append([]Recipients{who}, whom...)...)
}

// errTooManyRecipients is why an event with more than one "whom" isn't a trigger condition.
var errTooManyRecipients = errors.New("a trigger event attacking more than one kind of recipient")

// Blocks is "[creatures] block" (509.3a), once for each of them however many creatures it blocks, or "[creatures] block [attackers]" (509.3b),
// once for each creature blocked if the attackers are "a" creature: attackers is at most one.
func Blocks(creatures Objects, attackers ...Objects) TriggerCondition[List[BlockerDeclared]] {
	return blockDeclarations(creatures, attackers, func(e BlockerDeclared) (own, other ObjectID) { return e.Blocker, e.Attacker })
}

// BecomesBlocked is "[creatures] become blocked" (509.3c), once for each of them however many creatures block it,
// or "[creatures] become blocked by [blockers]" (509.3d), once for each creature that blocks it if the blockers are "a" creature: blockers is at most one.
func BecomesBlocked(creatures Objects, blockers ...Objects) TriggerCondition[List[BlockerDeclared]] {
	return blockDeclarations(creatures, blockers, func(e BlockerDeclared) (own, other ObjectID) { return e.Attacker, e.Blocker })
}

// BecomesBlockedByAtLeast is "[creature] becomes blocked by [n] or more [blockers]" (509.3e), once for each creature that that many or more block; n is at least two,
// as one or more is [BecomesBlocked]. It determines the declarations of all those blockers.
// TODO(#166): a creature that only becomes blocked by that many through an effect, or a blocker put onto the battlefield, doesn't trigger it.
func BecomesBlockedByAtLeast(creature AnObject, n int, blockers ObjectFilter) TriggerCondition[List[BlockerDeclared]] {
	c := BecomesBlocked(creature, OneOrMore(blockers)).keeping(func(blocks List[BlockerDeclared]) bool { return blocks.Len() >= n })
	if n < 2 {
		c = c.failing(errors.New("becoming blocked by n or more creatures with n below two"))
	}
	return c
}

// Attacking is the block declarations of the condition whose attacking creature attacks one of the players: "a creature attacking one of your opponents becomes blocked".
// A creature attacking a planeswalker or a battle isn't attacking a player (508.1b). Which of the players it attacks doesn't change how many times the condition triggers.
func Attacking(whom Players, condition TriggerCondition[List[BlockerDeclared]]) TriggerCondition[List[BlockerDeclared]] {
	return condition.seeingOnly(func(v View, e Event) bool {
		d, ok := e.(BlockerDeclared)
		if ok {
			_, ok = playerRecipient(whom, v, d.Attacked)
		}
		return ok
	})
}

// BlocksOrBecomesBlocked is "[creature] blocks or becomes blocked [by others]": [Blocks] and [BecomesBlocked] in one, others being at most one.
// A creature is one or the other in a combat, so it triggers as either of them does: "by one or more creatures" once (509.3e).
// It is only of "a" creature or "this" one, as "one or more creatures" that block or become blocked would trigger once for each.
// With a filter both creatures of a pair match, it triggers once for each of them, and what it determines doesn't say which of the two "it" is.
func BlocksOrBecomesBlocked(creature AnObject, others ...Objects) TriggerCondition[List[BlockerDeclared]] {
	return either(Blocks(creature, others...), BecomesBlocked(creature, others...))
}

// AttacksAndIsntBlocked is "[creatures] attack and aren't blocked" (509.3g), checked as blockers are declared.
func AttacksAndIsntBlocked(creatures Objects) TriggerCondition[List[BecameUnblocked]] {
	return occurrences(func(v View, e BecameUnblocked) (k key, _ BecameUnblocked, ok bool) {
		k[0], ok = creatures.object(v, e.Attacker)
		return k, e, ok
	}, creatures)
}

// blockDeclarations is the trigger condition of the declarations of blockers, the function giving the creature of each that the text is about and the other one of the pair.
func blockDeclarations(creatures Objects, others []Objects, sides func(BlockerDeclared) (own, other ObjectID)) TriggerCondition[List[BlockerDeclared]] {
	if len(others) > 1 {
		return TriggerCondition[List[BlockerDeclared]]{err: errors.New("a trigger event blocking or blocked by more than one kind of creature")}
	}
	parts := []Recipients{creatures}
	for _, o := range others {
		parts = append(parts, o)
	}
	return occurrences(func(v View, e BlockerDeclared) (k key, _ BlockerDeclared, ok bool) {
		own, other := sides(e)
		k[0], ok = creatures.object(v, own)
		if ok && len(others) == 1 {
			k[1], ok = others[0].object(v, other)
		}
		return k, e, ok
	}, parts...)
}

// DealCombatDamage is "[creatures] deal combat damage to [recipients]" (510.2).
func DealCombatDamage(who Objects, to Recipients) TriggerCondition[List[CombatDamage]] {
	return occurrences(func(v View, e DamageDealt) (k key, _ CombatDamage, ok bool) {
		if k[0], ok = who.object(v, e.Source); ok {
			k[1], ok = to.recipient(v, e.To)
		}
		return k, CombatDamage{e, v.Object(e.Source).Controller}, ok && e.Combat
	}, who, to)
}

// BecomesTheTargetOf is "[permanents] become the target of [spells]" (115.1, 112.1).
func BecomesTheTargetOf(what, of Objects) TriggerCondition[List[BecameTarget]] {
	return becomesTheTargetOf(what, of, false)
}

// BecomesTheTargetOfSpellOrAbility is "[permanents] become the target of [spells or abilities]" (115.1, 112.1, 113.1c): an activated or triggered ability on the stack too.
func BecomesTheTargetOfSpellOrAbility(what, of Objects) TriggerCondition[List[BecameTarget]] {
	return becomesTheTargetOf(what, of, true)
}

// becomesTheTargetOf is the trigger condition of permanents becoming the target of spells, or of abilities on the stack too if abilities is true.
func becomesTheTargetOf(what, of Objects, abilities bool) TriggerCondition[List[BecameTarget]] {
	return occurrences(func(v View, e BecameTarget) (k key, _ BecameTarget, ok bool) {
		if k[0], ok = what.object(v, e.Object); ok {
			k[1], ok = of.object(v, e.Of)
		}
		kind := v.Object(e.Of).Kind
		return k, e, ok && v.Object(e.Object).Kind == ObjectKindPermanent && (kind == ObjectKindSpell || abilities && kind == ObjectKindAbility)
	}, what, of)
}

// Cast is "[players] cast [spells]" (601.2i); "when you cast this spell" can trigger only from the stack (113.6k).
func Cast(who Players, spell Objects) TriggerCondition[List[SpellCast]] {
	c := occurrences(func(v View, e SpellCast) (k key, _ SpellCast, ok bool) {
		if k[0], ok = who.player(v, v.Object(e.Spell).Controller); ok {
			k[1], ok = spell.object(v, e.Spell)
		}
		return k, e, ok
	}, who, spell)
	if zones := spell.triggeringFrom(ZoneStack); zones != nil {
		c = c.TriggeringFrom(zones...)
	}
	return c
}

// Plays is "[players] play a card from [zone]": cast it from there, or play it as a land from there (701.18b).
func Plays(who Players, from Zone) TriggerCondition[List[CardPlayed]] {
	return occurrences(func(v View, e CardPlayed) (k key, _ CardPlayed, ok bool) {
		k[0], ok = who.player(v, e.Player)
		return k, e, ok && e.From == from
	}, who)
}

// CastNth is "[players] cast their [n]th [spell] each turn" (603.2): "your first noncreature spell each turn" is CastNth(You(), 1, noncreature).
// The rank is among the spells that match as each became cast (601.2i), and is part of the event, so it isn't checked again as the ability resolves.
func CastNth(who Players, n int, spell ObjectFilter) TriggerCondition[List[SpellCast]] {
	c := Cast(who, A(ObjectFilter{Where: func(v View, o Object) bool {
		return spell.Matches(v, o) && v.SpellsCast(ObjectFilter{Where: func(v View, s Object) bool {
			return s.Controller == o.Controller && spell.Matches(v, s)
		}}) == n
	}}))
	if err := A(spell).check(); err != nil {
		c = c.failing(err)
	}
	if n < 1 {
		c = c.failing(errors.New("casting the nth spell of a turn with n below one"))
	}
	return c
}

// TapsForMana is "[players] tap [permanents] for mana" (605.1a): the permanents are those the players tapped to activate a mana ability of theirs.
func TapsForMana(who Players, permanents Objects) TriggerCondition[List[TappedForMana]] {
	return occurrences(func(v View, e TappedForMana) (k key, _ TappedForMana, ok bool) {
		if k[0], ok = who.player(v, e.Player); ok {
			k[1], ok = permanents.object(v, e.Permanent)
		}
		return k, e, ok
	}, who, permanents)
}

// Proliferate is "[players] proliferate" (701.34a).
func Proliferate(who Players) TriggerCondition[List[Proliferated]] {
	return occurrences(func(v View, e Proliferated) (k key, _ Proliferated, ok bool) {
		k[0], ok = who.player(v, e.Player)
		return k, e, ok
	}, who)
}

// Connives is "[permanents] connive" (701.50f), once the process is complete. Each connive is its own event, as permanents connive one at a time (701.50c):
// "one or more" triggers once for each too.
func Connives(permanents Objects) TriggerCondition[List[Connived]] {
	return occurrences(func(v View, e Connived) (k key, _ Connived, ok bool) {
		k[0], ok = permanents.object(v, e.Object)
		return k, e, ok
	}, permanents)
}

// Scry is "[players] scry" (701.22a), once the process is complete (701.22d).
func Scry(who Players) TriggerCondition[List[Scried]] {
	return occurrences(func(v View, e Scried) (k key, _ Scried, ok bool) {
		k[0], ok = who.player(v, e.Player)
		return k, e, ok
	}, who)
}

// Surveil is "[players] surveil" (701.25a), once the process is complete (701.25d).
func Surveil(who Players) TriggerCondition[List[Surveilled]] {
	return occurrences(func(v View, e Surveilled) (k key, _ Surveilled, ok bool) {
		k[0], ok = who.player(v, e.Player)
		return k, e, ok
	}, who)
}

// Draws is "[players] draw a card" (121.1): it triggers once for each card drawn (121.2).
func Draws(who Players) TriggerCondition[Drawn] {
	c := Each(func(v View, e Drawn) bool {
		_, ok := who.player(v, e.Player)
		return ok
	})
	if err := who.check(); err != nil {
		c = c.failing(err)
	}
	return c
}

// DrawsNthCard is "[players] draw their [n]th card each turn" (603.2): "whenever you draw your second card each turn" is DrawsNthCard(You(), 2).
func DrawsNthCard(who Players, n int) TriggerCondition[Drawn] {
	c := Draws(who).keeping(func(e Drawn) bool { return e.Nth == n })
	if n < 1 {
		c = c.failing(errors.New("drawing the nth card of a turn with n below one"))
	}
	return c
}

// GainsLife is "[players] gain life" (119.9): it triggers once for each life gain event, however much life it is.
func GainsLife(who Players) TriggerCondition[GainedLife] {
	c := Each(func(v View, e GainedLife) bool {
		_, ok := who.player(v, e.Player)
		return ok
	})
	if err := who.check(); err != nil {
		c = c.failing(err)
	}
	return c
}

// LosesLife is "[players] lose life" (119.3): it triggers once for each life loss event, however much life it is.
func LosesLife(who Players) TriggerCondition[LostLife] {
	c := Each(func(v View, e LostLife) bool {
		_, ok := who.player(v, e.Player)
		return ok
	})
	if err := who.check(); err != nil {
		c = c.failing(err)
	}
	return c
}

// PutsCounters is "[players] put one or more [kind] counters on [permanents]" (122.6): it triggers once for each permanent the counters are put on at once, however many
// they are, or once for those put at once when the parts say "one or more" (603.2c). Those a permanent enters the battlefield with are put on it (122.6a).
func PutsCounters(who Players, kind CounterKind, on Objects) TriggerCondition[List[CountersPut]] {
	c := occurrences(func(v View, e CountersPut) (k key, _ CountersPut, ok bool) {
		if e.Kind != kind {
			return k, e, false
		}
		if k[0], ok = who.player(v, e.Putter); !ok {
			return k, e, false
		}
		k[1], ok = on.object(v, e.Object)
		return k, e, ok
	}, who, on)
	if kind == 0 {
		c = c.failing(errors.New("counters put of no kind (#721)"))
	}
	return c
}

// GainsLifeForTheFirstTime is "[players] gain life for the first time each turn": the first life gain event of the turn of that player (119.9), whether or not the
// permanent was there for it.
func GainsLifeForTheFirstTime(who Players) TriggerCondition[GainedLife] {
	return GainsLife(who).keeping(func(e GainedLife) bool { return e.Nth == 1 })
}

// Sacrifices is "[players] sacrifice [permanents]" (701.21a), which looks back at them as they were on the battlefield (603.10a):
// it triggers once for each permanent, or once for those sacrificed at once when the parts say "one or more" (603.2c).
func Sacrifices(who Players, o Objects) TriggerCondition[List[Sacrificed]] {
	return occurrences(func(v View, e Sacrificed) (k key, _ Sacrificed, ok bool) {
		if k[0], ok = who.player(v, e.Player); !ok {
			return k, e, false
		}
		k[1], ok = o.object(v, e.Object)
		return k, e, ok
	}, who, o)
}

// Discards is "[players] discard [cards]" (701.9a): "whenever an opponent discards a card" is Discards(AnOpponent(), A(ObjectFilter{})),
// and "whenever you discard one or more cards" Discards(You(), OneOrMore(ObjectFilter{})), which triggers once for the cards discarded at once (603.2c).
// A card discarded into a hidden zone has no characteristics to be told by (701.9c): only a wording that asks nothing of the cards triggers on it.
func Discards(who Players, cards Objects) TriggerCondition[List[Discarded]] {
	return occurrences(func(v View, e Discarded) (k key, _ Discarded, ok bool) {
		if k[0], ok = who.player(v, e.Player); !ok {
			return k, e, false
		}
		if e.To.IsHidden() && !cards.asksNothing() {
			return k, e, false
		}
		k[1], ok = cards.object(v, e.Object)
		return k, e, ok
	}, who, cards)
}

// Creates is "[players] create [tokens]" (111.2): "whenever you create one or more creature tokens" is Creates(You(), OneOrMore(creature)), which triggers once
// for the tokens created at once (603.2c).
func Creates(who Players, tokens Objects) TriggerCondition[List[TokenCreated]] {
	return occurrences(func(v View, e TokenCreated) (k key, _ TokenCreated, ok bool) {
		if k[0], ok = who.player(v, e.Player); ok {
			k[1], ok = tokens.object(v, e.Token)
		}
		return k, e, ok
	}, who, tokens)
}

// Cycles is "[players] cycle [cards]" (702.29c): "when you cycle this card" is Cycles(You(), This()), which triggers from whatever zone the discard put the card in,
// among those all players see (603.2f).
func Cycles(who Players, cards Objects) TriggerCondition[List[Cycled]] {
	c := occurrences(func(v View, e Cycled) (k key, _ Cycled, ok bool) {
		if k[0], ok = who.player(v, e.Player); ok {
			k[1], ok = cards.object(v, e.Card)
		}
		return k, e, ok
	}, who, cards)
	if cards.triggeringFrom(ZoneGraveyard) != nil {
		c = c.TriggeringFrom(ZoneGraveyard, ZoneExile, ZoneCommand)
	}
	return c
}

// LoseTheGame is "[players] lose the game" (104.3): they trigger on a player who leaves it any other way than by a draw too (603.9), and look back in time (603.10f).
func LoseTheGame(who Players) TriggerCondition[List[PlayerLost]] {
	return occurrences(func(v View, e PlayerLost) (k key, _ PlayerLost, ok bool) {
		k[0], ok = who.player(v, e.Player)
		return k, e, ok
	}, who)
}

// BeginningOf is "at the beginning of [whose] [step]" (603.2b): "your end step", "each opponent's upkeep", or "the end step" of every turn for [APlayer].
func BeginningOf(whose PlayerFilter, step Step) TriggerCondition[StepBegan] {
	return Each(func(v View, e StepBegan) bool { return e.Step == step && whose.Matches(v, e.Active) })
}

// BeginningOfCombatPhase is "at the beginning of that combat", the combat phase an effect added (506.1, 500.8): it is nothing for 0, no phase having been added.
func BeginningOfCombatPhase(added AddedPhase) TriggerCondition[StepBegan] {
	return Each(func(_ View, e StepBegan) bool {
		return added != 0 && e.Added == added && e.Step == StepBeginningOfCombat
	})
}

// key tells apart the occurrences of a trigger event (603.2c): what the parts of the event that name each of their objects or players name, in order.
type key [2]Recipient

// occurrences is the trigger condition of the events of type E the function finds, those with the same key being one occurrence (603.2c),
// which determines what the function says of each of them, in order.
// The parts are those the event names, which say why they name nothing, if they don't.
func occurrences[E comparableEvent, D comparable](find func(View, E) (key, D, bool), parts ...Recipients) TriggerCondition[List[D]] {
	c := inGroups(find, func(_ key, found []D) List[D] { return ListOf(found...) })
	for _, p := range parts {
		if err := p.check(); err != nil {
			c = c.failing(err)
		}
	}
	return c
}
