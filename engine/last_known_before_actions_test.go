package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule704_8_CountersAreKnownAsBeforeThePairsAreRemoved checks 704.8, 704.5q, the Young Wolf example of 704.8: Grizzly Bears with one +1/+1 and three -1/-1 counters
// is put into the graveyard by the same state-based actions that would remove a pair, so it is last known with all four counters.
func TestRule704_8_CountersAreKnownAsBeforeThePairsAreRemoved(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
	engine.PutCounters(g, bears, model.CounterKindMinusOneMinusOne, 3)
	engine.PerformStateBasedActions(g)

	if plus, minus := counterPair(g, bears); plus != 1 || minus != 3 {
		t.Errorf("Grizzly Bears are last known with %d +1/+1 and %d -1/-1 counters, want 1 and 3", plus, minus)
	}
}

// TestRule704_8_CountersOfWhatLeavesWithItsOwnerAreKnownAsBeforeThePairsAreRemoved checks 704.8, 704.5q: player 1 loses in the same state-based actions that would remove
// a pair of counters from their Hill Giant, which is last known with both.
func TestRule704_8_CountersOfWhatLeavesWithItsOwnerAreKnownAsBeforeThePairsAreRemoved(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	engine.PutCounters(g, giant, model.CounterKindPlusOnePlusOne, 1)
	engine.PutCounters(g, giant, model.CounterKindMinusOneMinusOne, 1)
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)

	if plus, minus := counterPair(g, giant); plus != 1 || minus != 1 {
		t.Errorf("Hill Giant is last known with %d +1/+1 and %d -1/-1 counters, want 1 and 1", plus, minus)
	}
}

// TestRule704_3_WhatIsExiledAsItsControllerLosesHasHadItsCounterPairsRemoved checks 704.3, 704.5q, 800.4a: the pair of counters on player 3's Grizzly Bears, which player 1
// controls, is removed in the event in which player 1 loses, and the Bears are exiled only once player 1 has left, so they are last known with neither.
func TestRule704_3_WhatIsExiledAsItsControllerLosesHasHadItsCounterPairsRemoved(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefieldOwnedBy(g, 3, 1, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
	engine.PutCounters(g, bears, model.CounterKindMinusOneMinusOne, 1)
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)

	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %q, want %q", got, want)
	}
	if plus, minus := counterPair(g, bears); plus != 0 || minus != 0 {
		t.Errorf("Grizzly Bears are last known with %d +1/+1 and %d -1/-1 counters, want none", plus, minus)
	}
}

// counterPair returns the +1/+1 and -1/-1 counters of the object, as it last existed if it has left.
func counterPair(g *engine.Game, id model.ObjectID) (plus, minus int) {
	o, _ := g.Object(id)
	return o.Counters.Of(model.CounterKindPlusOnePlusOne), o.Counters.Of(model.CounterKindMinusOneMinusOne)
}

// TestRule704_3_WhatIsExiledAsItsControllerLosesHasBecomeUnattached checks 704.3, 704.5n, 800.4a: player 3's Colossus Hammer, which player 1 controls, becomes unattached
// from a permanent that is no longer a creature in the event in which player 1 loses, before it is exiled, so it is last known attached to nothing.
func TestRule704_3_WhatIsExiledAsItsControllerLosesHasBecomeUnattached(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	host := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	hammer := engine.PutOntoBattlefieldOwnedBy(g, 3, 1, "Colossus Hammer")
	mustAttach(t, g, hammer, host)
	noLongerACreature(g, host)
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)

	if got, want := names(g, g.Exile()), []string{"Colossus Hammer"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %q, want %q", got, want)
	}
	if got, _ := g.Object(hammer); got.AttachedTo != 0 {
		t.Errorf("Colossus Hammer is last attached to %d, want 0", got.AttachedTo)
	}
}

// TestRule704_8_WhatLeavesWithPlayersWhoLoseAtOnceIsKnownAsBeforeAnyOfThemLeft checks 704.8, 800.4a: players 1 and 2 lose at once, so player 2's Hill Giant is last known
// as the 2/2 player 1's Kudo, King Among Bears made it, although player 1 comes first.
func TestRule704_8_WhatLeavesWithPlayersWhoLoseAtOnceIsKnownAsBeforeAnyOfThemLeft(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Kudo, King Among Bears")
	giant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	engine.SetLife(g, 1, 0)
	engine.SetLife(g, 2, 0)
	engine.PerformStateBasedActions(g)

	wantPT(t, g, giant, 2, 2)
}

