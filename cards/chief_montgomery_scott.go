package cards

import "mtg-engine/model"

func chiefMontgomeryScott() *model.OracleCard {
	return creatureCard(face("Chief Montgomery Scott", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(6), Tap: true}, Effect: model.Do(beamDown)},
		},
	}))
}

// beamDown may put a creature or Spacecraft card from the hand onto the battlefield with a +1/+1 counter as a creature, and a charge counter as a Spacecraft,
// for each differently named land its controller has.
func beamDown(ctx model.Ctx) {
	card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), creatureOrSpacecraft()))
	if !ok {
		return
	}
	x := differentlyNamed(ctx, ctx.Permanents(youControl(land())))
	var counters model.Counters
	o := ctx.Object(card)
	if o.Types.Has(model.CardTypeCreature) {
		counters = counters.With(model.CounterKindPlusOnePlusOne, x)
	}
	if o.Subtypes.Has("Spacecraft") {
		counters = counters.With(model.CounterKindCharge, x)
	}
	ctx.PutOntoBattlefield(model.Entering{Counters: counters}, card)
}
