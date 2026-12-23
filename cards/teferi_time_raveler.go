package cards

import "mtg-engine/model"

func sorcerySpell(_ model.View, c model.Casting) bool {
	return c.Spell.Types.Has(model.CardTypeSorcery)
}

func teferiTimeRaveler() *model.OracleCard {
	return model.Permanent(face("Teferi, Time Raveler", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return yourOpponentCasts(v, c) && !c.SorceryTiming },
				Text:   "Each opponent can cast spells only any time they could cast a sorcery.",
			}}}}},
			model.LoyaltyAbility(1, model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilYourNextTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: sorcerySpell}}}})
			})),
			model.LoyaltyAbility(-3, model.On(model.UpTo(1, model.TargetPermanent(model.ObjectFilter{
				Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature, model.CardTypeEnchantment),
			})), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.ReturnToHand(targets...)
				ctx.Draw(1, ctx.You())
			})),
		},
	}))
}
