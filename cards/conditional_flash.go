package cards

import "mtg-engine/model"

// youControlA is "you control a [permanent that matches]".
func youControlA(f model.ObjectFilter) func(model.View) bool {
	return func(v model.View) bool { return len(v.Permanents(youControl(f))) > 0 }
}

func crashingTide() *model.OracleCard {
	return model.Sorcery(face("Crashing Tide", model.CopiableValues{
		Abilities: []model.Ability{
			model.ThisSpellHas(model.NewKeywordSet(model.KeywordFlash), youControlA(model.ObjectFilter{Subtypes: model.ListOf("Merfolk")})),
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.ReturnToHand(targets...)
				ctx.Draw(1, ctx.You())
			})},
		},
	}))
}

func mutualDestruction() *model.OracleCard {
	sacrifice := creature()
	return model.Sorcery(face("Mutual Destruction", model.CopiableValues{
		AdditionalCost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &sacrifice}},
		Abilities: []model.Ability{
			model.ThisSpellHas(model.NewKeywordSet(model.KeywordFlash), youControlA(model.ObjectFilter{Keywords: model.NewKeywordSet(model.KeywordFlash)})),
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })},
		},
	}))
}

func colossalRattlewurm() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Colossal Rattlewurm", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordTrample),
		Abilities: []model.Ability{
			model.ThisSpellHas(model.NewKeywordSet(model.KeywordFlash), youControlA(model.ObjectFilter{Subtypes: model.ListOf("Desert")})),
		},
	})), "its ability activated from the graveyard, which searches for a Desert card")
}
