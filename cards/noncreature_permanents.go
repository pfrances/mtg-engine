package cards

import "mtg-engine/model"

// At the beginning of your upkeep, you draw a card and you lose 1 life.
func phyrexianArena() *model.OracleCard {
	return model.Permanent(face("Phyrexian Arena", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				ctx.LoseLife(1, ctx.You())
			})).Paragraph(1),
		},
	}))
}

// Whenever you cast a spell, proliferate.
func inexorableTide() *model.OracleCard {
	return model.Permanent(face("Inexorable Tide", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.Do(model.Ctx.Proliferate)).Paragraph(1),
		},
	}))
}

// When Contagion Engine enters, put a -1/-1 counter on each creature target player controls.
// {4}, {T}: Proliferate twice.
func contagionEngine() *model.OracleCard {
	return model.Permanent(face("Contagion Engine", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
				for _, p := range players {
					ctx.PutCounters(model.CounterKindMinusOneMinusOne, 1, ctx.Permanents(controlledBy(p, creature()))...)
				}
			})).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.Generic(4), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Proliferate()
					ctx.Proliferate()
				}),
			},
		},
	}))
}
