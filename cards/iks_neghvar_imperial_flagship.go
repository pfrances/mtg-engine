package cards

import "mtg-engine/model"

func iksNeghVarImperialFlagship() *model.OracleCard {
	return model.Permanent(face("I.K.S. Negh'Var, Imperial Flagship", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: klingonOrWarrior(youControl(model.ObjectFilter{}))},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordVigilance)}},
			}},
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 10, Keywords: keywords(model.KeywordFlying, model.KeywordVigilance), PT: ptBox("I.K.S. Negh'Var, Imperial Flagship")})...),
	}))
}
