package model

import "slices"

// PROTOTYPE (explore/cast-pipeline): whether a player can cast a spell is a pipeline, one stage for each question, in this order:
//
//  1. permissions: some rule or effect lets them cast it, from the zone it is in, for some cost (601.3);
//  2. timing: it is a time they may cast it: as a sorcery, or any time if the spell is an instant or has flash (117.1a, 702.8a),
//     which it reads off the spell as it reads its types, or if a rule lets them cast it as though it had flash (601.3b-c);
//  3. prohibitions: nothing says they can't, and "can't" wins over "can" (101.2, 601.3);
//  4. cost: the total cost, then what applies to the total cost itself (601.2f);
//  5. payment: what mana can pay it (601.2g-h).
//
// Stages 1 to 3 read the same three kinds of rules, [CastRules]. The rules of the game hold some (casting from the hand, the commander),
// a card holds some about itself (Own), a permanent holds some while it is on the battlefield (Static), and a resolving spell or ability creates some
// that last for a while ([Ctx.Allow]).

// Casting is a spell a player proposes to cast, as the permissions and prohibitions see it (601.3).
type Casting struct {
	Player PlayerID // who casts it
	// Spell is the card as it would be on the stack, with the choices being considered (601.3a-b): its X counts in Spell.ManaValue().
	Spell Object
	From  Zone   // the zone it is cast from (601.2a)
	Cost  string // the alternative cost it is cast for, or "" for its mana cost (601.2b)
	// Active is whose turn it is and Step the step; SorceryTiming reports whether the player could cast a sorcery now (117.1a).
	Active        PlayerID
	Step          Step
	SorceryTiming bool
}

// CastFilter says which castings a rule covers, seen from the rule's source, whose controller its "you" is.
// It doesn't read the spell's mana value, nor X: a rule says the mana values it covers with a [ManaValues], which the engine solves for X (601.3a).
type CastFilter func(v View, c Casting) bool

// ManaValues says which mana values a rule covers, seen from the rule's source: "4 or greater", "greater than the number of lands that player controls".
// It may read the game, not X.
type ManaValues func(v View, c Casting) Numbers

// CastRules are what permits or prohibits casting spells (601.3).
type CastRules struct {
	Permissions  []CastPermission
	Prohibitions []CastProhibition
	// AsThoughFlash are "You may cast [spells] as though they had flash" (601.3b): the spells it covers; nil is every spell.
	// It is "you" who may, as for a permission. The spell doesn't have flash: it is a rule of the game, not a characteristic (611.2c),
	// which a resolution can create for spells that don't exist yet.
	AsThoughFlash []CastFilter
}

// CastPermission is "You may cast ...": the spells it covers, from which zone, and for which cost (601.3). It is always "you" who may:
// the controller of what holds it, or, for a card's Own, the player who would cast it (109.5).
type CastPermission struct {
	// From is the zone; a hand, a library or a graveyard is "your" one (400.1).
	From Zone
	// Spells is which spells; nil is every spell, or, for a card's Own, the card itself.
	Spells CastFilter
	// ManaValue is which mana values, with the value chosen for X (202.3e): "with mana value 2 or less" is AtMost(2); nil is any.
	// The spell's mana value is checked once X is chosen (601.2e): Lurrus allows X = 0 or 1 for a {X}{W} card. 601.3 gives no "consider any choices"
	// for a permission, as 601.3a does for a prohibition; but X = 0 gives the least mana value, so for "N or less", the only kind cards print,
	// "it allows the card with X = 0" and "it allows it with some X" are the same.
	// PROTOTYPE: the engine solves any set as it does a prohibition's, which for "N or greater" or a parity would go past what 601.3 says.
	ManaValue ManaValues
	// Using limits it to one alternative cost, which another permission gives or the card has: "using its warp ability" is WarpCost.
	// "" allows the mana cost and the card's alternative costs.
	Using string
	// Instead is the only cost it lets the spell be cast for (118.9): "pay life equal to its mana value rather than pay its mana cost".
	// The card's own costs come through other permissions, as the rules' for the hand.
	Instead *GrantedCost
	// PerTurn is how many spells it lets be cast each turn: "Once during each of your turns" is 1; 0 is no limit.
	PerTurn int
	// AnyMana is "mana of any type can be spent to cast that spell" (609.4b): a rule for paying, stage 5, which comes with the permission.
	AnyMana bool
	// ExileInstead is "If a spell cast this way would be put into a graveyard, exile it instead": a replacement that comes with the permission (614.1a).
	ExileInstead bool
	// Tax is generic mana added to the cost each time, as the commander tax is (903.8): the engine counts the times.
	Tax int
}

