package cards

import "mtg-engine/model"

// Other Myr creatures you control get +1/+1.
// {1}, {T}: Untap each other Myr you control.
func myrGalvanizer() *model.OracleCard {
	myr := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Myr")}
	return model.Permanent(face("Myr Galvanizer", model.CopiableValues{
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
	}))
}
