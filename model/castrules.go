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
// a card holds some about itself (Own), a permanent holds some while it is on the battlefield ([Static]), and a resolving spell or ability creates some
// that last for a while ([Ctx.Create]).

// Casting is a spell a player proposes to cast, as the permissions and prohibitions see it (601.3).
type Casting struct {
	Player PlayerID // who casts it
	// Spell is the card as it would be on the stack, with the choices being considered (601.3a-b): its X counts in Spell.ManaValue().
	Spell Object
	From  Zone // the zone it is cast from (601.2a)
	// AlternativeCost is which alternative cost it is cast for, or 0 for its mana cost (601.2b).
	AlternativeCost AlternativeCostKind
	// Modes are the modes chosen (601.2b, 700.2) and Targets the targets chosen for every instance of the word "target", in order (601.2c);
	// both are nil while the player only may begin to cast the spell (601.3), before they choose them. A rule that reads them must then cover
	// no spell, as some choice may get around it (601.3a): it covers spells for what they target, never for targeting nothing.
	// The legality check (601.2e) and the total cost (601.2f) see them.
	Modes   []int
	Targets []Target
	// Active is whose turn it is, Turn the number of the turn, counted from 1, and Step the step; SorceryTiming reports whether the player could cast a sorcery now (117.1a).
	// Turn tells "a later turn" from this one, as in "after the current turn has ended" (702.185a).
	Active        PlayerID
	Turn          int
	Step          Step
	SorceryTiming bool
}

// CastFilter says which castings a rule covers, seen from the rule's source, whose controller its "you" is.
// It doesn't read the spell's mana value, nor X: a rule says the mana values it covers with a [ManaValues], which the engine solves for X (601.3a).
type CastFilter func(v View, c Casting) bool

// AnySpell is the filter of every casting: "spells", "a spell", or, for a card's own rule, the card itself.
func AnySpell(View, Casting) bool { return true }

// ManaValues says which mana values a rule covers, seen from the rule's source: "4 or greater", "greater than the number of lands that player controls".
// It may read the game, not X.
type ManaValues func(v View, c Casting) Numbers

// Always returns the mana values ns, whatever the game: "with mana value 2 or less" is Always(AtMost(2)).
func Always(ns Numbers) ManaValues { return func(View, Casting) Numbers { return ns } }

// CastRules are what permits or prohibits casting spells (601.3).
type CastRules struct {
	Permissions  []CastPermission
	Prohibitions []CastProhibition
	// AsThoughFlash are "You may cast [spells] as though they had flash" (601.3b).
	AsThoughFlash []AsThoughFlash
	// PlayLands are "You may play lands from [a zone]" (116.2a, 305.1): the other half of "play", whose first half is casting spells. The rules of the game
	// hold the hand's. They are separate from Permissions because a land isn't cast, so none of what a permission says of a spell (cost, timing, X) applies:
	// a land play is a special action, only at sorcery speed, and counts against the land drop (305.2).
	PlayLands []LandPermission
}

// Mods returns the rules as modifications of the rules of the game (613.11), each about every object, as the rules that a [Continuous] holds are.
func (rs *CastRules) Mods() []ScopedRulesMod {
	var mods []ScopedRulesMod
	for _, r := range rs.Permissions {
		mods = append(mods, ScopedRulesMod{Mod: r})
	}
	for _, r := range rs.Prohibitions {
		mods = append(mods, ScopedRulesMod{Mod: r})
	}
	for _, r := range rs.AsThoughFlash {
		mods = append(mods, ScopedRulesMod{Mod: r})
	}
	for _, r := range rs.PlayLands {
		mods = append(mods, ScopedRulesMod{Mod: r})
	}
	return mods
}

// AsThoughFlash is "You may cast [spells] as though they had flash" (601.3b): the spells it covers, [AnySpell] for every spell.
// It is "you" who may, as for a permission. The spell doesn't have flash: it is a rule of the game, not a characteristic (611.2c),
// which a resolution can create for spells that don't exist yet.
type AsThoughFlash struct{ Spells CastFilter }

func (AsThoughFlash) isRulesMod() {}

// LandPermission is "You may play lands from ...": the lands it covers, and from which zone (116.2a, 305.1). It is always "you" who may, as for a [CastPermission].
type LandPermission struct {
	// From is the zone; a hand, a library or a graveyard is "your" one (400.1).
	From Zone
	// Lands is which cards: [AnyCard] for every card, or for what a resolution lets you play, those objects. The Casting it reads has the card as it would be
	// as a land, in the face it is played as (712.9), and no cost. Its Spell is that card, which isn't a spell, as a land never is (305.1).
	// The engine plays only a face that is a land, so a filter needn't say "lands".
	Lands CastFilter
}

func (LandPermission) isRulesMod() {}

// AnyCard is the filter of every card: "lands", for a [LandPermission].
func AnyCard(View, Casting) bool { return true }

