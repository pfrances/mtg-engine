package cards

import "mtg-engine/model"

func kvortClassRaider() *model.OracleCard {
	shipAndCreatures := where(youControl(model.ObjectFilter{}), func(v model.View, o model.Object) bool {
		return o.ID == v.Source() || o.Types.Has(model.CardTypeCreature)
	})
	return model.Permanent(face("K'Vort-Class Raider", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Static{Condition: duringYourTurn, Effect: model.Continuous{
				Objects: model.Matching{Filter: shipAndCreatures},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof)}},
			}},
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 4, Keywords: keywords(model.KeywordFlying, model.KeywordMenace, model.KeywordHaste), PT: ptBox("K'Vort-Class Raider")})...),
	}))
}
