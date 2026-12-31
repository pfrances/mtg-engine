package cards

import "mtg-engine/model"

func serraAvenger() *model.OracleCard {
	return model.Permanent(face("Serra Avenger", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance),
		Own: model.CastRules{Prohibitions: []model.CastProhibition{{
			Spells: func(v model.View, c model.Casting) bool {
				return v.ActivePlayer() == c.Player && v.TurnsTaken(c.Player) <= 3
			},
			Text: "You can't cast Serra Avenger during your first, second, or third turns of the game.",
		}}},
	}))
}
