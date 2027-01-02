package model

import "slices"

// Continuous is a continuous effect (611): what a static ability of a permanent generates while it is on the battlefield and has it (611.3), or one of an emblem (114.4), or a resolving spell or ability
// creates through [Ctx.Create] (611.2). It modifies the characteristics and control of the objects of its Objects scope with Mods, and the rules of the game with Rules (613.11).
// It has a part in each layer some of its Mods are in (613.1, 613.4, 613.6), applied there in the order of the list: Opalescence's [AddTypes] in layer 4 and its
// [SetPT] in layer 7b, Dress Down's [LoseAll] in layer 6, Glorious Anthem's [ModifyPT] in layer 7c.
//
// A static ability's Objects is a [Matching], read in the first layer the effect has a part in, which it then goes on applying to, in the next ones, whatever it does to them
// (613.6); it reads the objects as the layers have made them so far. An effect waits for another of its layer whose application would change its
// existence, what it applies to or what it does to them (613.8a): the filter of a Matching must not read what a later layer changes, so that what it reads
// is final once those of its own layer have applied. Off the battlefield it reads only the cards in graveyards and hands, and nothing of the players but who is still
// in the game, whose turn it is, v.ActivePlayer() ("as long as it's your turn"), who the monarch is, their poison counters ("corrupted"), their life totals
// and the spells they cast this turn. It reads the step, whether a declare attackers step of the turn has begun and where the commanders are.
// A [Dynamic] value of a Mod reads the same.
// A value reads no power or toughness of a card off the battlefield whose own value may read back, which the engine would answer by the order the two are asked in (613.8b).
// A resolution's Objects is a [TheseObjects], or a Matching the engine turns into the objects it matches as the effect begins (611.2c), and its values are [Fixed] (611.2d).
type Continuous struct {
	// Objects is the objects the Mods modify: it must be set whenever there are Mods. A static ability's is a [Matching], which [Continuous.checkStatic] enforces,
	// and gives control to its permanent's controller with a [GainControl]. Its Rules are not read through Objects: each has the scope of its own.
	Objects Scope
	Mods    []Mod
	// Rules are its modifications of the rules of the game, each with the objects it is about (611.2c): they apply in no layer. A resolution's last for their duration; a static ability's are in force while its permanent, or the emblem, has the ability and its [Static].Condition holds, so an effect that removes the ability ends them (604.2).
	Rules []ScopedRulesMod
	// Replacements are its replacement effects (614.1), each with the objects it is about ([ScopedReplacement]).
	// A static ability's say what they apply to themselves ([Replacement].This, or what Applies reads), so they name no objects (604.2). The scope of Objects isn't theirs (613.6).
	// A resolution's replacement effect names the objects it is about, if it names them: "If that creature would die this turn, exile it instead".
	Replacements []ScopedReplacement
}

// ScopedReplacement is a replacement effect, with the objects and players it is about when a resolution names them.
// Affected is the objects whose events it watches: an event it watches is about one of them as the affected object (616.1),
// the object moving for a zone change ([ProposedZoneChange].Object), the permanent dealt damage. Players is the players whose events it watches as the affected player,
// the player dealt damage. With neither, it watches every object and player, which Applies narrows; with either, those alone.
// A replacement about the source of damage rather than what it affects ("if that creature would deal damage") reads it in Applies ([ProposedDamage].Source);
// one about a named source would need a field of its own, which no card here needs.
// A static ability's Affected and Players are nil, and its Shield 0 ([Continuous.checkStatic]).
type ScopedReplacement struct {
	// Affected are the objects it watches the events of; nil names none, and it then watches every object if Players is nil too.
	Affected TheseObjects
	// Players are the players it watches the events of; nil names none, and it then watches every player if Affected is nil too.
	Players []PlayerID
	Effect  ReplacementEffect
	// Shield is the damage a resolution's prevention effect prevents before it is used up (615.7), "Prevent the next 3 damage"; 0 for an effect no amount uses up.
	// Only [PreventTheNext] sets it, on the one replacement effect of its [Continuous]; the engine keeps what is left of it from then on, and ends the effect once it has prevented that much.
	Shield int
}

