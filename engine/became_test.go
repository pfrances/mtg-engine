package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule400_7j_AnObjectThatMovedIsFoundOnlyInAPublicZone checks what an effect finds of a permanent that left the battlefield.
func TestRule400_7j_AnObjectThatMovedIsFoundOnlyInAPublicZone(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		move  func(ctx model.Ctx, id model.ObjectID) []model.LeftZone
		found bool
	}{
		{name: "graveyard", move: func(ctx model.Ctx, id model.ObjectID) []model.LeftZone { return ctx.Destroy(id) }, found: true},
		{name: "exile", move: func(ctx model.Ctx, id model.ObjectID) []model.LeftZone { return ctx.Exile(id) }, found: true},
		{name: "hand", move: func(ctx model.Ctx, id model.ObjectID) []model.LeftZone { return ctx.ReturnToHand(id) }},
		{name: "library", move: func(ctx model.Ctx, id model.ObjectID) []model.LeftZone {
			return ctx.PutIntoLibrary(model.LibraryPlacement{}, id)
		}},
		{name: "not moved", move: func(model.Ctx, model.ObjectID) []model.LeftZone { return nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var watched model.ObjectID
			var found bool
			g := mustNewGameToProbePlayer1(t, func(ctx model.Ctx) {
				tc.move(ctx, watched)
				_, found = ctx.Became(watched)
			})
			watched = g.Permanents(0)[0]
			mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
			resolveStack(t, g)

			if found != tc.found {
				t.Errorf("Became(the permanent) found = %t, want %t", found, tc.found)
			}
		})
	}
}

// TestRule400_7j_NothingIsFoundOfNoObjectOrPastTheResolution checks [model.Ctx] on what an object became: nothing for no object of the game, and nothing once the
// resolution is over, of one that was found during it.
func TestRule400_7j_NothingIsFoundOfNoObjectOrPastTheResolution(t *testing.T) {
	t.Parallel()

	var kept model.Ctx
	var permanent model.ObjectID
	var moved, unknown bool
	probe := instant("Probe", model.Do(func(ctx model.Ctx) {
		kept = ctx
		ctx.Destroy(permanent)
		_, moved = ctx.Became(permanent)
		_, unknown = ctx.Became(1 << 20)
	}))
	start := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"})
	start.Players[0].Hand = []string{"Probe"}
	// Unreplayable, so that the Ctx kept is the game's own.
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe), Unreplayable: true}, start)
	permanent = g.Permanents(0)[0]
	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	resolveStack(t, g)

	_, after := kept.Became(permanent)
	if !moved || unknown || after {
		t.Errorf("Became found a moved permanent %t, no object %t and one past the resolution %t, want true, false, false", moved, unknown, after)
	}
}

// TestRule400_7e_AnotherLeavesOutTheCardOfAnAbilityTriggeredByItsDeathAlone checks 400.7e, 201.5, 400.7: "exile another creature card from your graveyard"
// leaves out the card Resplendent Marshal became as it died, for the ability its death triggered, but not for the one its entering did, as that card
// is a new object to it: under Elesh Norn and Night of Souls' Betrayal, the Marshal dies before either ability is put on the stack.
func TestRule400_7e_AnotherLeavesOutTheCardOfAnAbilityTriggeredByItsDeathAlone(t *testing.T) {
	t.Parallel()

	creatureCard := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Another: true}
	// Its two abilities are cut to what they exile: the counters they then put are left out.
	exiles := model.Do(func(ctx model.Ctx) {
		if card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionExile}, ctx.Graveyard(ctx.You(), creatureCard)); ok {
			ctx.Exile(card)
		}
	})
	marshal := model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Resplendent Marshal", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 2}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Angel", "Warrior"), Power: 3, Toughness: 3,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle:    "Flying\nWhen this creature enters or dies, you may exile another creature card from your graveyard. When you do, put a +1/+1 counter on each creature you control other than this creature that shares a creature type with the exiled card.",
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), exiles).Paragraph(2), model.Whenever(model.Dies(model.This()), exiles).Paragraph(2)},
	}), "the counters, which this test doesn't play")
	shrinks := func(players model.PlayerFilter, n int) model.Ability {
		return model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: players}},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -n, Toughness: -n})}},
		}}
	}
	norn := model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Elesh Norn, Grand Cenobite", ManaCost: model.ManaCost{Generic: 5, Symbols: model.Mana{model.ColorWhite: 2}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Phyrexian", "Praetor"), Power: 4, Toughness: 7,
		Keywords:  model.NewKeywordSet(model.KeywordVigilance),
		Oracle:    "Vigilance\nOther creatures you control get +2/+2.\nCreatures your opponents control get -2/-2.",
		Abilities: []model.Ability{shrinks(model.AnOpponent(), 2)},
	}), "the +2/+2, which this test doesn't play")
	betrayal := model.Permanent(model.CopiableValues{
		Name: "Night of Souls' Betrayal", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 2}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:    "All creatures get -1/-1.",
		Abilities: []model.Ability{shrinks(model.APlayer(), 1)},
	})
	kill := instant("Probe", model.Do(func(ctx model.Ctx) {
		ctx.Destroy(ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})...)
	}))

	for _, tc := range []struct {
		name              string
		dying             bool // the Marshal is on the battlefield and Probe, which destroys all creatures, has it die; otherwise it is cast, and dies as it enters
		graveyard, exiled []string
	}{
		{name: "it enters and dies", exiled: []string{"Resplendent Marshal"}},
		{name: "it dies", dying: true, graveyard: []string{"Resplendent Marshal", "Probe"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Plains"}, engine.Permanent{Card: "Plains"}, engine.Permanent{Card: "Plains"})
			start.Players[0].Hand = []string{"Resplendent Marshal"}
			if tc.dying {
				start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Resplendent Marshal"})
				start.Players[0].Hand = []string{"Probe"}
			} else { // Elesh Norn's -2/-2 for the creatures of its opponents, and the Betrayal's -1/-1
				start.Battlefield = append(start.Battlefield,
					engine.Permanent{Card: "Elesh Norn, Grand Cenobite", Owner: 1, EnteredUnder: 1},
					engine.Permanent{Card: "Night of Souls' Betrayal", Owner: 1, EnteredUnder: 1})
			}
			catalog := mustCatalog(t, marshal, kill, norn, betrayal)
			g := mustStartAt(t, engine.Config{Catalog: catalog}, start)

			mustCastWith(t, g, 0, start.Players[0].Hand[0], engine.CastChoices{})
			resolveStack(t, g)

			if got := names(g, g.Graveyard(0)); !slices.Equal(got, tc.graveyard) {
				t.Errorf("Graveyard(0) = %q, want %q", got, tc.graveyard)
			}
			if got := names(g, g.Exile()); !slices.Equal(got, tc.exiled) {
				t.Errorf("Exile() = %q, want %q", got, tc.exiled)
			}
		})
	}
}
