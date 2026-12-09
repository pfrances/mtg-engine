package cards

import "mtg-engine/model"

func vraskaBetrayalsSting() *model.OracleCard {
	return model.Permanent(face("Vraska, Betrayal's Sting", model.CopiableValues{
		Keywords: keywords(model.KeywordCompleated),
		Abilities: []model.Ability{
			model.LoyaltyAbility(0, model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				ctx.LoseLife(1, ctx.You())
				ctx.Proliferate()
			})),
			model.LoyaltyAbility(-2, model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Treasure")}},
					model.LoseAll{},
					model.GrantAbility{Ability: model.ManaAbility{Cost: model.Cost{Tap: true, SacrificeSelf: true}, Kind: model.ManaAbilityKindAnyColor}},
				}})
			})),
			model.LoyaltyAbility(-9, model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
				for _, p := range players {
					if poison := ctx.PoisonCounters(p); poison < 9 {
						ctx.GetCounters(model.CounterKindPoison, 9-poison, p)
					}
				}
			})),
		},
	}))
}
