package cards

import "mtg-engine/model"

// Other Myr creatures you control get +1/+1.
// {1}, {T}: Untap each other Myr you control.
func myrGalvanizer() *model.OracleCard {
	myr := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Myr")}
	return model.Permanent(model.CopiableValues{
		Name: "Myr Galvanizer", ManaCost: cost(3), Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Myr"), Power: 2, Toughness: 2,
		Oracle: "Other Myr creatures you control get +1/+1.\n{1}, {T}: Untap each other Myr you control.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(youControl(myr))},
				Mods:    []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}},
			}},
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(1), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Untap(ctx.Permanents(another(youControl(myr)))...) }),
			},
		},
	})
}