// CastPermission is "You may cast ...": the spells it covers, from which zone, and for which cost (601.3). It is always "you" who may:
// the controller of what holds it, or, for a card's Own, the player who would cast it (109.5).
type CastPermission struct {
	// From is the zone; a hand, a library or a graveyard is "your" one (400.1).
	From Zone
	// Spells is which spells: [AnySpell] for every spell, or, for a card's Own, the card itself.
	Spells CastFilter
	// ManaValue is which mana values, with the value chosen for X (202.3e): "with mana value 2 or less" is Always(AtMost(2)); nil is any.
	// The spell's mana value is checked once X is chosen (601.2e): Lurrus allows X = 0 or 1 for a {X}{W} card. 601.3 gives no "consider any choices"
	// for a permission, as 601.3a does for a prohibition; but X = 0 gives the least mana value, so for "N or less", the only kind cards print,
	// "it allows the card with X = 0" and "it allows it with some X" are the same.
	// PROTOTYPE: the engine solves any set as it does a prohibition's, which for "N or greater" or a parity would go past what 601.3 says.
	ManaValue ManaValues
	// Using limits it to the alternative cost of that kind, which the face cast has: "using its warp ability" is [AlternativeCostKindWarp].
	// It names warp or bestow ([AlternativeCostKind] usable). 0 allows the mana cost and the face's own alternative costs.
	Using AlternativeCostKind
	// Instead is the only cost it lets the spell be cast for (118.9): "pay life equal to its mana value rather than pay its mana cost".
	// The card's own costs come through other permissions, as the rules' for the hand. The zero value gives none.
	Instead AlternativeCost
	// PerTurn is how many spells it lets be cast each turn: "Once during each of your turns" is 1; 0 is no limit.
	PerTurn int
	// OnYourTurn limits it to its "you"'s turns: "During each of your turns", "Once during each of your turns".
	// A prohibition has no such field: its filter says "during your turn" (Grand Abolisher).
	OnYourTurn bool
	// AnyMana is "mana of any type can be spent to cast that spell" (609.4b): a rule for paying, stage 5, which comes with the permission.
	AnyMana bool
	// ExileInstead is "If a spell cast this way would be put into a graveyard, exile it instead": a replacement that comes with the permission (614.1a).
	ExileInstead bool
	// Tax is generic mana added to the cost each time, as the commander tax is (903.8): the engine counts the times.
	Tax int
	// AfterTurn limits it to the turns after the one numbered so, counted from 1 like [Casting].Turn: "after the current turn has ended" (702.185a) is the number of the turn it is created in.
	// 0 is no limit.
	AfterTurn int
	// Transformed is "cast this card transformed" (712.8a): it allows the card to be cast with the back face of a nonmodal double-faced card up, and only so.
	// A card's own one is of its front face, and is considered as the back face is cast, though no other rule of the front face is (712.8c-d).
	Transformed bool
}

func (CastPermission) isRulesMod() {}

// OptionalCost is an additional cost the caster may choose to pay as they cast the spell (601.2b), and what paying it allows:
// "You may cast this spell as though it had flash if you pay {2} more to cast it" is {2}, AsThoughFlash (601.3c).
type OptionalCost struct {
	Extra         ManaCost
	AsThoughFlash bool
}

// CastProhibition is "[players] can't cast [spells]" (101.2, 601.3), or "Cast this spell only ...", which prohibits the rest.
// The filter says who can't, as the rule names its players: "your opponents" is one of v.Opponents() casting.
type CastProhibition struct {
	// Spells is which spells: [AnySpell] for every spell.
	Spells CastFilter
	// ManaValue is which mana values, with the value chosen for X (202.3e): "with even mana values" is Always(Even()); nil is any.
	// A player may begin to cast a spell some value of X takes out of it (601.3a).
	ManaValue ManaValues
	// Text is the rule as the card words it, which says why a spell can't be cast; a card must give it.
	Text string
}

func (CastProhibition) isRulesMod() {}

// Until is how long an effect a resolving spell or ability creates lasts (611.2a): until a point, and for as long as a condition holds if it has one (611.2b).
// "Your" in a point is the controller of what resolves.
type Until struct {
	Point UntilPoint
	// Condition is what "for as long as" says (611.2b): the effect applies only while it holds, which is asked as the source and the controller of the ability that resolves see the game,
	// and ends the moment it doesn't, for good. If it is false as the effect would begin, it does nothing. nil for none.
	Condition func(v View) bool
}

// UntilPoint is the moment an [Until] ends an effect at, if its condition doesn't end it first.
type UntilPoint int

const (
	// UntilPointEndOfTurn is "this turn": the cleanup step (514.2).
	UntilPointEndOfTurn UntilPoint = iota + 1
	// UntilPointEndOfYourNextTurn is "Until the end of your next turn".
	UntilPointEndOfYourNextTurn
	// UntilPointEndOfGame is no point at all: an effect about given objects ends of itself once they change zones (400.7), which is "for as long as it remains exiled",
	// and one with a condition ends when it doesn't hold.
	UntilPointEndOfGame
)

var (
	// UntilEndOfTurn is "this turn".
	UntilEndOfTurn = Until{Point: UntilPointEndOfTurn} //nolint:gochecknoglobals // a value of a struct type, which Go can't declare const; read-only
	// UntilEndOfYourNextTurn is "Until the end of your next turn".
	UntilEndOfYourNextTurn = Until{Point: UntilPointEndOfYourNextTurn} //nolint:gochecknoglobals // a value of a struct type, which Go can't declare const; read-only
	// UntilEndOfGame is the duration of an effect that is about [TheseObjects], which ends once they change zones: "for as long as it remains exiled".
	UntilEndOfGame = Until{Point: UntilPointEndOfGame} //nolint:gochecknoglobals // a value of a struct type, which Go can't declare const; read-only
)

// AsLongAs is "for as long as [condition]" (611.2b): see [Until].Condition.
func AsLongAs(condition func(v View) bool) Until {
	return Until{Point: UntilPointEndOfGame, Condition: condition}
}

// TotalCostEffect applies to the total cost of a spell once it is determined (601.2f): "each spell that would cost less than three mana to cast costs three mana".
// Spells says which castings, as for a [SpellCostEffect]; Minimum is the mana value the total cost is raised to with generic mana.
type TotalCostEffect struct {
	Spells  CostFilter
	Minimum int
}

// IsOpponent reports whether the player is one of your opponents.
func IsOpponent(v View, p PlayerID) bool { return slices.Contains(v.Opponents(), p) }
