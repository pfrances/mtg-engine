package cards

import (
	"slices"

	"mtg-engine/model"
)

func starfleetCommunicator() *model.OracleCard {
	return model.Permanent(face("Starfleet Communicator", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.This()), model.Do(func(ctx model.Ctx) { ctx.CopySpell(ctx.Source()) })).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.Whenever(model.Attacks(model.This()), model.Do(hail))}},
			}},
			model.Equip(model.Cost{Mana: cost(1)}),
		},
	}))
}

// hail is "draw X cards, then you may put up to X land cards from your hand onto the battlefield tapped, where X is the number of other creatures you control
// with a Communicator attached to them".
func hail(ctx model.Ctx) {
	var equipped []model.ObjectID
	for _, id := range ctx.Permanents(model.ObjectFilter{Subtypes: model.ListOf("Communicator")}) {
		equipped = append(equipped, ctx.Object(id).AttachedTo)
	}
	others := another(where(creatureYouControl(), func(_ model.View, o model.Object) bool { return slices.Contains(equipped, o.ID) }))
	x := len(ctx.Permanents(others))
	ctx.Draw(x, ctx.You())
	lands := ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, 0, x, ctx.Hand(ctx.You(), land()))
	ctx.PutOntoBattlefield(model.Entering{Tapped: true}, lands...)
}
