package cards

import "mtg-engine/model"

// At the beginning of your upkeep, you draw a card and you lose 1 life.
func phyrexianArena() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Phyrexian Arena", ManaCost: cost(1, black, black), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Triggered: []model.TriggeredAbility{model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
			ctx.Draw(1, ctx.You())
			ctx.LoseLife(1, ctx.You())
		}))},
	})
}

// Whenever you cast a spell, proliferate.
func inexorableTide() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Inexorable Tide", ManaCost: cost(3, blue, blue), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Triggered: []model.TriggeredAbility{model.Whenever(model.You().Cast(model.A(model.ObjectFilter{})), model.Do(model.Ctx.Proliferate))},
	})
}

// When Contagion Engine enters, put a -1/-1 counter on each creature target player controls.
// {4}, {T}: Proliferate twice.
func contagionEngine() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Contagion Engine", ManaCost: cost(6), Types: model.NewTypeSet(model.CardTypeArtifact),
		Triggered: []model.TriggeredAbility{model.Whenever(model.This().Enters(), model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, players []model.PlayerID) {
			for _, p := range players {
				ctx.PutCounters(model.CounterKindMinusOneMinusOne, 1, ctx.Permanents(controlledBy(p, creature()))...)
			}
		}))},
		Activated: []model.ActivatedAbility{{
			Cost: model.Cost{Mana: model.Generic(4), Tap: true},
			Effect: model.Do(func(ctx model.Ctx) {
				ctx.Proliferate()
				ctx.Proliferate()
			}),
		}},
	})
}
