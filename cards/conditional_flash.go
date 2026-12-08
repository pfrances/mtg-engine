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
	return model.Sorcery(model.CopiableValues{
		Name: "Crashing Tide", ManaCost: mana(2, model.ColorBlue),
		SelfGrants: []model.SelfGrant{{Keywords: model.NewKeywordSet(model.KeywordFlash), AsLongAs: youControlA(model.ObjectFilter{Subtypes: model.ListOf("Merfolk")})}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.ReturnToHand(targets...)
				ctx.Draw(1, ctx.You())
			})},
		},
	})
}

// This spell has flash as long as you control a permanent with flash.
// As an additional cost to cast this spell, sacrifice a creature.
// Destroy target creature.
func mutualDestruction() *model.OracleCard {
	sacrifice := creature()
	return model.Sorcery(model.CopiableValues{
		Name: "Mutual Destruction", ManaCost: mana(0, model.ColorBlack),
		SelfGrants:     []model.SelfGrant{{Keywords: model.NewKeywordSet(model.KeywordFlash), AsLongAs: youControlA(model.ObjectFilter{Keywords: model.NewKeywordSet(model.KeywordFlash)})}},
		AdditionalCost: model.Cost{Sacrifice: &sacrifice},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })},
		},
	})
}

// Colossal Rattlewurm has flash as long as you control a Desert.
// Trample
// {1}{G}, Exile this card from your graveyard: Search your library for a Desert card, put it onto the battlefield tapped, then shuffle. (left out).
func colossalRattlewurm() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Colossal Rattlewurm", ManaCost: mana(2, model.ColorGreen, model.ColorGreen), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Wurm"), Keywords: model.NewKeywordSet(model.KeywordTrample), Power: 6, Toughness: 5,
		SelfGrants: []model.SelfGrant{{Keywords: model.NewKeywordSet(model.KeywordFlash), AsLongAs: youControlA(model.ObjectFilter{Subtypes: model.ListOf("Desert")})}},
	})
}
