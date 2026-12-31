package model

// IncubatorToken is the double-faced Incubator token (111.10i): a colorless Incubator artifact with "{2}: Transform this token.",
// whose back face is a 0/0 colorless Phyrexian artifact creature.
// A card that incubates creates one with its counters (701.53a).
func IncubatorToken() *OracleCard {
	incubator := Permanent(CopiableValues{
		Name: "Incubator Token", Types: NewTypeSet(CardTypeArtifact), Subtypes: ListOf("Incubator"),
		Abilities: []Ability{ActivatedAbility{
			Cost:   Cost{Mana: Generic(2)},
			Effect: Do(func(ctx Ctx) { ctx.Transform(ctx.Source()) }),
		}},
	})
	phyrexian := Permanent(CopiableValues{
		Name: "Phyrexian Token", Types: NewTypeSet(CardTypeArtifact, CardTypeCreature), Subtypes: ListOf("Phyrexian"),
	})
	return NonmodalDoubleFaced(incubator, phyrexian)
}
