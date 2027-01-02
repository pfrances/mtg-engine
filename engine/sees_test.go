package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_6a_WhenThisEnters checks 603.6a: an ability of a card of the catalog that triggers when its source enters triggers as the spell resolves.
func TestRule603_6a_WhenThisEnters(t *testing.T) {
	t.Parallel()

	herald := testCreature("Herald", model.WheneverThat(model.Each(func(v model.View, e model.EnteredZone) bool {
		return e.To == model.ZoneBattlefield && e.Object == v.Source()
	}), model.DoThat(

		func(ctx model.Ctx, _ model.EnteredZone) { ctx.GainLife(1, ctx.You()) })))
	cfg, decks := testConfig(t, herald)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)

	mustCastWith(t, g, 0, "Herald", engine.CastChoices{})
	passAll(t, g)

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	passAll(t, g)
	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41", got)
	}
}

// TestRule603_6a_NewcomersSeeEachOtherEnter checks 603.6a, 608.2f: permanents that enter at once are checked for what triggers on the others entering,
// as the permanents already there are.
func TestRule603_6a_NewcomersSeeEachOtherEnter(t *testing.T) {
	t.Parallel()

	greeter := testCreature("Greeter", model.WheneverThat(model.Each(func(v model.View, e model.EnteredZone) bool {
		return e.To == model.ZoneBattlefield && e.Object != v.Source()
	}), model.DoThat(

		func(ctx model.Ctx, _ model.EnteredZone) { ctx.GainLife(1, ctx.You()) })))
	welcome := model.Sorcery(model.CopiableValues{Name: "Welcome",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.PutOntoBattlefield(model.Entering{}, ctx.Hand(ctx.You(), model.ObjectFilter{})...)
			})},
		},
	})
	cfg, decks := testConfig(t, greeter, welcome)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutInHand(g, 0, "Greeter", "Greeter")
	lands := len(g.Hand(0)) - 2 // what they drew enters too

	mustCastWith(t, g, 0, "Welcome", engine.CastChoices{})
	passAll(t, g)

	if got, want := len(g.Stack()), 2*(1+lands); got != want {
		t.Errorf("len(Stack()) = %d, want %d: each Greeter sees the other, and each land, enter", got, want)
	}
}

// TestRule113_6_EachAbilityFunctionsInItsOwnZones checks 113.6, 603.3b: of a card's abilities, only the one functioning in the zone it is in triggers,
// and those that one event triggers are listed in the order their sources became objects, whichever zone they are in.
func TestRule113_6_EachAbilityFunctionsInItsOwnZones(t *testing.T) {
	t.Parallel()

	amphibian := model.Permanent(model.CopiableValues{
		Name: "Amphibian", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Oracle: "here\nthere",
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(model.Ctx) {})).Paragraph(1),
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(model.Ctx) {})).FunctioningIn(model.ZoneGraveyard).Paragraph(2),
		},
	})
	var conditions []string
	cfg, decks := testConfig(t, amphibian)
	cfg.Chooser = conditionsRecorder(&conditions)
	g := mustNewGameFrom(t, cfg, decks)
	engine.PutOntoBattlefield(g, 1, "Amphibian")
	engine.PutInGraveyard(g, 1, "Amphibian")
	engine.PutOntoBattlefield(g, 1, "Amphibian")
	mustPassUntil(t, g, 2, model.StepUpkeep)

	if want := []string{"here", "there", "here"}; !slices.Equal(conditions, want) {
		t.Errorf("abilities that triggered = %q, want %q", conditions, want)
	}
}

// TestRule603_10_WhatASourceSees checks 603.10, 603.10a, 400.2: a source that leaves the battlefield sees what leaves the battlefield or a graveyard with it,
// and what all players can see being put into a hand, but nothing else; one that enters sees the rest; one that does both in one event sees nothing.
func TestRule603_10_WhatASourceSees(t *testing.T) {
	t.Parallel()

	const here, gone = "here", "gone" // the source stays on the battlefield, or leaves it at once
	watcher := func() *model.OracleCard {
		return testCreature("Watcher", model.Whenever(model.Each(func(v model.View, e model.LeftZone) bool { return e.Object != v.Source() }), model.Do(func(model.Ctx) {})))
	}
	bears := func(g *engine.Game) model.ObjectID { return engine.PutOntoBattlefield(g, 1, "Grizzly Bears") }
	tests := map[string]struct {
		set func(g *engine.Game) model.ObjectID // what the event is about
		do  func(g *engine.Game, id model.ObjectID)
		// want are the abilities that trigger, with the source there before and after, or leaving in the event.
		want map[string]int
	}{
		"permanent exiled": {set: bears, do: engine.ExilePermanent, want: map[string]int{here: 1, gone: 1}},
		"card leaves a graveyard": {
			set:  func(g *engine.Game) model.ObjectID { engine.PutInGraveyard(g, 1, "Island"); return g.Graveyard(1)[0] },
			do:   engine.ReturnToHand,
			want: map[string]int{here: 1, gone: 1},
		},
		"card put into a hand from exile": {
			set:  func(g *engine.Game) model.ObjectID { return exiled(g, 1, "Island") },
			do:   engine.ReturnToHand,
			want: map[string]int{here: 1, gone: 1},
		},
		"card put onto the battlefield from exile": {
			set:  func(g *engine.Game) model.ObjectID { return exiled(g, 1, "Island") },
			do:   func(g *engine.Game, id model.ObjectID) { engine.ReturnFromExile(g, id) },
			want: map[string]int{here: 1},
		},
		"card drawn": {
			set:  func(*engine.Game) model.ObjectID { return 0 },
			do:   func(g *engine.Game, _ model.ObjectID) { engine.Draw(g, 1) },
			want: map[string]int{here: 1},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, source := range []string{here, gone} {
				cfg, decks := testConfig(t, watcher())
				g := mustNewGameFrom(t, cfg, decks)
				mustPassUntil(t, g, 1, model.StepPrecombatMain)
				id := tc.set(g)
				watcherID := engine.PutOntoBattlefield(g, 0, "Watcher")
				engine.Simultaneously(g, func() {
					tc.do(g, id)
					if source == gone {
						engine.ExilePermanent(g, watcherID)
					}
				})
				mustPass(t, g, 0)

				if got := len(g.Stack()); got != tc.want[source] {
					t.Errorf("source %s: len(Stack()) = %d, want %d", source, got, tc.want[source])
				}
			}
		})
	}
	t.Run("source enters and leaves", func(t *testing.T) {
		t.Parallel()

		cfg, decks := testConfig(t, watcher())
		g := mustNewGameFrom(t, cfg, decks)
		mustPassUntil(t, g, 1, model.StepPrecombatMain)
		card, other := exiled(g, 0, "Watcher"), bears(g)
		engine.Simultaneously(g, func() {
			entered := engine.ReturnFromExile(g, card)
			engine.ExilePermanent(g, other)
			engine.ExilePermanent(g, entered)
		})
		mustPass(t, g, 0)

		if got := len(g.Stack()); got != 0 {
			t.Errorf("len(Stack()) = %d, want 0", got)
		}
	})
}

