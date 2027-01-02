package cards

import "mtg-engine/model"

func brazenBorrower() *model.OracleCard {
	borrower := model.Permanent(face("Brazen Borrower", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash, model.KeywordFlying),
		Abilities: []model.Ability{
			// "This creature can block only creatures with flying": those without can't be blocked by it (509.1b).
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), ExcludedKeywords: keywords(model.KeywordFlying)}},
				Mod:   model.CantBeBlocked{By: model.ObjectFilter{This: true}},
			}}}},
		},
	}))
	theft := model.Instant(face("Petty Theft", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(anOpponentControls(nonland())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.ReturnToHand(targets...)
			})},
		},
	}))
	return model.Adventurer(borrower, theft)
}
