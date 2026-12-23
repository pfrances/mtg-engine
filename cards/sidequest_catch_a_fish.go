package cards

import "mtg-engine/model"

// "This way" is the card it looked at, which it reveals and puts into its controller's hand; a card that isn't an artifact or a creature, or one they choose to leave, stays on top.
func sidequestCatchAFish() *model.OracleCard {
	sidequest := model.Permanent(face("Sidequest: Catch a Fish", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				top := ctx.LookAtTop(ctx.You(), 1)
				if len(top) == 0 {
					return
				}
				card := ctx.Object(top[0])
				if !card.Types.Has(model.CardTypeArtifact) && !card.Types.Has(model.CardTypeCreature) || !ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutIntoHand}) {
					return
				}
				if len(ctx.PutIntoHand(top...)) == 0 {
					return
				}
				ctx.CreateTokens(foodToken(), 1)
				ctx.Transform(ctx.Source())
			})).Paragraph(1),
		},
	}))
	campsite := model.Permanent(face("Cooking Campsite", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorWhite)),
			model.ActivatedAbility{
				Cost:         model.Cost{Mana: cost(3), Tap: true, SacrificeN: model.SacrificeCost{N: 1, Filter: new(artifact())}},
				SorcerySpeed: true,
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Permanents(creatureYouControl())...)
				}),
			},
		},
	}))
	return model.NonmodalDoubleFaced(sidequest, campsite)
}

// foodToken is a Food: a colorless Food artifact token with "{2}, {T}, Sacrifice this token: You gain 3 life." (111.10b).
func foodToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Food Token", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Food"),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(2), Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.GainLife(3, ctx.You()) }),
			},
		},
	})
}
