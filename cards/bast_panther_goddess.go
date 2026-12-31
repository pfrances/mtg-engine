package cards

import "mtg-engine/model"

func bastPantherGoddess() *model.OracleCard {
	alone := where(this(), func(v model.View, _ model.Object) bool { return len(v.Permanents(creatureYouControl())) < 3 })
	return creatureCard(face("Bast, Panther Goddess", model.CopiableValues{
		Keywords: keywords(model.KeywordReach, model.KeywordTrample, model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
				{Scope: model.Matching{Filter: alone}, Mod: model.CantAttack{}},
				{Scope: model.Matching{Filter: alone}, Mod: model.CantBlock{}},
			}}},
			model.Whenever(model.PlayerAttacks(model.You()), model.On(model.TargetPermanent(attackingCreature()), func(ctx model.Ctx, targets []model.ObjectID) {
				n := len(ctx.Permanents(creatureYouControl()))
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: n, Toughness: n})}}})
			})).Paragraph(3),
		},
	}))
}
