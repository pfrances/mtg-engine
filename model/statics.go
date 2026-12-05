package model

// Statics are the static abilities of a permanent that generate effects while it is on the battlefield, for as long as it has them (604.2, 611.3):
// once it loses its abilities, every one of them stops at once (613.1f).
type Statics struct {
	// Cast are those that permit or prohibit casting spells (601.3): Lurrus, Drannith Magistrate.
	Cast CastRules
	// Abilities are those that give objects keywords or have them lose all abilities (613.1f): Teferi, Mage of Zhalfir's flash, Dress Down.
	Abilities []AbilityEffect
	// Costs are those that change what spells cost (601.2f): Thalia.
	Costs []SpellCostEffect
	// TotalCosts are those that apply to the total cost of spells once it is determined (601.2f): Trinisphere.
	TotalCosts []TotalCostEffect
}

// AbilityEffect is a static ability of a permanent that applies in layer 6 (613.1f), to objects in every zone (611.3a): those Objects reports
// lose all their abilities, if LoseAll, then gain the keywords Add. "Creature cards you own that aren't on the battlefield have flash" adds flash;
// "Creatures lose all abilities" is LoseAll. "As though they had flash" isn't one: see [CastRules].AsThoughFlash.
// Objects reads objects as layers 1 to 5 make them (613.1): the object, and through the view the permanents, of which it must read nothing that
// layer 6 or 7 changes, as abilities and power. It reads no other object off the battlefield, and nothing of the players but who is still
// in the game and whose turn it is, the first of v.Players() ("as long as it's your turn"): not their life, counters, hands or spells cast,
// which the engine doesn't compute the characteristics of the battlefield again for.
type AbilityEffect struct {
	Objects func(v View, o Object) bool
	Add     KeywordSet
	LoseAll bool
}
