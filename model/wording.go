package model

import (
	"slices"
	"strings"
)

// The trigger conditions named after a wording, each of which says where the object its filter is of is (109.2).

// triggerWording is how Oracle texts name the step in "at the beginning of [it]" (500.1, 505.1, 513.1a): "upkeep", "end step", "first main phase".
func (s Step) triggerWording() string {
	switch s { //nolint:exhaustive // the other steps are named as Step.String does
	case StepUpkeep:
		return "upkeep"
	case StepPrecombatMain:
		return "first main phase" // 505.1
	case StepPostcombatMain:
		return "second main phase"
	case StepEnd:
		return "end step"
	default:
		return s.String()
	}
}

// BeginningOfYour is "at the beginning of your [step]" (603.2b).
func BeginningOfYour(step Step) TriggerCondition[StepBegan] {
	return Each(func(v View, e StepBegan) bool { return e.Step == step && e.Active == v.You() }).Described("at the beginning of your " + step.triggerWording())
}

// BeginningOfThe is "at the beginning of the [step]" (603.2b): of every such step, whoever's turn it is, as "at the beginning of the end step".
func BeginningOfThe(step Step) TriggerCondition[StepBegan] {
	return Each(func(_ View, e StepBegan) bool { return e.Step == step }).Described("at the beginning of the " + step.triggerWording())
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

// OneOrMoreCreaturesYouControlDealCombatDamageToPlayers is "whenever one or more creatures you control deal combat damage to one or more players" (603.2c):
// once for all the combat damage dealt at the same time by creatures its controller controls.
func OneOrMoreCreaturesYouControlDealCombatDamageToPlayers() TriggerCondition[struct{}] {
	return OncePer(func(v View, e DamageDealt) (struct{}, bool) {
		_, toPlayer := e.To.Player()
		source := v.Object(e.Source)
		return struct{}{}, e.Combat && toPlayer && source.Kind == ObjectKindPermanent && source.Types.Has(CardTypeCreature) && source.Controller == v.You()
	}).Described("whenever one or more creatures you control deal combat damage to one or more players")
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

// The vocabulary trigger conditions are written in, after the rules' own decomposition of a trigger event (603.2, 700.1):
// what or who it happens to, with a quantifier ("a", "one or more", "this"), what happens, and to whom.
// Each part says its own words, so a trigger condition is described from what it is made of, as its Oracle wording reads.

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
	}).
		Described(o.lead(true) + o.words(ZoneBattlefield) + " enters")
}

// Dies is "[an object] dies" (700.4), which looks back at it as it was on the battlefield (603.10a).
func (o AnObject) Dies() TriggerCondition[LeftZone] {
	return Each(func(v View, e LeftZone) bool { return e.Dies() && o.filter.Matches(v, v.Object(e.Object)) }).
		Described(o.lead(true) + o.words(ZoneBattlefield) + " dies")
}

// LeavesTheBattlefield is "[an object] leaves the battlefield" (603.6c), which looks back at it as it was there (603.10a).
func (o AnObject) LeavesTheBattlefield() TriggerCondition[LeftZone] {
	return Each(func(v View, e LeftZone) bool {
		return e.From == ZoneBattlefield && o.filter.Matches(v, v.Object(e.Object))
	}).
		Described(o.lead(true) + o.words(ZoneBattlefield) + " leaves the battlefield")
}

// Transforms is "[a permanent] transforms" (701.27): the permanent is matched as it is immediately after it does so,
// so "this creature transforms into [its back face]" is This on that face (701.27f).
func (o AnObject) Transforms() TriggerCondition[Transformed] {
	return Each(func(v View, e Transformed) bool { return o.filter.Matches(v, v.Object(e.Object)) }).
		Described(o.lead(true) + o.words(ZoneBattlefield) + " transforms")
}

// Attacks is "[a creature] attacks" (508.3a).
func (o AnObject) Attacks() TriggerCondition[AttackerDeclared] {
	return Each(func(v View, e AttackerDeclared) bool { return o.filter.Matches(v, v.Object(e.Attacker)) }).
		Described(o.lead(false) + o.words(ZoneBattlefield) + " attacks")
}

// DealsCombatDamageTo is "[a creature] deals combat damage to [players]" (510.2), once for each player it deals damage to.
func (o AnObject) DealsCombatDamageTo(p Players) TriggerCondition[PlayerDamaged] {
	return EachThat(func(v View, e DamageDealt) (PlayerDamaged, bool) {
		d, ok := combatDamageTo(v, e, p)
		return d, ok && o.filter.Matches(v, v.Object(e.Source))
	}).Described(o.lead(false) + o.words(ZoneBattlefield) + " deals combat damage to " + p.words())
}

