package cards

import "mtg-engine/model"

// Target creature you control gets +1/+0 and gains vigilance until end of turn. It deals damage equal to its power to target creature an opponent controls.
func diplomaticRelations() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Diplomatic Relations", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 2},
	}, model.OnTwo(model.TargetPermanent(creatureYouControl()), model.TargetPermanent(anOpponentControls(creature())),
		func(ctx model.Ctx, mine, theirs []model.ObjectID) {
			if len(mine) == 0 { // 608.2b: an illegal first target is no "it" to deal damage
				return
			}
			ctx.Pump(1, 0, model.NewKeywordSet(model.KeywordVigilance), mine...)
			ctx.Damage(mine[0], ctx.Object(mine[0]).Power, recipients(theirs)...)
		}))
}

func recipients(ids []model.ObjectID) []model.Recipient {
	var r []model.Recipient
	for _, id := range ids {
		r = append(r, model.RecipientObject(id))
	}
	return r
}
