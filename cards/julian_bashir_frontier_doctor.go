package cards

import "mtg-engine/model"

func julianBashirFrontierDoctor() *model.OracleCard {
	withinHisPower := where(youOwn(creature()), func(v model.View, o model.Object) bool { return o.ManaValue() <= v.Object(v.Source()).Power })
	return creatureCard(face("Julian Bashir, Frontier Doctor", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(1),
			model.Whenever(model.Attacks(model.This()), model.On(model.TargetCardIn(model.ZoneGraveyard, withinHisPower), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutOntoBattlefield(model.Entering{}, targets...)
			})).Paragraph(2),
		},
	}))
}
