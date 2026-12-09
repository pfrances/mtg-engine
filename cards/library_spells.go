package cards

import (
	"slices"

	"mtg-engine/model"
)

// Scry 1. Draw a card.
func opt() *model.OracleCard {
	return model.Instant(face("Opt", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Scry(ctx.You(), 1)
				ctx.Draw(1, ctx.You())
			})},
		},
	}))
}

// Look at the top three cards of your library, then put them back in any order. You may shuffle.
// Draw a card.
func ponder() *model.OracleCard {
	return model.Sorcery(face("Ponder", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.RearrangeTop(ctx.You(), 3)
				if ctx.May(ctx.You(), model.Purpose{Action: model.ActionShuffle}) {
					ctx.Shuffle(ctx.You())
				}
				ctx.Draw(1, ctx.You())
			})},
		},
	}))
}

// Scry 2, then draw a card.
func preordain() *model.OracleCard {
	return model.Sorcery(face("Preordain", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Scry(ctx.You(), 2)
				ctx.Draw(1, ctx.You())
			})},
		},
	}))
}

// Draw a card. Scry 2.
func serumVisions() *model.OracleCard {
	return model.Sorcery(face("Serum Visions", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				ctx.Scry(ctx.You(), 2)
			})},
		},
	}))
}

// Surveil 1. Draw a card.
func consider() *model.OracleCard {
	return model.Instant(face("Consider", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Surveil(ctx.You(), 1)
				ctx.Draw(1, ctx.You())
			})},
		},
	}))
}

// putsOneIntoHandAndTheRestOnTheBottom is "Look at the top [n] cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order.".
func putsOneIntoHandAndTheRestOnTheBottom(ctx model.Ctx, n int) {
	top := ctx.LookAtTop(ctx.You(), n)
	chosen, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionPutIntoHand}, top)
	if !ok {
		return
	}
	ctx.PutIntoHand(chosen)
	ctx.PutOnBottomInAnyOrder(slices.DeleteFunc(slices.Clone(top), func(id model.ObjectID) bool { return id == chosen })...)
}

// Look at the top three cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order. Proliferate.
func experimentalAugury() *model.OracleCard {
	return model.Instant(face("Experimental Augury", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				putsOneIntoHandAndTheRestOnTheBottom(ctx, 3)
				ctx.Proliferate()
			})},
		},
	}))
}

// Look at the top four cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order.
func impulse() *model.OracleCard {
	return model.Instant(face("Impulse", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { putsOneIntoHandAndTheRestOnTheBottom(ctx, 4) })},
		},
	}))
}

// Look at the top three cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order.
func anticipate() *model.OracleCard {
	return model.Instant(face("Anticipate", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { putsOneIntoHandAndTheRestOnTheBottom(ctx, 3) })},
		},
	}))
}

// Look at the top two cards of your library. Put one of them into your hand and the other on the bottom of your library.
func sleightOfHand() *model.OracleCard {
	return model.Sorcery(face("Sleight of Hand", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { putsOneIntoHandAndTheRestOnTheBottom(ctx, 2) })},
		},
	}))
}

// Draw three cards, then put two cards from your hand on top of your library in any order.
func brainstorm() *model.OracleCard {
	return model.Instant(face("Brainstorm", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(3, ctx.You())
				cards := ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionChooseToPutOnTop}, 2, 2, ctx.Hand(ctx.You(), model.ObjectFilter{}))
				ctx.PutOnTopInAnyOrder(cards...)
			})},
		},
	}))
}
