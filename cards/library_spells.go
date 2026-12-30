package cards

import (
	"slices"

	"mtg-engine/model"
)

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

func ponder() *model.OracleCard {
	return model.Sorcery(face("Ponder", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.PutBackInAnyOrder(ctx.You(), 3)
				if ctx.May(ctx.You(), model.Purpose{Action: model.ActionShuffle}) {
					ctx.Shuffle(ctx.You())
				}
				ctx.Draw(1, ctx.You())
			})},
		},
	}))
}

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
	ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, slices.DeleteFunc(slices.Clone(top), func(id model.ObjectID) bool { return id == chosen })...)
}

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

func impulse() *model.OracleCard {
	return model.Instant(face("Impulse", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { putsOneIntoHandAndTheRestOnTheBottom(ctx, 4) })},
		},
	}))
}

func anticipate() *model.OracleCard {
	return model.Instant(face("Anticipate", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { putsOneIntoHandAndTheRestOnTheBottom(ctx, 3) })},
		},
	}))
}

func sleightOfHand() *model.OracleCard {
	return model.Sorcery(face("Sleight of Hand", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { putsOneIntoHandAndTheRestOnTheBottom(ctx, 2) })},
		},
	}))
}

func brainstorm() *model.OracleCard {
	return model.Instant(face("Brainstorm", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: drawThenPutTwoOnTop(3)}},
	}))
}

// drawThenPutTwoOnTop is "draw n cards, then put two cards from your hand on top of your library in any order".
func drawThenPutTwoOnTop(n int) model.Effect {
	return model.Do(func(ctx model.Ctx) {
		ctx.Draw(n, ctx.You())
		cards := ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionChooseToPutOnTop}, 2, 2, ctx.Hand(ctx.You(), model.ObjectFilter{}))
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, cards...)
	})
}
