package cards

import "mtg-engine/model"

func rhonasTheIndomitable() *model.OracleCard {
	unaided := where(this(), func(v model.View, _ model.Object) bool {
		return len(v.Permanents(another(withPowerAtLeast(creatureYouControl(), 4)))) == 0
	})
	return creatureCard(face("Rhonas the Indomitable", model.CopiableValues{
		Keywords: keywords(model.KeywordDeathtouch, model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
				{Scope: model.Matching{Filter: unaided}, Mod: model.CantAttack{}},
				{Scope: model.Matching{Filter: unaided}, Mod: model.CantBlock{}},
			}}},
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2, green)},
				Effect: model.On(model.TargetPermanent(another(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
						model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})},
						model.AddKeywords{Keywords: keywords(model.KeywordTrample)},
					}})
				}),
			},
		},
	}))
}
