package cards

import "mtg-engine/model"

func winterSoldierRebornAvenger() *model.OracleCard {
	withinHisPower := where(youOwn(creature()), func(v model.View, o model.Object) bool { return o.ManaValue() <= v.Object(v.Source()).Power })
	return creatureCard(face("Winter Soldier, Reborn Avenger", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.On(model.TargetCardIn(model.ZoneGraveyard, withinHisPower), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutOntoBattlefield(model.Entering{AlsoIf: heroCounters(1)}, targets...)
			})).Paragraph(1),
		},
	}))
}
