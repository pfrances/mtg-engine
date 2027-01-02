package cards

import "mtg-engine/model"

func divineVisitation() *model.OracleCard {
	angel := model.CreatureToken(4, 4, model.NewColors(white), "Angel").With(model.KeywordFlying, model.KeywordVigilance)
	return model.Permanent(face("Divine Visitation", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedTokens]{
				Text:    "If one or more creature tokens would be created under your control, that many 4/4 white Angel creature tokens with flying and vigilance are created instead.",
				Applies: func(v model.View, t model.ProposedTokens) bool { return t.Player == v.You() && t.HasCreatures() },
				Modify:  func(_ model.Replacing, t model.ProposedTokens) model.ProposedTokens { return t.CreaturesBecome(angel) },
			}}}}},
		},
	}))
}
