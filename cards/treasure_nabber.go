package cards

import "mtg-engine/model"

// Whenever an opponent taps an artifact for mana, gain control of that artifact until the end of your next turn.
func treasureNabber() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Treasure Nabber", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}, Generic: 2},
		Oracle: "Whenever an opponent taps an artifact for mana, gain control of that artifact until the end of your next turn.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Goblin", "Rogue"), Power: 3, Toughness: 2,
		Triggered: []model.TriggeredAbility{
			model.WheneverThat(model.TapsForMana(model.AnOpponent(), model.A(artifact())), model.DoThat(func(ctx model.Ctx, taps model.List[model.TappedForMana]) {
				for tap := range taps.All {
					ctx.Create(model.UntilEndOfYourNextTurn, model.Continuous{Objects: model.TheseObjects{tap.Permanent}, Mods: []model.Mod{model.GainControl{}}})
				}
			})).Paragraph(1),
		},
	})
}
