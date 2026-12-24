package cards

import "mtg-engine/model"

func megrim() *model.OracleCard {
	return model.Permanent(face("Megrim", model.CopiableValues{
		Abilities: []model.Ability{model.WheneverThat(model.Discards(model.AnOpponent(), model.A(model.ObjectFilter{})), model.DoThat(func(ctx model.Ctx, discarded model.List[model.Discarded]) {
			for d := range discarded.All {
				ctx.Damage(ctx.Source(), 2, model.RecipientPlayer(d.Player))
			}
		})).Paragraph(1)},
	}))
}
