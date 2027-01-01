package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const captainMarvel = "Captain Marvel, Apex Avenger"

// TestCaptainMarvelApexAvengerTakesTheCountersYouPutOnAnotherCreature checks "Whenever you put one or more counters on another creature ..., you may put the
// same number and kind of counters on Captain Marvel.", with the keywords.
func TestCaptainMarvelApexAvengerTakesTheCountersYouPutOnAnotherCreature(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chooser engine.Chooser
		want    int
	}{
		{"taken", engine.DefaultChooser{}, 2},
		{"declined", decliner{declined: []model.Action{model.ActionPutCounters}}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{"Nova Flame"}, with(lands("Mountain", 6), captainMarvel, "Grizzly Bears")...)
			g := mustGameChoosingAt(t, test.chooser, s)
			marvel := mustPermanentNamed(t, g, 0, captainMarvel)
			for _, k := range []model.Keyword{model.KeywordFlying, model.KeywordDoubleStrike, model.KeywordIndestructible} {
				if !marvel.Keywords.Has(k) {
					t.Errorf("%s keywords lack %v", captainMarvel, k)
				}
			}

			mustCastNovaFlame(t, g, "Grizzly Bears", 2)

			if got := countersOnNamed(g, 0, captainMarvel, model.CounterKindPlusOnePlusOne); got != test.want {
				t.Errorf("%s +1/+1 counters = %d, want %d", captainMarvel, got, test.want)
			}
		})
	}
}

// mustCastNovaFlame has player 0 cast Nova Flame with X on their creature and resolves the stack.
func mustCastNovaFlame(t *testing.T, g *engine.Game, target string, x int) {
	t.Helper()

	choices := engine.CastChoices{X: x, Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 0, target).ID)}}}
	if err := g.CastSpell(0, mustInHand(t, g, "Nova Flame"), choices); err != nil {
		t.Fatalf("CastSpell(0, Nova Flame) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// TestCaptainMarvelApexAvengerTakesEachKindOfCounter checks "the same number and kind".
func TestCaptainMarvelApexAvengerTakesEachKindOfCounter(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Wakanda Forever!"}, with(forests(6), captainMarvel)...)
	s.Players[0].Library = engine.NewLibrary("Forest", "Forest", "Forest", "Forest", "Forest", "Grizzly Bears")
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Wakanda Forever!")

	if got := countersOnNamed(g, 0, captainMarvel, model.CounterKindIndestructible); got != 1 {
		t.Errorf("%s indestructible counters = %d, want 1", captainMarvel, got)
	}
}

// TestCaptainMarvelApexAvengerTakesNoOtherCounters checks "you put", "another creature" and "if it's not a Kree".
func TestCaptainMarvelApexAvengerTakesNoOtherCounters(t *testing.T) {
	t.Parallel()

	t.Run("on herself", func(t *testing.T) {
		t.Parallel()

		g := mustGameAt(t, mainPhase([]string{"Nova Flame"}, with(lands("Mountain", 6), captainMarvel)...))

		mustCastNovaFlame(t, g, captainMarvel, 2)

		if got := countersOnNamed(g, 0, captainMarvel, model.CounterKindPlusOnePlusOne); got != 2 {
			t.Errorf("%s +1/+1 counters = %d, want 2", captainMarvel, got)
		}
	})
	t.Run("on a Kree", func(t *testing.T) {
		t.Parallel()

		g := mustGameAt(t, mainPhase([]string{"Nova Flame"}, with(lands("Mountain", 6), captainMarvel, "Captain Mar-Vell, Space-Born")...))

		mustCastNovaFlame(t, g, "Captain Mar-Vell, Space-Born", 2)

		if got := countersOnNamed(g, 0, captainMarvel, model.CounterKindPlusOnePlusOne); got != 0 {
			t.Errorf("%s +1/+1 counters = %d, want 0", captainMarvel, got)
		}
	})
	t.Run("on a noncreature", func(t *testing.T) {
		t.Parallel()

		g := mustGameAt(t, mainPhase([]string{"Everflowing Chalice"}, with(forests(2), captainMarvel)...))

		if err := g.CastSpell(0, mustInHand(t, g, "Everflowing Chalice"), engine.CastChoices{Times: []int{1}}); err != nil {
			t.Fatalf("CastSpell(0, Everflowing Chalice) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		if got := countersOnNamed(g, 0, "Everflowing Chalice", model.CounterKindCharge); got != 1 {
			t.Fatalf("Everflowing Chalice charge counters = %d, want 1", got)
		}
		if got := countersOnNamed(g, 0, captainMarvel, model.CounterKindCharge); got != 0 {
			t.Errorf("%s charge counters = %d, want 0", captainMarvel, got)
		}
	})
	t.Run("put by an opponent", func(t *testing.T) {
		t.Parallel()

		s := opponentsTurn("Nova Flame", []string{"Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain"}, captainMarvel)
		s.Battlefield = append(s.Battlefield, opponents("Grizzly Bears")...)
		g := mustGameAt(t, s)
		bears := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID

		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{X: 2, Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
			t.Fatalf("CastSpell(1, Nova Flame) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		if got := countersOnNamed(g, 0, captainMarvel, model.CounterKindPlusOnePlusOne); got != 0 {
			t.Errorf("%s +1/+1 counters = %d, want 0", captainMarvel, got)
		}
	})
}
