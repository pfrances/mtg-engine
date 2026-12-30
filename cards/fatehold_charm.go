package cards

import "mtg-engine/model"

func fateholdCharm() *model.OracleCard {
	return model.Instant(face("Fatehold Charm", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.ChooseOne(
			model.NewMode("Draw a card. Empower Jace 2.", model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				empowerJace(ctx, 2)
			})),
			model.NewMode("Return target spell or creature to its owner's hand.",
				model.On(model.Or(model.TargetSpell(model.ObjectFilter{}), model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.ReturnToHand(targets...)
				})),
			model.NewMode("Creatures you control get +1/+2 until end of turn.", model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.Matching{Filter: creatureYouControl()},
					Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 2})}},
				})
			})),
		)}},
	}))
}
