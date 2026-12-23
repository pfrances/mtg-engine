package cards

import "mtg-engine/model"

func lurrusOfTheDreamDen() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Lurrus of the Dream-Den", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordLifelink),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneGraveyard, PerTurn: 1, OnYourTurn: true,
				Spells:    func(_ model.View, c model.Casting) bool { return c.Spell.Types.IsPermanent() },
				ManaValue: model.Always(model.AtMost(2)),
			}}}}},
		},
	})), "its companion ability (702.139a): the engine has no companion")
}