// TestRule704_8_WhatLeavesWithItsOwnerIsKnownAsBeforeACreatureDies checks 704.8: players 2 and 3 lose in the same state-based actions that put player 1's Kudo, King Among Bears
// into the graveyard, so player 3's Hill Giant is last known as the 2/2 Kudo made it.
func TestRule704_8_WhatLeavesWithItsOwnerIsKnownAsBeforeACreatureDies(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	kudo := engine.PutOntoBattlefield(g, 1, "Kudo, King Among Bears")
	giant := engine.PutOntoBattlefield(g, 3, "Hill Giant")
	engine.PutCounters(g, kudo, model.CounterKindMinusOneMinusOne, 2)
	engine.SetLife(g, 2, 0)
	engine.SetLife(g, 3, 0)
	engine.PerformStateBasedActions(g)

	wantPT(t, g, giant, 2, 2)
}

// TestRule800_4a_WhatPlayersWhoLoseAtOnceOwnLeavesWithThemBeforeAnyIsExiled checks 704.3, 800.4a, 704.8: players 1 and 2 lose at once, and player 1 controls player 2's
// Grizzly Bears, through their own Control Magic or because the Bears entered under their control. The Bears leave the game with their owner, rather than be exiled first as
// what player 1 still controls, and are last known as player 1's.
func TestRule800_4a_WhatPlayersWhoLoseAtOnceOwnLeavesWithThemBeforeAnyIsExiled(t *testing.T) {
	t.Parallel()

	for name, taken := range map[string]func(t *testing.T, g *engine.Game) model.ObjectID{
		"control_magic": func(t *testing.T, g *engine.Game) model.ObjectID {
			t.Helper()

			bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
			mustAttach(t, g, engine.PutOntoBattlefield(g, 1, "Control Magic"), bears)
			return bears
		},
		"entered_under_their_control": func(t *testing.T, g *engine.Game) model.ObjectID {
			t.Helper()

			return engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Grizzly Bears")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutCardOntoBattlefield(g, 0, testCreature("Exile Watcher", model.WheneverThat(
				model.LeavesTheBattlefield(model.A(model.ObjectFilter{Another: true})),
				model.DoThat(func(ctx model.Ctx, left model.List[model.LeftZone]) {
					if l, ok := left.First(); ok && l.To == model.ZoneExile {
						ctx.GainLife(1, ctx.You())
					}
				}))))
			bears := taken(t, g)
			engine.SetLife(g, 1, 0)
			engine.SetLife(g, 2, 0)
			before := g.Life(0)
			mustPass(t, g, 0)
			mustResolveStack(t, g)

			if got := g.Life(0); got != before {
				t.Errorf("Life(0) = %d, want %d: the Bears left the game with player 2, and weren't exiled", got, before)
			}
			if got, _ := g.Controller(bears); got != 1 {
				t.Errorf("Controller(the Bears that left the game) = %d, want 1", got)
			}
		})
	}
}

// TestRule704_8_AnEquipmentUnattachedAsItsHostLeavesSeesItLeave checks 704.8, 704.5n, 603.10a: an Equipment whose equipped permanent is no longer a creature becomes unattached
// in the same event as that permanent leaves, by the legend rule or with its owner, so the Equipment's "equipped permanent leaves the battlefield" ability triggers.
func TestRule704_8_AnEquipmentUnattachedAsItsHostLeavesSeesItLeave(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		host  model.PlayerID
		leave func(g *engine.Game)
	}{
		"legend_rule": {host: 0, leave: func(g *engine.Game) { engine.PutOntoBattlefield(g, 0, tobias) }},
		"owner_loses": {host: 1, leave: func(g *engine.Game) { engine.SetLife(g, 1, 0) }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var host model.ObjectID
			g := mustNewGameInMainPhaseWith(t, keepingOtherThan(&host))
			host = engine.PutOntoBattlefield(g, test.host, tobias)
			watcher := engine.PutCardOntoBattlefield(g, 0, departureWatcher("Departure Watcher"))
			mustAttach(t, g, watcher, host)
			noLongerACreature(g, host)
			test.leave(g)
			before := g.Life(0)
			mustPass(t, g, 0)
			mustResolveStack(t, g)

			if got := g.Life(0); got != before+1 {
				t.Errorf("Life(0) = %d, want %d: the equipped permanent left the battlefield", got, before+1)
			}
			if got := g.AttachedTo(watcher); got != 0 {
				t.Errorf("AttachedTo(the Equipment) = %d, want 0", got)
			}
		})
	}
}

