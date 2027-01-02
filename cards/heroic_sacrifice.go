package cards

import (
	"slices"

	"mtg-engine/model"
)

func heroicSacrifice() *model.OracleCard {
	return model.Instant(face("Heroic Sacrifice", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureYouControl()),
			func(ctx model.Ctx, targets []model.ObjectID) {
				if len(targets) == 0 {
					return
				}
				chosen := targets[0]
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Replacements: []model.ScopedReplacement{{Effect: dealYoursTo(chosen)}}})
				thatCreature := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool { return o.ID == chosen })
				ctx.CreateDelayedTriggerThisTurn(model.Whenever(model.Dies(model.A(thatCreature)),
					model.On(model.UpTo(1, model.TargetPermanent(creatureYouControl())), func(ctx model.Ctx, heirs []model.ObjectID) {
						for kind, n := range ctx.Object(chosen).Counters.All() {
							ctx.PutCounters(kind, n, heirs...)
						}
						ctx.Draw(1, ctx.You())
					})))
			})}},
	}))
}

// dealYoursTo is the redirection "all damage that would be dealt to you and creatures you control is dealt to [the chosen creature] instead (if it's still on the
// battlefield)" (614.9): it does nothing once the creature has left the battlefield or is no creature.
func dealYoursTo(chosen model.ObjectID) model.Replacement[model.ProposedDamage] {
	return model.Replacement[model.ProposedDamage]{
		Text: "All damage that would be dealt to you and creatures you control is dealt to the chosen creature instead.",
		Applies: func(v model.View, d model.ProposedDamage) bool {
			if !slices.Contains(v.Permanents(creature()), chosen) {
				return false
			}
			if id, ok := d.To.Object(); ok {
				return id != chosen && slices.Contains(v.Permanents(creatureYouControl()), id)
			}
			p, _ := d.To.Player()
			return p == v.You()
		},
		Modify: func(_ model.Replacing, d model.ProposedDamage) model.ProposedDamage {
			d.To = model.RecipientObject(chosen)
			return d
		},
	}
}
