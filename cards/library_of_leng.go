package cards

import "mtg-engine/model"

func libraryOfLeng() *model.OracleCard {
	return model.Permanent(face("Library of Leng", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{Players: model.You()}}}}},
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "If an effect causes you to discard a card, discard it, but you may put it on top of your library instead of into your graveyard.",
				May:  model.ActionPutDiscardOnTop,
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.Discard == model.DiscardCauseEffect && m.To == model.ZoneGraveyard && v.Object(m.Object).Owner == v.You()
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To, m.Position = model.ZoneLibrary, model.LibraryPositionTop
					return m
				},
			}}}}},
		},
	}))
}