// Scope is which objects a modification is about: [TheseObjects] or [Matching].
//
//sumtype:decl
type Scope interface {
	isScope()
}

// TheseObjects is the set of objects a resolving spell or ability names or finds as it resolves, which an effect it creates is about for good (611.2c):
// an object that changes zones becomes a new object (400.7), which isn't in the set, but for the permanent a permanent spell in it becomes (400.7a, 400.7b),
// so what it says of objects that have left applies to nothing, and an effect whose objects have all left is dropped, as it can no longer apply to anything.
type TheseObjects []ObjectID

func (TheseObjects) isScope() {}

// Matching is the objects that match a filter, as the text of a static ability indicates them (611.3a): in the zones, which the battlefield is if there are none,
// seen from the source of the ability, for its controller. A filter that is This is the source itself, in whatever zone the ability functions: it has no Zones.
type Matching struct {
	Zones  ZoneSet
	Filter ObjectFilter
}

func (Matching) isScope() {}

// RulesMod is a modification of the rules of the game (613.11): a rule about casting spells or playing lands, about activating abilities, untapping, blocking or counters put on permanents, about countering spells, about preventing damage,
// or about players, which says itself which players it is about (613.10, 613.11): the size of their hands ([HandSizeRule]), their life ([CantGainLife], [CantLoseLife]), the counters they get ([CantGetCounters]), their keyword abilities ([PlayerKeywords]), their protection ([PlayerProtection]), the mana they may spend ([SpendMana]), the lands they may play ([AdditionalLandPlays]).
//
//sumtype:decl
type RulesMod interface {
	isRulesMod()
}

// ScopedRulesMod is a modification of the rules with the objects it is about, the subject of its sentence (611.2c, last sentence): the creature that can't be blocked,
// the creature that can't block. A nil Scope says the rule doesn't restrict which objects it is about, as "Your opponents can't cast spells this turn" doesn't.
type ScopedRulesMod struct {
	Scope Scope
	Mod   RulesMod
}

// CantBeBlocked is "[the creatures of the Scope] can't be blocked", "... can't be blocked by [creatures matching By]", or "... can't be blocked except by [creatures not matching By]"
// (509.1b). A zero By is every creature. By is read as blockers are declared, from the source of the rule, for its "you" (109.5; 611.2c, 611.3a).
// WhileDefendingPlayerControls, if not nil, is landwalk's condition (702.14c): the restriction applies only as the player whose creature would block controls a permanent that matches it.
type CantBeBlocked struct {
	By                           ObjectFilter
	WhileDefendingPlayerControls *ObjectFilter
}

func (CantBeBlocked) isRulesMod() {}

// AdditionalTrigger is a rule by which a triggered ability of [a permanent of the Scope] triggers an additional time (603.2d), as [AdditionalTrigger.CausedBy]
// says of what caused it: once more for each such rule, but not a delayed or reflexive one, which isn't an ability of the permanent.
type AdditionalTrigger interface {
	RulesMod
	// CausedBy reports whether the event is what the rule says causes the ability to trigger. The event is nil for a state trigger, which none causes (603.8).
	CausedBy(v View, e Event) bool
}

// AdditionalTriggerOnEntering is "If [an object matching Entering] entering causes a triggered ability of [a permanent of the Scope] to trigger, that ability
// triggers an additional time", an [AdditionalTrigger].
type AdditionalTriggerOnEntering struct{ Entering ObjectFilter }

func (AdditionalTriggerOnEntering) isRulesMod() {}

