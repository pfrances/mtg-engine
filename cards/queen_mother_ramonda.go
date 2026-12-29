package cards

import "mtg-engine/model"

func queenMotherRamonda() *model.OracleCard {
	small := where(creature(), func(v model.View, o model.Object) bool { return o.Power <= 2 && youreTheMonarch(v) })
	return model.Permanent(face("Queen Mother Ramonda", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(becomeMonarch)).Paragraph(1),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: small}, Mod: model.CantAttackYou{OnlyPlayer: true}}}}},
		},
	}))
}