// TestRule608_2f_ActionsLeaveOutWhatTheyCannotBeDoneTo checks 110.4a, 122.6: cards that can't be on the battlefield aren't put onto it, nor are permanents again,
// and counters are put on permanents only.
func TestRule608_2f_ActionsLeaveOutWhatTheyCannotBeDoneTo(t *testing.T) {
	t.Parallel()

	var ids []model.ObjectID
	var counters int
	misuse := model.Sorcery(model.CopiableValues{Name: "Misuse",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.PutOntoBattlefield(model.Entering{}, ids...)
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ids...)
				counters = 0
				for _, id := range ids {
					counters += ctx.Object(id).Counters.Of(model.CounterKindPlusOnePlusOne)
				}
			})},
		},
	})
	cfg, decks := testConfig(t, misuse)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	ids = append(engine.PutInHand(g, 0, "Counterspell"), bears)

	mustCastWith(t, g, 0, "Misuse", engine.CastChoices{})
	passAll(t, g)

	if !slices.Contains(names(g, g.Hand(0)), "Counterspell") || !controls(g, 1, bears) {
		t.Errorf("Hand(0) = %q, Permanents(1) = %q, want Counterspell and Grizzly Bears still there", names(g, g.Hand(0)), permanentNames(g, 1))
	}
	if counters != 1 {
		t.Errorf("counters = %d, want 1: on Grizzly Bears", counters)
	}
}

// TestWordingOfTriggerConditions checks what the trigger conditions named after a wording don't trigger on: 700.4, 510.2, 601.2i, 508.3e.
func TestWordingOfTriggerConditions(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		ability model.TriggeredAbility
		do      func(t *testing.T, g *engine.Game)
		want    int
	}{
		"dies, destroyed": {
			ability: model.Whenever(model.Dies(model.A(model.ObjectFilter{})), model.Do(func(model.Ctx) {})),
			do: func(_ *testing.T, g *engine.Game) {
				engine.PutCounters(g, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), model.CounterKindMinusOneMinusOne, 2)
			},
			want: 1,
		},
		"dies, exiled": {
			ability: model.Whenever(model.Dies(model.A(model.ObjectFilter{})), model.Do(func(model.Ctx) {})),
			do: func(_ *testing.T, g *engine.Game) {
				engine.ExilePermanent(g, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"))
			},
		},
		"deals combat damage, other damage": {
			ability: model.Whenever(model.DealCombatDamage(model.A(model.ObjectFilter{}), model.APlayer()), model.Do(func(model.Ctx) {})),
			do: func(t *testing.T, g *engine.Game) {
				t.Helper()
				mustTapForMana(t, g, 0, engine.PutOntoBattlefield(g, 0, "Ancient Tomb"))
			},
		},
		"you cast, creature spell for noncreature": {
			ability: model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeCreature)})), model.Do(func(model.Ctx) {})),
			do: func(t *testing.T, g *engine.Game) {
				t.Helper()
				mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, model.ColorGreen, model.ColorGreen)
			},
			want: 1, // the spell itself
		},
		"you cast, opponent": {
			ability: model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.Do(func(model.Ctx) {})),
			do: func(t *testing.T, g *engine.Game) {
				t.Helper()
				mustPass(t, g, 0)
				mustCastWith(t, g, 1, "Steady Progress", engine.CastChoices{}, model.ColorBlue, model.ColorBlue, model.ColorBlue)
			},
			want: 1, // the spell itself
		},
		"attacks one of your opponents, attacks you": {
			ability: model.Whenever(model.PlayerAttacks(model.APlayer(), model.AnOpponent()), model.Do(func(model.Ctx) {})),
			do: func(t *testing.T, g *engine.Game) {
				t.Helper()
				engine.PutOntoBattlefield(g, 1, "Watcher") // whose controller is attacked
				attacker := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
				mustReachDeclareAttackers(t, g)
				mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			},
			want: 1, // player 0's
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cfg, decks := testConfig(t, testCreature("Watcher", tc.ability))
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			engine.PutOntoBattlefield(g, 0, "Watcher")
			tc.do(t, g)
			if g.Step() == model.StepPrecombatMain && len(g.Stack()) == 0 {
				mustPass(t, g, 0)
			}

			if got := len(g.Stack()); got != tc.want {
				t.Errorf("len(Stack()) = %d, want %d", got, tc.want)
			}
		})
	}
}
