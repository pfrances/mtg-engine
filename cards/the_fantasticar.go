package cards

import "mtg-engine/model"

func theFantasticar() *model.OracleCard {
	return model.Permanent(face("The Fantasticar", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(noncreature())), model.Do(func(ctx model.Ctx) {
				if !ctx.May(ctx.You(), model.Purpose{}) {
					return
				}
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects{ctx.Source()},
					Mods:    []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)}},
				})
			})).Paragraph(2),
			model.Whenever(model.CastNth(model.You(), 4, noncreature()), model.Do(func(ctx model.Ctx) {
				if !ctx.May(ctx.You(), model.Purpose{Action: model.ActionSacrifice}) {
					return
				}
				if len(ctx.SacrificeChosen(1, this(), ctx.You())) > 0 {
					ctx.CreateTokens(fantasticConstructToken(), 4)
				}
			})).Paragraph(3),
		},
	}))
}

// fantasticConstructToken is a 4/4 colorless Construct artifact creature token with flying and haste.
func fantasticConstructToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Construct Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Construct"),
		Power: 4, Toughness: 4, Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordHaste),
	})
}
