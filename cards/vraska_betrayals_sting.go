package cards

import "mtg-engine/model"

// Compleated ({B/P} can be paid with {B} or 2 life. If life was paid, this planeswalker enters with two fewer loyalty counters.)
// 0: You draw a card and lose 1 life. Proliferate.
// −2: Target creature becomes a Treasure artifact with "{T}, Sacrifice this artifact: Add one mana of any color" and loses all other card types and abilities.
// −9: If target player has fewer than nine poison counters, they get a number of poison counters equal to the difference.
func vraskaBetrayalsSting() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Vraska, Betrayal's Sting", ManaCost: model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorBlack: 1}, Phyrexian: model.Mana{model.ColorBlack: 1}},
		Oracle: "Compleated ({B/P} can be paid with {B} or 2 life. If life was paid, this planeswalker enters with two fewer loyalty counters.)\n" +
			"0: You draw a card and lose 1 life. Proliferate.\n" +
			"−2: Target creature becomes a Treasure artifact with \"{T}, Sacrifice this artifact: Add one mana of any color\" and loses all other card types and abilities.\n" +
			"−9: If target player has fewer than nine poison counters, they get a number of poison counters equal to the difference.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker),
		Subtypes: model.ListOf("Vraska"), Keywords: keywords(model.KeywordCompleated), Loyalty: 6,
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
			model.LoyaltyAbility(-9, model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, players []model.PlayerID) {
				for _, p := range players {
					if poison := ctx.PoisonCounters(p); poison < 9 {
						ctx.GetCounters(model.CounterKindPoison, 9-poison, p)
					}
				}
			})),
		},
	})
}
