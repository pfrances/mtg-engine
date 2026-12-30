package cards

import "mtg-engine/model"

func panharmonicon() *model.OracleCard {
	artifactOrCreature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)}
	return model.Permanent(face("Panharmonicon", model.CopiableValues{
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
			{Scope: model.Matching{Filter: youControl(model.ObjectFilter{})}, Mod: model.AdditionalTriggerOnEntering{Entering: artifactOrCreature}},
		}}}},
	}))
}
