package cards

import "mtg-engine/model"

func loyalRetainers() *model.OracleCard {
	legendaryCreature := creature()
	legendaryCreature.Supertypes = model.NewSupertypeSet(model.SupertypeLegendary)
	return creatureCard(face("Loyal Retainers", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:      model.Cost{SacrificeSelf: true},
				Condition: duringYourTurnBeforeAttackersAreDeclared,
				Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(legendaryCreature)), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.PutOntoBattlefield(model.Entering{}, targets...)
				}),
			},
		},
	}))
}

// duringYourTurnBeforeAttackersAreDeclared is "during your turn, before attackers are declared" (508.1).
func duringYourTurnBeforeAttackersAreDeclared(v model.View) bool {
	return v.ActivePlayer() == v.You() && !v.DeclareAttackersStepBegan()
}
