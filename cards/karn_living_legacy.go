package cards

import "mtg-engine/model"

func karnLivingLegacy() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Karn, Living Legacy", model.CopiableValues{
		Abilities: []model.Ability{
			model.LoyaltyAbility(-7, model.Do(func(ctx model.Ctx) { ctx.GetEmblem(ctx.You(), karnLivingLegacyEmblem()) })),
		},
	})), "the Powerstone token of its +1, whose mana is restricted (106.6)", "its −1: no ability yet has its controller pay any amount of mana as it resolves")
}

func karnLivingLegacyEmblem() model.Emblem {
	const text = "Tap an untapped artifact you control: This emblem deals 1 damage to any target."
	tapped := artifact()
	return model.NewEmblem(text, model.ActivatedAbility{
		Cost: model.Cost{TapUntapped: model.NamedCost{N: 1, Filter: &tapped}},
		Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
			ctx.Damage(ctx.Source(), 1, targets...)
		}),
	})
}
