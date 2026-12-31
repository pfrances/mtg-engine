package cards

import "mtg-engine/model"

func metalworkColossus() *model.OracleCard {
	noncreatureArtifact := artifact()
	noncreatureArtifact.ExcludedTypes = model.NewTypeSet(model.CardTypeCreature)
	lessByTheirManaValue := func(v model.View, _ model.AnnouncedCasting, cost model.Cost) model.Cost {
		x := 0
		for _, id := range v.Permanents(youControl(noncreatureArtifact)) {
			x += v.Object(id).ManaValue()
		}
		return cost.Less(model.Generic(x))
	}
	return creatureCard(face("Metalwork Colossus", model.CopiableValues{
		Cast: lessByTheirManaValue,
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{SacrificeN: model.NamedCost{N: 2, Filter: new(artifact())}}, FromGraveyard: true,
				Effect: model.Do(func(ctx model.Ctx) { ctx.ReturnToHand(ctx.Source()) })},
		},
	}))
}
