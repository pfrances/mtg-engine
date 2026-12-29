package model

// Crew returns "Crew N" (702.122a): "Tap any number of other untapped creatures you control with total power N or greater: This permanent becomes an artifact creature
// until end of turn." [View.Paid] is the creatures that crewed it (702.122c) as it resolves.
func Crew(n int) ActivatedAbility {
	return ActivatedAbility{
		Cost:    Cost{TapPower: PowerCost{Least: n, Filter: &ObjectFilter{Types: NewTypeSet(CardTypeCreature), Another: true, Controller: You()}}},
		Keyword: KeywordCrew,
		Effect: Do(func(ctx Ctx) {
			ctx.Create(UntilEndOfTurn, Continuous{Objects: TheseObjects{ctx.Source()}, Mods: []Mod{AddTypes{NewTypeSet(CardTypeArtifact, CardTypeCreature)}}})
		}),
	}
}