// CausedBy implements [AdditionalTrigger].
func (r AdditionalTriggerOnEntering) CausedBy(v View, e Event) bool {
	entered, ok := e.(EnteredZone)
	return ok && entered.To == ZoneBattlefield && r.Entering.Matches(v, v.Object(entered.Object))
}

// AdditionalTriggerOfAny is "If a triggered ability of [a permanent of the Scope] triggers, that ability triggers an additional time", whatever causes it,
// an [AdditionalTrigger].
type AdditionalTriggerOfAny struct{}

func (AdditionalTriggerOfAny) isRulesMod() {}

// CausedBy implements [AdditionalTrigger].
func (AdditionalTriggerOfAny) CausedBy(View, Event) bool { return true }

// AdditionalTriggerOnAttacking is "If a creature attacking causes a triggered ability of [a permanent of the Scope] to trigger, that ability triggers
// an additional time", an [AdditionalTrigger]: the cause is a creature being declared as an attacker (508.1m), whoever controls it. Only trigger conditions
// about attacking are counted again (603.2d): a "becomes tapped" ability of an attacker triggers once.
type AdditionalTriggerOnAttacking struct{}

func (AdditionalTriggerOnAttacking) isRulesMod() {}

// CausedBy implements [AdditionalTrigger].
func (AdditionalTriggerOnAttacking) CausedBy(_ View, e Event) bool {
	_, ok := e.(AttackerDeclared)
	return ok
}

// CantAttack is "[the creatures of the Scope] can't attack" (508.1c), defender's restriction (702.3b).
type CantAttack struct{}

func (CantAttack) isRulesMod() {} // 508.1c, 613.11

// AttackRestriction is a restriction on the creatures of its Scope about what they attack, a player or one of their planeswalkers (508.1c).
type AttackRestriction interface {
	RulesMod
	// Forbids reports whether a creature of the Scope may not make the attack, v being the view of the restriction's source.
	Forbids(v View, attack Attack) bool
}

// CantAttackYou is "[the creatures of the Scope] can't attack you or planeswalkers you control" (508.1c), "you" being the controller of the rule's source.
// With OnlyPlayer it is "... can't attack you", which leaves your planeswalkers to be attacked.
type CantAttackYou struct{ OnlyPlayer bool }

func (CantAttackYou) isRulesMod() {} // 508.1c, 613.11

// Forbids reports whether the attack is on "you", or on a planeswalker of yours unless [CantAttackYou.OnlyPlayer].
func (r CantAttackYou) Forbids(v View, attack Attack) bool {
	return attack.Defender == v.You() && (attack.Planeswalker == 0 || !r.OnlyPlayer)
}

// CantAttackPlaneswalkers is "[the creatures of the Scope] can't attack [the Planeswalkers]" (508.1c), which leaves their controller and the other planeswalkers
// to be attacked, as "creatures they control can't attack Jaces you control" is.
type CantAttackPlaneswalkers struct{ Planeswalkers ObjectFilter }

func (CantAttackPlaneswalkers) isRulesMod() {} // 508.1c, 613.11

// Forbids reports whether the attack is on one of the planeswalkers.
func (r CantAttackPlaneswalkers) Forbids(v View, attack Attack) bool {
	return attack.Planeswalker != 0 && r.Planeswalkers.Matches(v, v.Object(attack.Planeswalker))
}

// CantAttackYouUnlessPaid is "[the creatures of the Scope] can't attack you or planeswalkers you control unless their controller pays [Mana] for each of those creatures" (508.1c, 508.1h),
// "you" being the controller of the rule's source. With OnlyPlayer it is "... can't attack you unless ...": a player, whom an attack on one of their planeswalkers doesn't attack.
// Each such rule in force asks for its own payment.
type CantAttackYouUnlessPaid struct {
	Mana       ManaCost
	OnlyPlayer bool
}

func (CantAttackYouUnlessPaid) isRulesMod() {} // 508.1h, 613.11

