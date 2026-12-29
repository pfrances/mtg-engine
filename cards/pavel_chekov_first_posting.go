package cards

import "mtg-engine/model"

func pavelChekovFirstPosting() *model.OracleCard {
	return model.Permanent(face("Pavel Chekov, First Posting", model.CopiableValues{
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDraw]{
			Text: "If you would draw a card, you may instead choose land or nonland and reveal cards from the top of your library until you reveal a card of the chosen kind. " +
				"Put that card into your hand and put all other cards revealed this way on the bottom of your library in a random order.",
			May:     model.ActionReveal,
			Applies: func(v model.View, e model.ProposedDraw) bool { return e.Player == v.You() },
			Modify:  revealLandOrNonlandInstead,
		}}}}}},
	}))
}

// revealLandOrNonlandInstead has the player choose land or nonland, then reveal until a card of that kind instead of drawing.
func revealLandOrNonlandInstead(r model.Replacing, e model.ProposedDraw) model.ProposedDraw {
	kinds := []model.ObjectFilter{
		{Types: model.NewTypeSet(model.CardTypeLand)},
		{ExcludedTypes: model.NewTypeSet(model.CardTypeLand)},
	}
	kind := r.ChooseOption(e.Player, model.Purpose{Action: model.ActionChooseCardKind}, "land", "nonland")
	e.Instead = &model.RevealUntil{Card: kinds[kind]}
	return e
}
