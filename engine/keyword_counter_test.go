package engine_test

// Keyword counters (122.1b): a counter that gives the permanent its keyword, in layer 6 (613.1f).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule122_1b_AKeywordCounterGivesItsKeyword checks 122.1b: a flying, a trample and an indestructible counter each give Grizzly Bears that keyword and no other.
func TestRule122_1b_AKeywordCounterGivesItsKeyword(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		counter engine.CounterKind
		keyword engine.Keyword
	}{
		{name: "flying", counter: engine.CounterKindFlying, keyword: engine.KeywordFlying},
		{name: "trample", counter: engine.CounterKindTrample, keyword: engine.KeywordTrample},
		{name: "indestructible", counter: engine.CounterKindIndestructible, keyword: engine.KeywordIndestructible},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			if engine.HasKeyword(g, bears, test.keyword) {
				t.Fatalf("Grizzly Bears has %v before it gets the counter", test.keyword)
			}

			engine.PutCounters(g, bears, test.counter, 1)

			for _, k := range []engine.Keyword{engine.KeywordFlying, engine.KeywordTrample, engine.KeywordIndestructible} {
				if got, want := engine.HasKeyword(g, bears, k), k == test.keyword; got != want {
					t.Errorf("Grizzly Bears has %v with a %s counter = %t, want %t", k, test.name, got, want)
				}
			}
		})
	}
}

// TestRule702_12b_AnIndestructibleCounterKeepsThePermanentFromBeingDestroyed checks 702.12b, 122.1b: Assassin's Trophy destroys Grizzly Bears, unless it has an indestructible counter.
func TestRule702_12b_AnIndestructibleCounterKeepsThePermanentFromBeingDestroyed(t *testing.T) {
	t.Parallel()

	for _, counter := range []bool{false, true} {
		t.Run(map[bool]string{false: "no_counter", true: "counter"}[counter], func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			if counter {
				engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)
			}

			mustCastWith(t, g, 0, "Assassin's Trophy", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, engine.ColorBlack, engine.ColorGreen)
			passAll(g)

			if got, want := controls(g, 1, bears), counter; got != want {
				t.Errorf("player 1 controls Grizzly Bears after Assassin's Trophy, with the counter = %t, want %t", got, want)
			}
		})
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

// TestRule613_7c_AKeywordCounterAppliesInTimestampOrderWithAbilityRemovingEffects checks 613.1f, 613.7c, 613.7a: Humility, which entered before the counter was put,
// doesn't remove the keyword the counter gives, as its effect has the earlier timestamp; Humility that enters after it does.
func TestRule613_7c_AKeywordCounterAppliesInTimestampOrderWithAbilityRemovingEffects(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name          string
		humilityFirst bool
		want          bool
	}{
		{name: "humility_first", humilityFirst: true, want: true},
		{name: "counter_first", humilityFirst: false, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			if test.humilityFirst {
				engine.PutOntoBattlefield(g, 0, "Humility")
				engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)
			} else {
				engine.PutCounters(g, bears, engine.CounterKindIndestructible, 1)
				engine.PutOntoBattlefield(g, 0, "Humility")
			}

			if got := engine.HasKeyword(g, bears, engine.KeywordIndestructible); got != test.want {
				t.Errorf("Grizzly Bears is indestructible with Humility %s the counter = %t, want %t", test.name, got, test.want)
			}
		})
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

// TestKeywordCounterKindsGiveTheirKeyword checks that a kind of keyword counter names the keyword it gives, and no other kind of counter does.
func TestKeywordCounterKindsGiveTheirKeyword(t *testing.T) {
	t.Parallel()

	if k, ok := model.CounterKindIndestructible.Keyword(); !ok || k != model.KeywordIndestructible {
		t.Errorf("CounterKindIndestructible.Keyword() = %v, %t, want indestructible", k, ok)
	}
	if k, ok := model.CounterKindPlusOnePlusOne.Keyword(); ok {
		t.Errorf("CounterKindPlusOnePlusOne.Keyword() = %v, true, want none", k)
	}
}