// CantBlockUnlessPaid is "[the creatures of the Scope] can't block unless their controller pays [Mana] for each of those creatures" (509.1b, 509.1d).
// Each such rule in force asks for its own payment.
type CantBlockUnlessPaid struct{ Mana ManaCost }

func (CantBlockUnlessPaid) isRulesMod() {} // 509.1d, 613.11

// AttackRequirement is a requirement of the creatures of its Scope to attack (508.1d), as "... attacks each combat if able" is: a rule that an attack obeys or not,
// each counted alone. A creature declared as no attacker obeys none.
type AttackRequirement interface {
	RulesMod
	// ObeyedBy reports whether attacking the player or the planeswalker obeys the requirement, v being the view of the rule's source.
	ObeyedBy(v View, attacked Recipient) bool
}

// AttacksIfAble is "[the creatures of the Scope] attack each combat if able" (508.1d): attacking any player or planeswalker obeys it.
type AttacksIfAble struct{}

func (AttacksIfAble) isRulesMod() {} // 508.1d, 613.11

// ObeyedBy implements [AttackRequirement].
func (AttacksIfAble) ObeyedBy(View, Recipient) bool { return true }

// Goaded is "[the creatures of the Scope] are goaded" (701.15b), by the player the effect's "you" is, the controller of the permanent, spell or ability that says so:
// a goaded creature attacks each combat if able, and a player other than that one if able. Each player who goaded it adds that pair of requirements to attack (701.15c)
// once, however many effects of theirs goad it (701.15d).
type Goaded struct{}

func (Goaded) isRulesMod() {} // 508.1d, 613.11

// AttacksPlayerIfAble is "[the creatures of the Scope] attack [Player] each combat if able" (508.1d), Silver Surfer's "attacks that player": attacking one of their planeswalkers
// doesn't obey it, as a planeswalker isn't a player. A static ability can't have it, as only the game knows a player.
type AttacksPlayerIfAble struct{ Player PlayerID }

func (AttacksPlayerIfAble) isRulesMod() {} // 508.1d, 613.11

// ObeyedBy implements [AttackRequirement].
func (r AttacksPlayerIfAble) ObeyedBy(_ View, attacked Recipient) bool { return attacked.Is(r.Player) }

// AttacksOpponentWithMostLifeIfAble is "[the creatures of the Scope] attack an opponent with the most life among your opponents each combat if able" (508.1d):
// attacking any of those tied for the most obeys it, and attacking one of their planeswalkers doesn't, as a planeswalker isn't a player. The opponents' life totals
// are read as attackers are declared.
type AttacksOpponentWithMostLifeIfAble struct{}

func (AttacksOpponentWithMostLifeIfAble) isRulesMod() {} // 508.1d, 613.11

// ObeyedBy implements [AttackRequirement].
func (AttacksOpponentWithMostLifeIfAble) ObeyedBy(v View, attacked Recipient) bool {
	p, ok := attacked.Player()
	opponents := v.Opponents()
	return ok && slices.Contains(opponents, p) && !slices.ContainsFunc(opponents, func(q PlayerID) bool { return v.Life(q) > v.Life(p) })
}

// CantBlock is "[the creatures of the Scope] can't block", or "... can't block [creatures matching Attackers]" (509.1b). A zero Attackers is every creature.
type CantBlock struct{ Attackers ObjectFilter }

func (CantBlock) isRulesMod() {}

// MinimumBlockers is "[the creatures of the Scope] can't be blocked except by N or more creatures" (702.111b): a restriction on the whole declaration of blockers, not on a pair
// of creatures. Its siblings are variants of their own: "can't be blocked by more than N creatures", "can't block alone".
type MinimumBlockers struct{ N int }

func (MinimumBlockers) isRulesMod() {}

// MaximumBlockers is "[the creatures of the Scope] can't be blocked by more than N creatures": a restriction on the whole declaration of blockers (509.1b),
// so one whose [MinimumBlockers] is greater than N can't be blocked. N is at least 1.
type MaximumBlockers struct{ N int }

