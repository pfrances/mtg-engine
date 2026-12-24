package cards

import "mtg-engine/model"

// clueToken is the Clue token (111.10f): a colorless Clue artifact token with "{2}, Sacrifice this token: Draw a card.".
func clueToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Clue Token", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Clue"),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: model.Generic(2), SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	})
}

// investigate is "investigate": create a Clue token (701.16a).
func investigate(ctx model.Ctx) { ctx.CreateTokens(clueToken(), 1) }
