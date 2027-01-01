package cards

import "mtg-engine/model"

func bastPantherGoddess() *model.OracleCard {
	alone := func(v model.View) bool { return len(v.Permanents(creatureYouControl())) < 3 }
	return creatureCard(face("Bast, Panther Goddess", model.CopiableValues{
		Keywords: keywords(model.KeywordReach, model.KeywordTrample, model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.Static{Condition: alone, Effect: model.Continuous{Rules: []model.ScopedRulesMod{
				{Scope: model.Matching{Filter: this()}, Mod: model.CantAttack{}},
				{Scope: model.Matching{Filter: this()}, Mod: model.CantBlock{}},
			}}},
			model.Whenever(model.PlayerAttacks(model.You()), model.On(model.TargetPermanent(attackingCreature()), func(ctx model.Ctx, targets []model.ObjectID) {
				n := len(ctx.Permanents(creatureYouControl()))
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: n, Toughness: n})}}})
			})).Paragraph(3),
		},
	}))
}
