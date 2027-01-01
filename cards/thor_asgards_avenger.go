package cards

import "mtg-engine/model"

func thorAsgardsAvenger() *model.OracleCard {
	return creatureCard(face("Thor, Asgard's Avenger", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDamage]{
				Text: "If another source you control would deal damage to an opponent or a permanent an opponent controls, it deals that much damage plus 1 instead.",
				Applies: func(v model.View, d model.ProposedDamage) bool {
					if d.Source == v.Source() || v.Object(d.Source).Controller != v.You() {
						return false
					}
					if id, ok := d.To.Object(); ok {
						return model.AnOpponent().Matches(v, v.Object(id).Controller)
					}
					p, _ := d.To.Player()
					return model.AnOpponent().Matches(v, p)
				},
				Modify: func(_ model.Replacing, d model.ProposedDamage) model.ProposedDamage {
					d.Amount++
					return d
				},
			}}}}},
		},
	}))
}
