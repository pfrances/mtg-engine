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
}

// LayeredEffect is a static ability of a permanent that modifies the characteristics of objects in every zone (611.3a): those Objects reports.
// It has a part in each layer for which it has a value (613.1, 613.4), applied there in order: in layer 4, the card types AddTypes ("is a
// creature in addition to its other types"); in layer 6, LoseAll ("Creatures lose all abilities"), then the keywords AddKeywords ("Creature cards you
// own that aren't on the battlefield have flash"); in layer 7b, the power and toughness SetPT returns for the object ("has base power and
// toughness 1/1"); in layer 7c, ModifyPT ("get +1/+1").
//
// Objects is read in the first layer the effect has a part in, which it then goes on applying to, in the next ones, whatever it does to them
// (613.6); it reads the objects as the layers have made them so far. An effect waits for another of its layer whose application would change its
// existence, what it applies to or what it does to them (613.8a): Objects must not read what a later layer changes, so that what it reads
// is final once those of its own layer have applied. It reads no other object off the battlefield, and nothing of the players but who is still
// in the game and whose turn it is, the first of v.Players() ("as long as it's your turn"): not their life, counters, hands or spells cast,
// which the engine doesn't compute the characteristics of the battlefield again for.
// "As though they had flash" isn't one: see [CastRules].AsThoughFlash.
type LayeredEffect struct {
	Objects     func(v View, o Object) bool
	AddTypes    TypeSet
	LoseAll     bool
	AddKeywords KeywordSet
	SetPT       func(v View, o Object) PT // nil for none; it reads as Objects does
	ModifyPT    PT
}

// PT is a power and a toughness (208.1), or a change to them (613.4c).
type PT struct {
	Power, Toughness int
}