// BecomesTheTargetOf is "[a permanent] becomes the target of [a spell]" (115.1, 112.1).
func (o AnObject) BecomesTheTargetOf(spell AnObject) TriggerCondition[BecameTarget] {
	return Each(func(v View, e BecameTarget) bool {
		target, of := v.Object(e.Object), v.Object(e.Of)
		return target.Kind == ObjectKindPermanent && o.filter.Matches(v, target) && of.Kind == ObjectKindSpell && spell.filter.Matches(v, of)
	}).Described(o.lead(false) + o.words(ZoneBattlefield) + " becomes the target of " + spell.words(ZoneStack))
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
	}, func(_ PlayerID, dealt []PlayerDamaged) List[PlayerDamaged] { return ListOf(dealt...) }).
		Described("whenever " + o.words(ZoneBattlefield) + " deal combat damage to " + p.words())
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
	}).Described(spell.lead(true) + p.words() + " " + p.verb("cast", "casts") + " " + spell.words(ZoneStack))
	if spell.filter.This {
		c = c.TriggeringFrom(ZoneStack)
	}
	return c
}

// Proliferate is "[players] proliferate" (701.34a).
func (p Players) Proliferate() TriggerCondition[Proliferated] {
	return Each(func(v View, e Proliferated) bool { return p.relation.Allows(e.Player, v.You()) }).
		Described("whenever " + p.words() + " " + p.verb("proliferate", "proliferates"))
}

// Attack is "[a player] attacks", once for all the creatures they attack with (508.3d): the group has the attacking player, and what each creature attacks.
func (p Players) Attack() TriggerCondition[Group[PlayerID, Recipient]] {
	return InGroups(func(v View, e AttackerDeclared) (attacking PlayerID, attacked Recipient, ok bool) {
		return e.Player, e.Attacked, p.relation.Allows(e.Player, v.You())
	}).Described("whenever " + p.words() + " " + p.verb("attack", "attacks"))
}

// AttackPlayer is "[a player] attacks [another player]", once for each player they attack (508.3e), and not for a planeswalker or battle.
func (p Players) AttackPlayer(attacked Players) TriggerCondition[PlayerAttacked] {
	return OncePer(func(v View, e AttackerDeclared) (PlayerAttacked, bool) {
		player, ok := e.Attacked.Player()
		return PlayerAttacked{e.Player, player}, ok && p.relation.Allows(e.Player, v.You()) && attacked.relation.Allows(player, v.You())
	}).Described("whenever " + p.words() + " " + p.verb("attack", "attacks") + " " + attacked.words())
}

// BeginningOf is "at the beginning of [whose] [step]" (603.2b): "your end step", "each opponent's upkeep", or "the end step" of every turn for a player.
func BeginningOf(whose Players, step Step) TriggerCondition[StepBegan] {
	return Each(func(v View, e StepBegan) bool { return e.Step == step && whose.relation.Allows(e.Active, v.You()) }).
		Described("at the beginning of " + whose.possessive() + " " + step.triggerWording())
}

// lead is the word the trigger condition begins with (603.1): "when" for something that happens once to this object, "whenever" otherwise.
func (o AnObject) lead(once bool) string {
	if once && o.filter.This {
		return "when "
	}
	return "whenever "
}

// words is how the text names the object in the zone (109.2): "this creature", "another nontoken creature you control", "an instant or sorcery spell".
func (o AnObject) words(z Zone) string {
	if o.filter.This {
		if z == ZoneStack {
			return "this spell"
		}
		return "this permanent"
	}
	noun := o.filter.words(z, false)
	switch {
	case o.filter.Another:
		return "another " + noun
	case strings.ContainsRune("aeiou", rune(noun[0])):
		return "an " + noun
	default:
		return "a " + noun
	}
}

// words is how the text names the objects in the zone: "one or more creatures you control".
func (o OneOrMoreObjects) words(z Zone) string { return "one or more " + o.filter.words(z, true) }

// words is how the text names the players.
func (p Players) words() string {
	switch {
	case p.relation == ControllerYou:
		return "you"
	case p.relation == ControllerOpponent && p.oneOrMore:
		return "one or more opponents"
	case p.relation == ControllerOpponent:
		return "an opponent"
	case p.oneOrMore:
		return "one or more players"
	default:
		return "a player"
	}
}

// possessive is how the text names the step of a turn of the players: "your", "each opponent's", or "the" for any player's.
func (p Players) possessive() string {
	switch p.relation {
	case ControllerYou:
		return "your"
	case ControllerOpponent:
		return "each opponent's"
	case ControllerAny:
		return "the"
	default:
		return ""
	}
}

// verb returns the form of the verb that agrees with the players: "you cast", "a player casts".
func (p Players) verb(plural, singular string) string {
	if p.relation == ControllerYou || p.oneOrMore {
		return plural
	}
	return singular
}

