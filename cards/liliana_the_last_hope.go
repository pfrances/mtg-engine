package cards

import "mtg-engine/model"

// +1: Up to one target creature gets -2/-1 until your next turn.
// −2: Mill two cards, then you may return a creature card from your graveyard to your hand.
// −7: You get an emblem with "At the beginning of your end step, create X 2/2 black Zombie creature tokens, where X is two plus the number of Zombies you control." (left out: the engine has no emblems; TODO(#195))
func lilianaTheLastHope() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Liliana, the Last Hope", ManaCost: mana(1, model.ColorBlack, model.ColorBlack),
		Oracle: "+1: Up to one target creature gets -2/-1 until your next turn.\n" +
			"−2: Mill two cards, then you may return a creature card from your graveyard to your hand.\n" +
			"−7: You get an emblem with \"At the beginning of your end step, create X 2/2 black Zombie creature tokens, where X is two plus the number of Zombies you control.\"",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker),
		Subtypes: model.ListOf("Liliana"), Loyalty: 3,
		Abilities: []model.Ability{
			model.LoyaltyAbility(1, model.On(model.UpTo(1, model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilYourNextTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: -2, Toughness: -1}}}})
			})),
			model.LoyaltyAbility(-2, model.Do(func(ctx model.Ctx) {
				ctx.Mill(2, ctx.You())
				if card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}, ctx.Graveyard(ctx.You(), creature())); ok {
					ctx.ReturnToHand(card)
				}
			})),
		},
	})
}