func (MaximumBlockers) isRulesMod() {}

// CantHaveCountersPut is "[the permanents of the Scope] can't have [kind] counters put on them" (122.6): Melira, Sylvok Outcast's "Creatures you control can't have -1/-1 counters
// put on them". The counters aren't put, and no replacement effect of counters put sees them (614.17c); those already on them stay.
// A static ability's Scope says which permanents, as the text indicates them (611.3a); nil is every permanent.
type CantHaveCountersPut struct{ Kind CounterKind }

func (CantHaveCountersPut) isRulesMod() {} // 122.6, 613.11

// CantBeCountered is "[the spells of the Scope] can't be countered" (701.6a, 101.2): Destiny Spinner's "Creature and enchantment spells you control can't be countered".
// A spell or ability that would counter one still can target it, and does what else it does (Destiny Spinner's ruling of 2020-01-24).
// It is about spells only: an ability on the stack its Scope matches can still be countered.
// A static ability's Scope says which spells, as the text indicates them: a [Matching] on the stack (611.3a). A spell's own "This spell can't be countered" is its
// [RestrictionCantBeCountered] instead, which functions on the stack (113.6g).
type CantBeCountered struct{}

func (CantBeCountered) isRulesMod() {} // 701.6a, 101.2, 613.11

// CantBeSacrificed is "[the permanents of the Scope] can't be sacrificed" (701.21a, 101.2): "This permanent can't be sacrificed".
// No cost or effect sacrifices them, nor can a player choose them to sacrifice, and no state-based action does (704.5s).
// A static ability's Scope says which permanents, as the text indicates them (611.3a); nil is every permanent.
type CantBeSacrificed struct{}

func (CantBeSacrificed) isRulesMod() {} // 701.21a, 101.2, 613.11

// LegendRuleDoesntApply is "The 'legend rule' doesn't apply to [the permanents of the Scope]" (704.5j, 101.1): Council of Reeds' "creatures you control".
// The legend rule neither counts them nor puts them into a graveyard.
// A static ability's Scope says which permanents, as the text indicates them (611.3a); nil is every permanent.
type LegendRuleDoesntApply struct{}

func (LegendRuleDoesntApply) isRulesMod() {} // 704.5j, 613.11

// DamageCantBePrevented is "Damage can't be prevented" (615.12), Stomp's "Damage can't be prevented this turn": all damage, its Scope nil.
// The prevention effects that apply to such damage are applied, and prevent none of it.
// A rule about the damage of some sources only ("Combat damage that would be dealt by creatures you control can't be prevented") would have them as its Scope,
// with the sources off the battlefield a static ability covers (609.7c); no card has one yet: Check rejects it of a static ability, and the engine panics at it as a resolution creates it.
type DamageCantBePrevented struct{}

func (DamageCantBePrevented) isRulesMod() {} // 615.12, 613.11

// ThisSpellHas returns "This spell has [keywords] as long as [condition]" (Mutual Destruction), or "[This card] has [keywords] as long as [condition]" (Colossal Rattlewurm):
// an ability of a card that grants it keywords that modify how it can be cast, so it functions only on the stack (113.6e), where it applies in layer 6.
// The card in the hand doesn't have them, but its controller may begin to cast it as though it had flash if the condition holds then (601.3d).
// asLongAs is the condition, seen from the card, for the player whose "you" it is: who controls the spell, who would cast it when they begin to (109.5, 601.3d).
// It reads what a [Continuous]'s Objects does.
func ThisSpellHas(keywords KeywordSet, asLongAs func(v View) bool) Static {
	return Static{
		Condition: asLongAs,
		Effect: Continuous{
			Objects: Matching{Filter: ObjectFilter{This: true}},
			Mods:    []Mod{AddKeywords{Keywords: keywords}},
		},
		Zones: NewZoneSet(ZoneStack),
	}
}
