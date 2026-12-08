package cards

import (
	"slices"

	"mtg-engine/model"
)

// Gain control of target Aura that's attached to a permanent. Attach it to another permanent it can enchant.
func auraGraft() *model.OracleCard {
	attachedAura := model.ObjectFilter{
		Subtypes: model.ListOf(model.SubtypeAura),
		Where:    func(_ model.View, o model.Object) bool { return o.AttachedTo != 0 },
	}
	return model.Instant(model.CopiableValues{
		Name: "Aura Graft", ManaCost: cost(1, blue),
		Oracle: "Gain control of target Aura that's attached to a permanent. Attach it to another permanent it can enchant.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(attachedAura), func(ctx model.Ctx, targets []model.ObjectID) {
				aura := targets[0]
				host := ctx.Object(aura).AttachedTo
				ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{aura}, Mods: []model.Mod{model.GainControl{}}})
				others := slices.DeleteFunc(ctx.Permanents(model.ObjectFilter{}), func(id model.ObjectID) bool { return id == host || !ctx.CanBeAttached(aura, id) })
				if to, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionAttach}, others); ok {
					ctx.Attach(aura, to)
				}
			})},
		},
	})
}
