package cards

import "mtg-engine/model"

func giftOfImmortality() *model.OracleCard {
	enchant := creature()
	return model.Permanent(face("Gift of Immortality", model.CopiableValues{
		Enchant: &enchant,
		Abilities: []model.Ability{
			model.WheneverThat(model.Dies(model.A(model.ObjectFilter{AttachedToSource: true})), model.DoThat(returnThatCreatureThenThisAura)).Paragraph(2),
		},
	}))
}

// returnThatCreatureThenThisAura is "return that card to the battlefield under its owner's control. Return this card to the battlefield attached to that creature
// at the beginning of the next end step.".
func returnThatCreatureThenThisAura(ctx model.Ctx, dead model.List[model.LeftZone]) {
	var creature model.ObjectID // none, if the card didn't return: the Aura then stays where it is (303.4i)
	if died, ok := dead.First(); ok {
		for _, id := range model.Became(ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}}, died.Became)) {
			creature = id
		}
	}
	// This card is the new object the Aura becomes as it is put into the graveyard (400.7f).
	aura, ok := ctx.Became(ctx.Source())
	if !ok {
		return
	}
	ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) {
		ctx.PutOntoBattlefield(model.Entering{Attached: model.AttachedTo(creature)}, aura)
	})))
}
