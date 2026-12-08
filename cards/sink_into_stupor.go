package cards

import "mtg-engine/model"

// Return target spell or nonland permanent an opponent controls to its owner's hand.
//
// TODO: Soporific Springs, its back face (712).
func sinkIntoStupor() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Sink into Stupor", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 2}, Generic: 1},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(
				model.Or(model.TargetSpell(anOpponentControls(model.ObjectFilter{})), model.TargetPermanent(anOpponentControls(nonland()))),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) },
			)},
		},
	})
}
