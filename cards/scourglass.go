package cards

import "mtg-engine/model"

func scourglass() *model.OracleCard {
	return model.Permanent(face("Scourglass", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:      model.Cost{Tap: true, SacrificeSelf: true},
				Condition: duringYourUpkeep,
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Destroy(ctx.Permanents(model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeLand)})...)
				}),
			},
		},
	}))
}

// duringYourUpkeep is "during your upkeep".
func duringYourUpkeep(v model.View) bool {
	return v.ActivePlayer() == v.You() && v.Step() == model.StepUpkeep
}
