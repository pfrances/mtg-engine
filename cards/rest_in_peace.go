package cards

import "mtg-engine/model"

func restInPeace() *model.OracleCard {
	return model.Permanent(face("Rest in Peace", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				var cards []model.ObjectID
				for _, p := range ctx.Players() {
					cards = append(cards, ctx.Graveyard(p, model.ObjectFilter{})...)
				}
				ctx.Exile(cards...)
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text:    "If a card or token would be put into a graveyard from anywhere, exile it instead.",
				Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneGraveyard },
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneExile
					return m
				},
			}}}}},
		},
	}))
}
