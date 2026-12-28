package cards

import "mtg-engine/model"

func mutavault() *model.OracleCard {
	return model.Permanent(face("Mutavault", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1)},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{
						model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)},
						model.AddSubtypes{Subtypes: model.ListOf(model.CreatureTypes()...)},
						model.SetPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})},
					}})
				}),
			},
		},
	}))
}
