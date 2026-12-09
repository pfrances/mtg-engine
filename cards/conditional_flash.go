package cards

import "mtg-engine/model"

// youControlA is "you control a [permanent that matches]".
func youControlA(f model.ObjectFilter) func(model.View) bool {
	return func(v model.View) bool { return len(v.Permanents(youControl(f))) > 0 }
}

// This spell has flash as long as you control a Merfolk.
// Return target creature to its owner's hand.
// Draw a card.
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

// This spell has flash as long as you control a permanent with flash.
// As an additional cost to cast this spell, sacrifice a creature.
// Destroy target creature.
func mutualDestruction() *model.OracleCard {
	sacrifice := creature()
	return model.Sorcery(face("Mutual Destruction", model.CopiableValues{
		AdditionalCost: model.Cost{Sacrifice: &sacrifice},
		Abilities: []model.Ability{
			model.ThisSpellHas(model.NewKeywordSet(model.KeywordFlash), youControlA(model.ObjectFilter{Keywords: model.NewKeywordSet(model.KeywordFlash)})),
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })},
		},
	}))
}

// Colossal Rattlewurm has flash as long as you control a Desert.
// Trample
// {1}{G}, Exile this card from your graveyard: Search your library for a Desert card, put it onto the battlefield tapped, then shuffle.
func colossalRattlewurm() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Colossal Rattlewurm", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordTrample),
		Abilities: []model.Ability{
			model.ThisSpellHas(model.NewKeywordSet(model.KeywordFlash), youControlA(model.ObjectFilter{Subtypes: model.ListOf("Desert")})),
		},
	})), "its ability activated from the graveyard, which searches for a Desert card")
}