// GrantedCost is an alternative cost a permission gives (118.9), which may depend on the spell: Bolas's Citadel's life equal to its mana value.
type GrantedCost struct {
	Name string
	Of   func(spell Object) Cost
}

// KeywordGrant is a static ability of a permanent that gives objects keywords, in every zone (613.1f, 611.3a):
// "Creature cards you own that aren't on the battlefield have flash". "As though they had flash" isn't one: see [CastRules].AsThoughFlash.
// Objects reads objects as layers 1 to 5 make them (613.1): the object, and through the view the permanents, of which it must read nothing that
// layer 6 or 7 changes, as abilities and power. It reads no other object off the battlefield, and nothing of the players but who is still
// in the game and whose turn it is, the first of v.Players() ("as long as it's your turn"): not their life, counters, hands or spells cast,
// which the engine doesn't compute the characteristics of the battlefield again for.
type KeywordGrant struct {
	Objects  func(v View, o Object) bool
	Keywords KeywordSet
}

// AbilityLoss is a static ability of a permanent that has objects lose all their abilities (613.1f): "Creatures lose all abilities".
// Objects reads objects as [KeywordGrant].Objects does.
type AbilityLoss struct {
	Objects func(v View, o Object) bool
}

// OptionalCost is an additional cost the caster may choose to pay as they cast the spell (601.2b), and what paying it allows:
// "You may cast this spell as though it had flash if you pay {2} more to cast it" is {2}, AsThoughFlash (601.3c).
type OptionalCost struct {
	Extra         ManaCost
	AsThoughFlash bool
}

// CastProhibition is "[players] can't cast [spells]" (101.2, 601.3), or "Cast this spell only ...", which prohibits the rest.
// The filter says who can't, as the rule names its players: "your opponents" is one of v.Opponents() casting.
type CastProhibition struct {
	// Spells is which spells; nil is every spell.
	Spells CastFilter
	// ManaValue is which mana values, with the value chosen for X (202.3e): "with even mana values" is Even(); nil is any.
	// A player may begin to cast a spell some value of X takes out of it (601.3a).
	ManaValue ManaValues
	// Text is the rule as the card words it, which says why a spell can't be cast.
	Text string
}

// Until is how long rules created by a resolving spell or ability last (611.2a).
type Until int

const (
	// UntilEndOfTurn is "this turn".
	UntilEndOfTurn Until = iota + 1
	// UntilEndOfYourNextTurn is "Until the end of your next turn".
	UntilEndOfYourNextTurn
	// UntilObjectsChange lasts as long as the game: rules about given objects end of themselves once they change zones (400.7),
	// which is "for as long as it remains exiled".
	UntilObjectsChange
)

// TotalCostEffect applies to the total cost of a spell once it is determined (601.2f): "each spell that would cost less than three mana to cast costs three mana".
// Spells says which castings, as for a [SpellCostEffect]; Minimum is the mana value the total cost is raised to with generic mana.
type TotalCostEffect struct {
	Spells  CastFilter
	Minimum int
}

// IsOpponent reports whether the player is one of your opponents.
func IsOpponent(v View, p PlayerID) bool { return slices.Contains(v.Opponents(), p) }
