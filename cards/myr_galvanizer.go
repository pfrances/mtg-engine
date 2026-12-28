package cards

import "mtg-engine/model"

func myrGalvanizer() *model.OracleCard {
	myr := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Myr")}
	return model.Permanent(face("Myr Galvanizer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(youControl(myr))},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(1), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Untap(ctx.Permanents(another(youControl(myr)))...) }),
			},
		},
	}))
}
