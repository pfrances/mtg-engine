package cards

import "mtg-engine/model"

// As an additional cost to cast this spell, choose a creature you control or a warped creature card you own in exile.
// Close Encounter deals damage equal to the power of the chosen creature or card to target creature.
func closeEncounter() *model.OracleCard {
	chosen := aCreatureYouControlOrAWarpedCardYouOwn()
	return model.Instant(model.CopiableValues{
		Name: "Close Encounter", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 1},
		AdditionalCost: model.Cost{Choose: &chosen},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Damage(ctx.Source(), ctx.Object(ctx.Paid()[0]).Power, model.RecipientObject(targets[0])) // its power as it last was, if it has left (608.2h)
			})},
		},
	})
}
