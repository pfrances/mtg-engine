package cards

import (
	"slices"

	"mtg-engine/model"
)

func razorlashTransmogrant() *model.OracleCard {
	nonbasicLand := where(land(), func(_ model.View, o model.Object) bool { return !o.Supertypes.Has(model.SupertypeBasic) })
	lessAgainstNonbasicLands := func(v model.View) model.CostChange {
		if slices.ContainsFunc(v.Opponents(), func(p model.PlayerID) bool { return len(v.Permanents(controlledBy(p, nonbasicLand))) >= 4 }) {
			return model.CostChange{Generic: -4}
		}
		return model.CostChange{}
	}
	returnWithACounter := func(ctx model.Ctx) {
		ctx.PutOntoBattlefield(model.Entering{Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)}, ctx.Source())
	}
	return creatureCard(face("Razorlash Transmogrant", model.CopiableValues{
		Abilities: []model.Ability{
			cantBlock(),
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(4, model.ColorBlack, model.ColorBlack)}, CostChange: lessAgainstNonbasicLands, FromGraveyard: true,
				Effect: model.Do(returnWithACounter)},
		},
	}))
}
