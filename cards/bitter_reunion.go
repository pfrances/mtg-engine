package cards

import "mtg-engine/model"

func bitterReunion() *model.OracleCard {
	return model.Permanent(face("Bitter Reunion", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(mayDiscardThenDraw(2))).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1), SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) {
					gainUntilEndOfTurn(ctx, model.KeywordHaste, ctx.Permanents(creatureYouControl())...)
				}),
			},
		},
	}))
}
