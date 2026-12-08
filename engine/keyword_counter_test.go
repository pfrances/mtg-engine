package engine_test

// Keyword counters (122.1b): a counter that gives the permanent its keyword, in layer 6 (613.1f).

import (
	"testing"

	"mtg-engine/engine"
)

// TestRule122_1b_AKeywordCounterGivesItsKeyword checks 122.1b: a flying, a trample and an indestructible counter each give Grizzly Bears that keyword and no other.
func TestRule122_1b_AKeywordCounterGivesItsKeyword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		counter engine.CounterKind
		keyword engine.Keyword
	}{
		{name: "flying", counter: engine.CounterKindFlying, keyword: engine.KeywordFlying},
		{name: "trample", counter: engine.CounterKindTrample, keyword: engine.KeywordTrample},
		{name: "indestructible", counter: engine.CounterKindIndestructible, keyword: engine.KeywordIndestructible},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			if engine.HasKeyword(g, bears, tc.keyword) {
				t.Fatalf("Grizzly Bears has %v before it gets the counter", tc.keyword)
			}

			engine.PutCounters(g, bears, tc.counter, 1)

			for _, k := range []engine.Keyword{engine.KeywordFlying, engine.KeywordTrample, engine.KeywordIndestructible} {
				if got, want := engine.HasKeyword(g, bears, k), k == tc.keyword; got != want {
					t.Errorf("Grizzly Bears has %v with a %s counter = %t, want %t", k, tc.name, got, want)
				}
			}
		})
	}
}

// TestRule702_12b_AGrizzlyBearsWithoutACounterIsDestroyed checks 702.12b, 122.1b: Assassin's Trophy destroys Grizzly Bears, which has no indestructible counter.
func TestRule702_12b_AGrizzlyBearsWithoutACounterIsDestroyed(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Assassin's Trophy", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, engine.ColorBlack, engine.ColorGreen)
	passAll(g)

	if controls(g, 1, bears) {
		t.Errorf("player 1 controls Grizzly Bears after Assassin's Trophy, without a counter")
	}
}

// TestRule702_12b_AnIndestructibleCounterKeepsThePermanentFromBeingDestroyed checks 702.12b, 122.1b: Assassin's Trophy doesn't destroy Grizzly Bears with an indestructible counter.
func TestRule702_12b_AnIndestructibleCounterKeepsThePermanentFromBeingDestroyed(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)

	mustCastWith(t, g, 0, "Assassin's Trophy", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, engine.ColorBlack, engine.ColorGreen)
	passAll(g)

	if !controls(g, 1, bears) {
		t.Errorf("player 1 doesn't control Grizzly Bears after Assassin's Trophy, with the counter")
	}
}

// TestRule704_5g_AnIndestructibleCounterKeepsThePermanentFromDyingOfLethalDamage checks 704.5g, 702.12b, 122.1b: Colossal Dreadmaw's 6 damage, from Infectious Bite,
// doesn't destroy Grizzly Bears with an indestructible counter; it stays damaged.
func TestRule704_5g_AnIndestructibleCounterKeepsThePermanentFromDyingOfLethalDamage(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	dreadmaw := engine.PutOntoBattlefield(g, 0, "Colossal Dreadmaw")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)

	mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: oneEach(engine.TargetObject(dreadmaw), engine.TargetObject(bears))}, engine.ColorGreen, engine.ColorGreen)
	passAll(g)

	if !controls(g, 1, bears) {
		t.Errorf("player 1 doesn't control Grizzly Bears after 6 damage with an indestructible counter")
	}
	if got := g.Damage(bears); got != 6 {
		t.Errorf("Damage(Grizzly Bears) = %d, want 6", got)
	}
}

// TestRule122_1b_RemovingTheKeywordCounterLosesTheKeyword checks 122.1b, 613.1f: Heartless Act removes the indestructible counter, and Grizzly Bears is indestructible no more.
func TestRule122_1b_RemovingTheKeywordCounterLosesTheKeyword(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)

	mustCastWith(t, g, 0, heartlessAct, engine.CastChoices{Modes: []int{1}, Targets: oneEach(engine.TargetObject(bears))}, engine.ColorBlack, engine.ColorColorless)
	passAll(g)

	if got := g.Counters(bears, engine.CounterKindIndestructible); got != 0 {
		t.Fatalf("Counters(Grizzly Bears, indestructible) = %d, want 0", got)
	}
	if engine.HasKeyword(g, bears, engine.KeywordIndestructible) {
		t.Errorf("Grizzly Bears is indestructible after losing its counter")
	}
}

// TestRule613_7c_HumilityThatEnteredBeforeTheCounterDoesntRemoveItsKeyword checks 613.1f, 613.7c, 613.7a: Humility, which entered before the counter was put,
// doesn't remove the keyword the counter gives, as its effect has the earlier timestamp.
func TestRule613_7c_HumilityThatEnteredBeforeTheCounterDoesntRemoveItsKeyword(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Humility")
	engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)

	if !engine.HasKeyword(g, bears, engine.KeywordIndestructible) {
		t.Errorf("Grizzly Bears isn't indestructible with Humility before the counter")
	}
}

// TestRule613_7c_HumilityThatEntersAfterTheCounterRemovesItsKeyword checks 613.1f, 613.7c, 613.7a: Humility that enters after the counter was put removes the keyword it gives,
// as its effect has the later timestamp.
func TestRule613_7c_HumilityThatEntersAfterTheCounterRemovesItsKeyword(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)
	engine.PutOntoBattlefield(g, 0, "Humility")

	if engine.HasKeyword(g, bears, engine.KeywordIndestructible) {
		t.Errorf("Grizzly Bears is indestructible with Humility after the counter")
	}
}

// TestRule613_7c_ANewCounterOfAKindGivesEveryCounterOfItItsTimestamp checks 613.7c: a second indestructible counter put after Humility entered gives the first one,
// put before it, the later timestamp too, so the keyword is kept.
func TestRule613_7c_ANewCounterOfAKindGivesEveryCounterOfItItsTimestamp(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)
	engine.PutOntoBattlefield(g, 0, "Humility")
	if engine.HasKeyword(g, bears, engine.KeywordIndestructible) {
		t.Fatalf("Grizzly Bears is indestructible with the counter put before Humility entered")
	}

	engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)

	if !engine.HasKeyword(g, bears, engine.KeywordIndestructible) {
		t.Errorf("Grizzly Bears isn't indestructible with a counter put after Humility entered")
	}
}

// TestAKeywordCounterPutOnTheGameLeavesItsCloneAsItWas checks that a game and its clone share no timestamp of a keyword counter (issue 109, which has them share their counters
// until either changes them): a second indestructible counter put on Grizzly Bears after Humility entered makes it indestructible in the game alone (613.7c).
func TestAKeywordCounterPutOnTheGameLeavesItsCloneAsItWas(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)
	engine.PutOntoBattlefield(g, 0, "Humility")
	clone := g.Clone()

	engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)

	if !engine.HasKeyword(g, bears, engine.KeywordIndestructible) {
		t.Errorf("Grizzly Bears isn't indestructible in the game, with a counter put after Humility entered")
	}
	if engine.HasKeyword(clone, bears, engine.KeywordIndestructible) {
		t.Errorf("Grizzly Bears is indestructible in the clone, whose counters were all put before Humility entered")
	}
	if got := clone.Counters(bears, engine.CounterKindIndestructible); got != 1 {
		t.Errorf("Counters(Grizzly Bears, indestructible) in the clone = %d, want 1", got)
	}
}