// words is what the filter says of an object in the zone, singular or plural, without a determiner nor "this", nor what its Where says (109.2):
// "nontoken creature you control", "instant or sorcery spells", "non-Angel creature", "creature token with deathtouch".
func (f ObjectFilter) words(z Zone, plural bool) string {
	var w []string
	if f.Nontoken {
		w = append(w, "nontoken")
	}
	for _, s := range []Supertype{SupertypeBasic, SupertypeLegendary, SupertypeSnow, SupertypeWorld} {
		if f.Supertypes.Has(s) {
			w = append(w, s.word())
		}
		if f.ExcludedSupertypes.Has(s) {
			w = append(w, "non"+s.word())
		}
	}
	for s := range f.ExcludedSubtypes.All {
		w = append(w, "non-"+s)
	}
	for t := CardTypeArtifact; t <= CardTypeSorcery; t++ {
		if f.ExcludedTypes.Has(t) {
			w = append(w, "non"+t.word())
		}
	}
	var nouns []string
	for t := CardTypeArtifact; t <= CardTypeSorcery; t++ {
		if f.Types.Has(t) {
			nouns = append(nouns, t.word())
		}
	}
	if len(nouns) == 0 {
		for s := range f.Subtypes.All {
			nouns = append(nouns, s)
		}
	}
	switch {
	case z == ZoneStack: // "instant or sorcery spell"
		if len(nouns) > 0 {
			w = append(w, strings.Join(nouns, " or "))
		}
		w = append(w, number("spell", plural))
	case len(nouns) == 0:
		w = append(w, number("permanent", plural))
	default:
		for i := range nouns {
			nouns[i] = number(nouns[i], plural)
		}
		w = append(w, strings.Join(nouns, " or "))
	}
	if f.Token {
		w = append(w, number("token", plural))
	}
	switch f.Controller {
	case ControllerYou:
		w = append(w, "you control")
	case ControllerOpponent:
		w = append(w, "an opponent controls")
	case ControllerAny:
	}
	if f.Keywords != 0 {
		w = append(w, "with "+f.Keywords.words())
	}
	if f.ExcludedKeywords != 0 {
		w = append(w, "without "+f.ExcludedKeywords.words())
	}
	return strings.Join(w, " ")
}

// number returns the noun, in the plural if it is: "creatures", "sorceries".
func number(noun string, plural bool) string {
	switch {
	case !plural:
		return noun
	case strings.HasSuffix(noun, "y"):
		return strings.TrimSuffix(noun, "y") + "ies"
	default:
		return noun + "s"
	}
}

// word is how a text names the card type (205.2a).
func (t CardType) word() string {
	switch t {
	case CardTypeArtifact:
		return "artifact"
	case CardTypeBattle:
		return "battle"
	case CardTypeCreature:
		return "creature"
	case CardTypeEnchantment:
		return "enchantment"
	case CardTypeInstant:
		return "instant"
	case CardTypeKindred:
		return "kindred"
	case CardTypeLand:
		return "land"
	case CardTypePlaneswalker:
		return "planeswalker"
	case CardTypeSorcery:
		return "sorcery"
	default:
		return ""
	}
}

// word is how a text names the supertype (205.4a).
func (s Supertype) word() string {
	switch s {
	case SupertypeBasic:
		return "basic"
	case SupertypeLegendary:
		return "legendary"
	case SupertypeSnow:
		return "snow"
	case SupertypeWorld:
		return "world"
	default:
		return ""
	}
}

// words is how a text names the keywords of the set, in the order of the catalog: "flying and deathtouch".
func (s KeywordSet) words() string {
	var w []string
	for k := KeywordInfect; k <= KeywordFlash; k++ {
		if s.Has(k) {
			w = append(w, k.word())
		}
	}
	return strings.Join(w, " and ")
}

// word is how a text names the keyword ability (702).
func (k Keyword) word() string {
	switch k {
	case KeywordInfect:
		return "infect"
	case KeywordFlying:
		return "flying"
	case KeywordReach:
		return "reach"
	case KeywordVigilance:
		return "vigilance"
	case KeywordDeathtouch:
		return "deathtouch"
	case KeywordLifelink:
		return "lifelink"
	case KeywordHaste:
		return "haste"
	case KeywordFirstStrike:
		return "first strike"
	case KeywordDoubleStrike:
		return "double strike"
	case KeywordTrample:
		return "trample"
	case KeywordMenace:
		return "menace"
	case KeywordHexproof:
		return "hexproof"
	case KeywordShroud:
		return "shroud"
	case KeywordIndestructible:
		return "indestructible"
	case KeywordFlash:
		return "flash"
	default:
		return ""
	}
}
