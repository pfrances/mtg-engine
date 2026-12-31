package cards

import "mtg-engine/model"

func jaceMultiverseArchitect() *model.OracleCard {
	jace := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypePlaneswalker), Subtypes: model.ListOf("Jace")}
	return model.Permanent(face("Jace, Multiverse Architect", model.CopiableValues{
		MayBeCommander: true,
		Abilities: []model.Ability{
			model.WheneverThat(model.BeginningOf(model.AnOpponent(), model.StepBeginningOfCombat), model.DoThat(func(ctx model.Ctx, began model.StepBegan) {
				if !ctx.MayPayMana(began.Active, cost(2)) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{
						Scope: model.Matching{Filter: controlledBy(began.Active, creature())},
						Mod:   model.CantAttackPlaneswalkers{Planeswalkers: youControl(jace)},
					}}})
				}
			})).Paragraph(1),
			model.LoyaltyAbility(1, model.Do(func(ctx model.Ctx) {
				ctx.Draw(2, ctx.You())
				chosen := ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionChooseToPutOnBottom}, 1, 1, ctx.Hand(ctx.You(), model.ObjectFilter{}))
				ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, chosen...)
			})),
			model.LoyaltyAbility(-3, model.On(model.TargetPermanent(another(youControl(creatureOrPlaneswalker()))), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
				found, others := revealUntilOne(ctx, ctx.You(), func(o model.Object) bool { return creatureOrPlaneswalker().Types&o.Types != 0 })
				ctx.PutOntoBattlefield(model.Entering{}, found...)
				ctx.PutIntoLibrary(onTheBottomInARandomOrder(), others...)
			})),
		},
	}))
}
