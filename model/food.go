package model

// FoodToken is the Food token (111.10b): a colorless Food artifact token with "{2}, {T}, Sacrifice this token: You gain 3 life."
// A card that creates one passes it to [Ctx.CreateTokens].
func FoodToken() *OracleCard {
	return Permanent(CopiableValues{
		Name: "Food Token", Types: NewTypeSet(CardTypeArtifact), Subtypes: ListOf("Food"),
		Abilities: []Ability{ActivatedAbility{
			Cost:   Cost{Mana: Generic(2), Tap: true, SacrificeSelf: true},
			Effect: Do(func(ctx Ctx) { ctx.GainLife(3, ctx.You()) }),
		}},
	})
}
