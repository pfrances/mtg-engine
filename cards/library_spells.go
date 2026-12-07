package cards

import "mtg-engine/model"

// Scry 1. Draw a card.
func opt() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Opt", ManaCost: cost(0, blue), Oracle: "Scry 1. (Look at the top card of your library. You may put that card on the bottom.)\nDraw a card.",
	}, model.Do(func(ctx model.Ctx) {
		ctx.Scry(ctx.You(), 1)
		ctx.Draw(1, ctx.You())
	}))
}

// Look at the top three cards of your library, then put them back in any order. You may shuffle.
// Draw a card.
func ponder() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Ponder", ManaCost: cost(0, blue), Oracle: "Look at the top three cards of your library, then put them back in any order. You may shuffle.\nDraw a card.",
	}, model.Do(func(ctx model.Ctx) {
		ctx.RearrangeTop(ctx.You(), 3)
		if ctx.May(ctx.You(), model.Purpose{Action: model.ActionShuffle}) {
			ctx.Shuffle(ctx.You())
		}
		ctx.Draw(1, ctx.You())
	}))
}

// Scry 2, then draw a card.
func preordain() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Preordain", ManaCost: cost(0, blue),
		Oracle: "Scry 2, then draw a card. (To scry 2, look at the top two cards of your library, then put any number of them on the bottom and the rest on top in any order.)",
	}, model.Do(func(ctx model.Ctx) {
		ctx.Scry(ctx.You(), 2)
		ctx.Draw(1, ctx.You())
	}))
}

// Draw a card. Scry 2.
func serumVisions() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: "Serum Visions", ManaCost: cost(0, blue), Oracle: "Draw a card. Scry 2."}, model.Do(func(ctx model.Ctx) {
		ctx.Draw(1, ctx.You())
		ctx.Scry(ctx.You(), 2)
	}))
}

// Surveil 1. Draw a card.
func consider() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Consider", ManaCost: cost(0, blue), Oracle: "Surveil 1. (Look at the top card of your library. You may put it into your graveyard.)\nDraw a card.",
	}, model.Do(func(ctx model.Ctx) {
		ctx.Surveil(ctx.You(), 1)
		ctx.Draw(1, ctx.You())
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
	ctx.PutOnBottomInAnyOrder(without(top, chosen)...)
}

// without returns the objects other than the one.
func without(ids []model.ObjectID, id model.ObjectID) []model.ObjectID {
	var others []model.ObjectID
	for _, other := range ids {
		if other != id {
			others = append(others, other)
		}
	}
	return others
}

// Look at the top three cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order. Proliferate.
func experimentalAugury() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Experimental Augury", ManaCost: cost(1, blue),
		Oracle: "Look at the top three cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order. Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
	}, model.Do(func(ctx model.Ctx) {
		putsOneIntoHandAndTheRestOnTheBottom(ctx, 3)
		ctx.Proliferate()
	}))
}

// Look at the top four cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order.
func impulse() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Impulse", ManaCost: cost(1, blue),
		Oracle: "Look at the top four cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order.",
	}, model.Do(func(ctx model.Ctx) { putsOneIntoHandAndTheRestOnTheBottom(ctx, 4) }))
}

// Look at the top three cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order.
func anticipate() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Anticipate", ManaCost: cost(1, blue),
		Oracle: "Look at the top three cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order.",
	}, model.Do(func(ctx model.Ctx) { putsOneIntoHandAndTheRestOnTheBottom(ctx, 3) }))
}

// Look at the top two cards of your library. Put one of them into your hand and the other on the bottom of your library.
func sleightOfHand() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Sleight of Hand", ManaCost: cost(0, blue),
		Oracle: "Look at the top two cards of your library. Put one of them into your hand and the other on the bottom of your library.",
	}, model.Do(func(ctx model.Ctx) { putsOneIntoHandAndTheRestOnTheBottom(ctx, 2) }))
}

// Draw three cards, then put two cards from your hand on top of your library in any order.
func brainstorm() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Brainstorm", ManaCost: cost(0, blue), Oracle: "Draw three cards, then put two cards from your hand on top of your library in any order.",
	}, model.Do(func(ctx model.Ctx) {
		ctx.Draw(3, ctx.You())
		cards := ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionPutOnTop}, 2, 2, ctx.Hand(ctx.You(), model.ObjectFilter{}))
		ctx.PutOnTopInAnyOrder(cards...)
	}))
}

// This land enters tapped unless you control an Island.
// {T}: Add {U}.
// {2}{U}{U}, {T}: Scry 2.
func castleVantress() *model.OracleCard {
	entersTapped := model.EntersTapped()
	entersTapped.Text = "This land enters tapped unless you control an Island."
	entersTappedAnyway := entersTapped.Applies
	entersTapped.Applies = func(v model.View, m model.ProposedMove) bool {
		for _, id := range v.Permanents(model.ObjectFilter{Subtypes: model.ListOf("Island")}) {
			if v.Object(id).Controller == m.Controller {
				return false // the player it enters under the control of, who isn't always the one the view is for
			}
		}
		return entersTappedAnyway(v, m)
	}
	return model.Permanent(model.CopiableValues{
		Name: "Castle Vantress", Types: model.NewTypeSet(model.CardTypeLand),
		Oracle:       "This land enters tapped unless you control an Island.\n{T}: Add {U}.\n{2}{U}{U}, {T}: Scry 2.",
		Replacements: []model.Replacement{entersTapped},
		ManaAbility:  model.AddsMana(one(blue)),
		Activated: []model.ActivatedAbility{{
			Cost:   model.Cost{Mana: cost(2, blue, blue), Tap: true},
			Effect: model.Do(func(ctx model.Ctx) { ctx.Scry(ctx.You(), 2) }),
		}},
	})
}
