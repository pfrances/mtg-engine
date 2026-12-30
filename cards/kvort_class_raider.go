package cards

import "mtg-engine/model"

func kVortClassRaider() *model.OracleCard {
	shipAndCreaturesInYourTurn := where(youControl(model.ObjectFilter{}), func(v model.View, o model.Object) bool {
		return v.ActivePlayer() == v.You() && (o.ID == v.Source() || o.Types.Has(model.CardTypeCreature)) // during your turn
	})
	return model.Permanent(face("K'Vort-Class Raider", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: shipAndCreaturesInYourTurn},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof)}},
			}},
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 4, Keywords: keywords(model.KeywordFlying, model.KeywordMenace, model.KeywordHaste), PT: ptBox("K'Vort-Class Raider")})...),
	}))
}
