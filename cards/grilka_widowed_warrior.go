package cards

import "mtg-engine/model"

func grilkaWidowedWarrior() *model.OracleCard {
	treasures := model.WheneverThat(model.DealCombatDamage(model.A(this()), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
		return model.Do(func(ctx model.Ctx) {
			n := 0
			for d := range dealt.All {
				n += d.Amount
			}
			ctx.CreateTokensAs(model.Entering{Tapped: true}, model.TreasureToken(), n)
		})
	})
	return model.Permanent(face("Grilka, Widowed Warrior", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(anOpponentControls(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.GainControl{}}})
				ctx.Untap(targets...)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordTrample, model.KeywordHaste)},
					model.GrantAbility{Ability: treasures},
				}})
			})).Paragraph(1),
		},
	}))
}
