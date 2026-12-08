package cards

import "mtg-engine/model"

// landerToken is the Lander token (111.10u): a colorless Lander artifact token with
// "{2}, {T}, Sacrifice this token: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle."
// A card that creates one passes it to ctx.CreateTokens.
func landerToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Lander Token", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Lander"),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.Generic(2), Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) {
					if land, ok := ctx.Search(ctx.You(), basicLand()); ok {
						ctx.PutOntoBattlefieldTapped(land)
					}
					ctx.Shuffle(ctx.You()) // 701.24a: even a search that finds nothing
				}),
			},
		},
	})
}

// createLander is "create a Lander token".
func createLander(ctx model.Ctx) { ctx.CreateTokens(landerToken(), 1) }
