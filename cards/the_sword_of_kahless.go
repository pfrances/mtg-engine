package cards

import (
	"slices"

	"mtg-engine/model"
)

func theSwordOfKahless() *model.OracleCard {
	return model.Permanent(face("The Sword of Kahless", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})},
					model.GrantAbility{Ability: model.Whenever(model.Attacks(model.This()), model.Do(callToArms))},
				},
			}},
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}

// callToArms is "look at the top five cards of your library. You may put a Klingon or Warrior creature card from among them onto the battlefield. Put the rest on the
// bottom of your library in a random order".
func callToArms(ctx model.Ctx) {
	top := ctx.LookAtTop(ctx.You(), 5)
	var warriors []model.ObjectID
	for _, id := range top {
		if o := ctx.Object(id); o.Types.Has(model.CardTypeCreature) && isKlingonOrWarrior(o) {
			warriors = append(warriors, id)
		}
	}
	if chosen, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, warriors); ok {
		ctx.PutOntoBattlefield(model.Entering{}, chosen)
		top = slices.DeleteFunc(top, func(id model.ObjectID) bool { return id == chosen })
	}
	ctx.PutIntoLibrary(onTheBottomInARandomOrder(), top...)
}
