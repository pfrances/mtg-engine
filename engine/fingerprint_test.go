package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFingerprintTellsGamesApart checks that two games that differ in one part of what they have come to have different fingerprints,
// and that a game made the same way again has the same one: the fingerprint is what [engine.Checks.Replay] compares (#140).
func TestFingerprintTellsGamesApart(t *testing.T) {
	t.Parallel()

	// board is a four-player game in player 0's first precombat main phase, in which player 0 and player 1 each control a Grizzly Bears and a Hill Giant.
	type board struct {
		g                                *engine.Game
		bears, giant, theirs, theirGiant model.ObjectID
		copied                           model.ObjectID // what Chameleon copies as it enters
	}
	creature := func(id model.ObjectID) model.TheseObjects { return model.TheseObjects{id} }
	tests := []struct {
		name string
		a, b func(t *testing.T, b *board)
	}{
		{
			name: "life",
			a:    func(_ *testing.T, b *board) { engine.SetLife(b.g, 1, 30) },
			b:    func(_ *testing.T, b *board) { engine.SetLife(b.g, 1, 31) },
		},
		{
			name: "poison_counters",
			a:    func(_ *testing.T, b *board) { engine.GivePoisonCounters(b.g, 1, 1) },
			b:    func(_ *testing.T, b *board) { engine.GivePoisonCounters(b.g, 1, 2) },
		},
		{
			name: "mana_pool",
			a:    func(_ *testing.T, b *board) { engine.AddMana(b.g, 0, model.ColorGreen) },
			b:    func(_ *testing.T, b *board) { engine.AddMana(b.g, 0, model.ColorBlue) },
		},
		{
			name: "tapped",
			a:    func(_ *testing.T, b *board) { engine.Tap(b.g, b.bears) },
			b:    func(*testing.T, *board) {},
		},
		{
			name: "counters",
			a:    func(_ *testing.T, b *board) { engine.PutCounters(b.g, b.bears, model.CounterKindPlusOnePlusOne, 1) },
			b:    func(_ *testing.T, b *board) { engine.PutCounters(b.g, b.bears, model.CounterKindPlusOnePlusOne, 2) },
		},
		{
			name: "zone",
			a:    func(_ *testing.T, b *board) { engine.PutIntoGraveyard(b.g, b.bears) },
			b:    func(_ *testing.T, b *board) { engine.ExilePermanent(b.g, b.bears) },
		},
		{
			name: "order_in_hand",
			a:    func(_ *testing.T, b *board) { engine.PutInHand(b.g, 0, "Forest", "Swamp") },
			b:    func(_ *testing.T, b *board) { engine.PutInHand(b.g, 0, "Swamp", "Forest") },
		},
		{
			name: "modification_of_an_effect",
			a: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfTurn, model.Continuous{Objects: creature(b.bears), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}})
			},
			b: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfTurn, model.Continuous{Objects: creature(b.bears), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}}})
			},
		},
		{
			name: "duration_of_an_effect",
			a: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfTurn, model.Continuous{Objects: creature(b.bears), Mods: []model.Mod{model.LoseAll{}}})
			},
			b: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfYourNextTurn, model.Continuous{Objects: creature(b.bears), Mods: []model.Mod{model.LoseAll{}}})
			},
		},
		{
			name: "rule_of_an_effect",
			a: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: creature(b.bears), Mod: model.CantBeBlocked{By: model.ObjectFilter{Colors: model.NewColors(model.ColorWhite)}}}}})
			},
			b: func(_ *testing.T, b *board) {
				engine.Create(b.g, b.bears, 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: creature(b.bears), Mod: model.CantBeBlocked{By: model.ObjectFilter{Colors: model.NewColors(model.ColorBlue)}}}}})
			},
		},
		{
			name: "target_of_a_spell",
			a: func(t *testing.T, b *board) {
				t.Helper()
				mustCastActOfTreason(t, b.g, b.theirs)
			},
			b: func(t *testing.T, b *board) {
				t.Helper()
				mustCastActOfTreason(t, b.g, b.theirGiant)
			},
		},
		{
			name: "control",
			a: func(t *testing.T, b *board) {
				t.Helper()
				mustCastActOfTreason(t, b.g, b.theirs)
				mustResolveStack(t, b.g)
			},
			b: func(t *testing.T, b *board) {
				t.Helper()
				mustCastActOfTreason(t, b.g, b.theirGiant)
				mustResolveStack(t, b.g)
			},
		},
		{
			name: "copied_face",
			a: func(t *testing.T, b *board) {
				t.Helper()
				b.copied = b.bears
				mustEnterChameleon(t, b.g)
			},
			b: func(t *testing.T, b *board) {
				t.Helper()
				b.copied = b.giant
				mustEnterChameleon(t, b.g)
			},
		},
		{
			name: "attack",
			a: func(t *testing.T, b *board) {
				t.Helper()
				mustReachDeclareAttackers(t, b.g)
				mustDeclareAttackers(t, b.g, engine.Attack{Attacker: b.bears, Defender: 1})
			},
			b: func(t *testing.T, b *board) {
				t.Helper()
				mustReachDeclareAttackers(t, b.g)
				mustDeclareAttackers(t, b.g, engine.Attack{Attacker: b.bears, Defender: 2})
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fingerprint := func(do func(*testing.T, *board)) engine.Fingerprint {
				b := &board{}
				b.g = mustNewGameInMainPhaseWith(t, copyChooser(&b.copied))
				b.bears = engine.PutOntoBattlefield(b.g, 0, "Grizzly Bears")
				b.theirs = engine.PutOntoBattlefield(b.g, 1, "Grizzly Bears")
				b.giant = engine.PutOntoBattlefield(b.g, 0, "Hill Giant")
				b.theirGiant = engine.PutOntoBattlefield(b.g, 1, "Hill Giant")
				do(t, b)
				return b.g.Fingerprint()
			}
			a, again, b := fingerprint(tc.a), fingerprint(tc.a), fingerprint(tc.b)

			if a != again {
				t.Errorf("Fingerprint() of a game made the same way again =\n%s\nwant\n%s", again, a)
			}
			if a == b {
				t.Errorf("Fingerprint() of both games =\n%s\nwant them different", a)
			}
		})
	}
}

// mustCastActOfTreason has player 0 cast Act of Treason on the creature, with floating mana.
func mustCastActOfTreason(t *testing.T, g *engine.Game, creature model.ObjectID) {
	t.Helper()

	mustCastWith(t, g, 0, "Act of Treason", engine.CastChoices{Targets: [][]model.Target{{{Object: creature}}}}, model.ColorRed, model.ColorRed, model.ColorRed)
}

// TestFingerprintIsTheSameForAGameAndItsCloneAsTheyPlayAlike checks Game.Fingerprint (#248): a clone has the fingerprint of its game, and keeps it as both
// play the same act, which changes it.
func TestFingerprintIsTheSameForAGameAndItsCloneAsTheyPlayAlike(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	clone := g.Clone()
	before := g.Fingerprint()

	if got := clone.Fingerprint(); got != before {
		t.Fatalf("Fingerprint() of the clone =\n%s\nwant that of its game\n%s", got, before)
	}
	for _, game := range []*engine.Game{g, clone} {
		mustPlayIsland(t, game)
	}

	if g.Fingerprint() == before {
		t.Errorf("Fingerprint() once player 0 played an Island = the one before, want another")
	}
	if got, want := clone.Fingerprint(), g.Fingerprint(); got != want {
		t.Errorf("Fingerprint() of the clone once both played the Island =\n%s\nwant that of its game\n%s", got, want)
	}
}
