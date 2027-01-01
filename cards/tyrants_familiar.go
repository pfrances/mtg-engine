package cards

import "mtg-engine/model"

func tyrantsFamiliar() *model.OracleCard {
	strike := model.WheneverThat(model.Attacks(model.This()), func(attacks model.List[model.AttackerDeclared]) model.Effect {
		attack, _ := attacks.First()
		return model.On(model.TargetPermanent(controlledBy(attack.Defending, creature())), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Damage(ctx.Source(), 7, model.RecipientObjects(targets...)...)
		})
	})
	return creatureCard(face("Tyrant's Familiar", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordHaste),
		Abilities: []model.Ability{
			model.Static{Condition: youControlYourCommander, Effect: model.Continuous{
				Objects: model.Matching{Filter: this()},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})},
					model.GrantAbility{Ability: strike},
				},
			}},
		},
	}))
}
