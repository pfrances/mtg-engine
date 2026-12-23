package cards

import "mtg-engine/model"

func grandAbolisher() *model.OracleCard {
	return model.Permanent(face("Grand Abolisher", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
				{Mod: model.CastProhibition{
					Spells: func(v model.View, c model.Casting) bool { return c.Active == v.You() && yourOpponentCasts(v, c) },
					Text:   "During your turn, your opponents can't cast spells.",
				}},
				{
					Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature, model.CardTypeEnchantment)}},
					Mod: model.ActivationProhibition{
						Activations: func(v model.View, a model.Activation) bool {
							return a.Active == v.You() && model.AnOpponent().Matches(v, a.Player)
						},
						Text: "During your turn, your opponents can't activate abilities of artifacts, creatures, or enchantments.",
					},
				},
			}}},
		},
	}))
}