// TestRule704_8_AnEquipmentLeavingAsItBecomesUnattachedIsKnownAttached checks 704.8, 704.5j, 704.5n: the legend rule puts into the graveyard an Equipment that the same
// state-based actions would unattach from a permanent that is no longer a creature, so it is last known attached to it.
func TestRule704_8_AnEquipmentLeavingAsItBecomesUnattachedIsKnownAttached(t *testing.T) {
	t.Parallel()

	var gone model.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepingOtherThan(&gone))
	host := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	gone = engine.PutCardOntoBattlefield(g, 0, departureWatcher("Departure Watcher"))
	mustAttach(t, g, gone, host)
	noLongerACreature(g, host)
	engine.PutCardOntoBattlefield(g, 0, departureWatcher("Departure Watcher"))
	engine.PerformStateBasedActions(g)

	if got, _ := g.Object(gone); got.AttachedTo != host {
		t.Errorf("the Equipment the legend rule put into the graveyard is last attached to %d, want %d", got.AttachedTo, host)
	}
}

// departureWatcher returns a legendary Equipment with "Whenever equipped permanent leaves the battlefield, you gain 1 life", which no card of package cards has.
func departureWatcher(name string) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeArtifact), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Subtypes: model.ListOf(model.SubtypeEquipment),
		Abilities: []model.Ability{model.Whenever(model.LeavesTheBattlefield(model.A(model.ObjectFilter{AttachedToSource: true})), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
	})
}

// keepingOtherThan returns a chooser that keeps, under the legend rule, a permanent other than the one of the ID.
func keepingOtherThan(gone *model.ObjectID) engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionKeepLegendary {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Object != *gone })}
	}}
}

// noLongerACreature has the permanent be an artifact alone, which an Equipment can't equip (301.5).
func noLongerACreature(g *engine.Game, id model.ObjectID) {
	engine.Create(g, id, 0, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact)}}}})
}

// TestRule704_5n_AnEquipmentOfAPermanentPhasedOutBecomesUnattached checks 704.5n, 702.26b, 702.26i: Colossus Hammer phases in while the creature it equipped is phased out,
// which the rules treat as though it doesn't exist, so state-based actions unattach the Hammer.
func TestRule704_5n_AnEquipmentOfAPermanentPhasedOutBecomesUnattached(t *testing.T) {
	t.Parallel()

	const bears, hammer = 1, 2
	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		engine.Permanent{Card: "Colossus Hammer", Owner: 0, EnteredUnder: 0, AttachedTo: bears, PhasedOut: true},
	))
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	mustPhaseOut(t, g, bears)

	mustPassUntil(t, g, 5, model.StepUpkeep)

	if g.IsPhasedOut(hammer) || !g.IsPhasedOut(bears) {
		t.Fatalf("IsPhasedOut(Colossus Hammer), IsPhasedOut(Grizzly Bears) = %t, %t, want false, true", g.IsPhasedOut(hammer), g.IsPhasedOut(bears))
	}
	if got := g.AttachedTo(hammer); got != 0 {
		t.Errorf("AttachedTo(Colossus Hammer) = %d, want 0", got)
	}
}

// TestRule704_5n_AnEquipmentOfAPhasedOutPermanentThatLeavesBecomesUnattached checks 704.5n, 702.26k: Colossus Hammer is attached to Grizzly Bears that are phased out,
// whose owner loses. The Bears leave the game without leaving the battlefield, so nothing unattaches the Hammer as they do: the state-based actions do, and end.
func TestRule704_5n_AnEquipmentOfAPhasedOutPermanentThatLeavesBecomesUnattached(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	hammer := engine.PutOntoBattlefield(g, 0, "Colossus Hammer")
	mustPhaseOut(t, g, bears)
	engine.ForceAttachedTo(g, hammer, bears)
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)

	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}
	if got := g.AttachedTo(hammer); got != 0 {
		t.Errorf("AttachedTo(Colossus Hammer) = %d, want 0", got)
	}
}
