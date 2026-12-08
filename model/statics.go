package model

// Statics are the static abilities of a permanent that generate effects while it is on the battlefield, for as long as it has them (604.2, 611.3):
// once it loses its abilities, every one of them stops at once (613.1f).
type Statics struct {
	// Cast are those that permit or prohibit casting spells (601.3): Lurrus, Drannith Magistrate.
	Cast CastRules
	// Layered are those that modify the characteristics of objects, each in the layers it has a part in (613.1, 613.6): Opalescence's type and
	// power and toughness, Dress Down's removal of abilities, Glorious Anthem's +1/+1.
	Layered []LayeredEffect
	// Costs are those that change what spells cost (601.2f): Thalia.
	Costs []SpellCostEffect
	// TotalCosts are those that apply to the total cost of spells once it is determined (601.2f): Trinisphere.
	TotalCosts []TotalCostEffect
	// Replacements are those that replace zone changes, of any object (614.1): "If a card would be put into a graveyard from anywhere, exile it instead".
	Replacements []Replacement
	// CounterReplacements are those that replace counters being put on a permanent or player (122.6): Vorinclex's "put twice that many of each of those kinds of counters".
	CounterReplacements []EventReplacement[ProposedCounters]
	// ProliferateReplacements are those that replace a player proliferating (701.34): Tekuthal's "proliferate twice instead".
	ProliferateReplacements []EventReplacement[ProposedProliferate]
	// NoMaximumHandSize is "You have no maximum hand size" (402.2): a continuous effect that affects a game rule rather than objects (613.11), on the controller of the permanent.
	NoMaximumHandSize bool
}

// LayeredEffect is a static ability of a permanent that modifies the characteristics of objects in every zone (611.3a): those Objects reports.
// It has a part in each layer some of its Mods are in (613.1, 613.4, 613.6), applied there in the order of the list: Opalescence's [SetTypes] in layer 4 and its
// [SetPT] in layer 7b, Dress Down's [LoseAll] in layer 6, Glorious Anthem's [ModifyPT] in layer 7c.
//
// Objects is read in the first layer the effect has a part in, which it then goes on applying to, in the next ones, whatever it does to them
// (613.6); it reads the objects as the layers have made them so far. An effect waits for another of its layer whose application would change its
// existence, what it applies to or what it does to them (613.8a): Objects must not read what a later layer changes, so that what it reads
// is final once those of its own layer have applied. It reads no other object off the battlefield, and nothing of the players but who is still
// in the game and whose turn it is, the first of v.Players() ("as long as it's your turn"): not their life, counters, hands or spells cast,
// which the engine doesn't compute the characteristics of the battlefield again for. A [Dynamic] value of a Mod reads the same.
// "As though they had flash" isn't one: see [CastRules].AsThoughFlash.
type LayeredEffect struct {
	Objects func(v View, o Object) bool
	Mods    []Mod
}

// PT is a power and a toughness (208.1), or a change to them (613.4c).
type PT struct {
	Power, Toughness int
}

// SelfGrant is an ability of a card that gives itself keywords as long as a condition holds: "This spell has flash as long as you control a Merfolk".
// It grants the object it is on another ability, which restricts or modifies how that object can be cast, so it functions only on the stack (113.6e), and on the
// battlefield for a permanent card (113.6), where it is a static ability that is lost with the others (604.2, 613.1f). It applies in layer 6 as a [LayeredEffect] does.
// The card in the hand doesn't have the keywords, but its controller may begin to cast it as though it had flash if the condition holds then (601.3d).
type SelfGrant struct {
	Keywords KeywordSet
	// AsLongAs is the condition, seen from the card, for the player whose "you" it is: who controls it on the stack or the battlefield,
	// who would cast it when they begin to (109.5, 601.3d). It reads the battlefield as a [LayeredEffect]'s Objects does.
	AsLongAs func(v View) bool
}
