package model

import "slices"

// Squad returns the cost of "Squad [cost]" (702.157a), an optional cost of the card paid any number of times; [SquadCopies] is the ability linked to it.
func Squad(cost ManaCost) OptionalCost {
	return OptionalCost{Extra: cost, Kind: OptionalCostKindSquad, AnyNumber: true}
}

// SquadCopies returns the triggered ability of squad (702.157a), whose words are "When this creature enters, if its squad cost was paid,
// create a token that's a copy of it for each time its squad cost was paid".
func SquadCopies() TriggeredAbility {
	paid := func(v View) int { return v.Object(v.Source()).OptionalPaid.Squad }
	enters := Enters(This()).If(func(v View, _ List[EnteredZone]) bool { return paid(v) > 0 })
	return keywordTrigger(KeywordSquad, Whenever(enters, Do(func(ctx Ctx) {
		ctx.CreateTokenCopies(ctx.Source(), nil, slices.Repeat([]PlayerID{ctx.You()}, paid(ctx))...)
	})))
}
