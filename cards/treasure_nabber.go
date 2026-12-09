package cards

import "mtg-engine/model"

// Whenever an opponent taps an artifact for mana, gain control of that artifact until the end of your next turn.
func treasureNabber() *model.OracleCard {
	return model.Permanent(face("Treasure Nabber", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.TapsForMana(model.AnOpponent(), model.A(artifact())), model.DoThat(func(ctx model.Ctx, taps model.List[model.TappedForMana]) {
				for tap := range taps.All {
					ctx.Create(model.UntilEndOfYourNextTurn, model.Continuous{Objects: model.TheseObjects{tap.Permanent}, Mods: []model.Mod{model.GainControl{}}})
				}
			})).Paragraph(1),
		},
	}))
}
