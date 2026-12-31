package cards

import "mtg-engine/model"

func goddricCloakedReveler() *model.OracleCard {
	celebration := func(v model.View, _ model.Object) bool { return v.PermanentsEntered(youControl(nonland())) >= 2 }
	firebreath := model.ActivatedAbility{Cost: model.Cost{Mana: cost(0, red)}, Effect: model.Do(func(ctx model.Ctx) {
		ctx.Create(model.UntilEndOfTurn, model.Continuous{
			Objects: model.TheseObjects(ctx.Permanents(youControl(dragon()))),
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
		})
	})}
	return creatureCard(face("Goddric, Cloaked Reveler", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: where(this(), celebration)}, Mods: []model.Mod{
				model.SetCreatureTypes{Types: model.Fixed(model.ListOf(subtypeDragon))},
				model.SetPT{PT: model.Fixed(model.PT{Power: 4, Toughness: 4})},
				model.AddKeywords{Keywords: keywords(model.KeywordFlying)},
				model.GrantAbility{Ability: firebreath},
			}}},
		},
	}))
}
