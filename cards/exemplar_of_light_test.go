package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestExemplarOfLightDrawsOnceEachTurnForTheCountersPutOnIt checks "Whenever you gain life, put a +1/+1 counter on this creature." and "Whenever you put one or more
// +1/+1 counters on this creature, draw a card. This ability triggers only once each turn.": not for the second time that turn, and again the next.
func TestExemplarOfLightDrawsOnceEachTurnForTheCountersPutOnIt(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears", "Grizzly Bears", "Grizzly Bears"}, with(forests(6), "Exemplar of Light", "Dazzling Angel")...))
	library := len(g.Library(0))

	mustCastAndResolve(t, g, "Grizzly Bears") // Dazzling Angel gains 1 life

	if got := len(g.Library(0)); got != library-1 {
		t.Fatalf("library after the first counter = %d cards, want %d", got, library-1)
	}
	mustCastAndResolve(t, g, "Grizzly Bears")
	if got := powerToughness(t, g, "Exemplar of Light"); got != [2]int{5, 5} {
		t.Errorf("Exemplar of Light after two gains = %v, want 5/5", got)
	}
	if got := len(g.Library(0)); got != library-1 {
		t.Errorf("library after the second counter = %d cards, want %d: no card for it", got, library-1)
	}

	mustPassTo(t, g, 5, model.StepPrecombatMain) // player 0's next turn
	drawn := len(g.Library(0))
	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := len(g.Library(0)); got != drawn-1 {
		t.Errorf("library after a counter the next turn = %d cards, want %d", got, drawn-1)
	}
}

// TestExemplarOfLightStillHasTriggeredThisTurnUnderANewController checks that the limit is the object's: a change of control resets nothing.
func TestExemplarOfLightStillHasTriggeredThisTurnUnderANewController(t *testing.T) {
	t.Parallel()

	start := mainPhase([]string{"Act of Treason", "Radiant Fountain"}, permanentsNamed("Mountain", "Mountain", "Mountain")...)
	start.Battlefield = append(start.Battlefield, opponents("Exemplar of Light", "Plains", "Island")...)
	start.Players[1].Hand = []string{"Faithful Mending"}
	start.Players[1].Library = engine.NewLibrary("Forest", "Forest", "Forest", "Forest", "Forest")
	g := mustGameAt(t, start)
	mustPass(t, g, 0)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Faithful Mending) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	exemplar := mustPermanentNamed(t, g, 1, "Exemplar of Light").ID
	if got := mustObject(t, g, exemplar).Power; got != 4 {
		t.Fatalf("Exemplar of Light's power after its controller gained life = %d, want 4", got)
	}

	mustCast(t, g, "Act of Treason", model.TargetObject(exemplar))
	mustResolveStack(t, g)
	library := len(g.Library(0))
	mustPlayLandAndResolve(t, g)

	if got := mustObject(t, g, exemplar).Power; got != 5 {
		t.Fatalf("Exemplar of Light's power after its new controller gained life = %d, want 5", got)
	}
	if got := len(g.Library(0)); got != library {
		t.Errorf("library after its new controller's counter = %d cards, want %d: it triggered this turn", got, library)
	}
}

// TestExemplarOfLightDrawsNothingForAnOpponentsCounters checks "you put": the counters an opponent's Cold-Blooded Crew puts on it.
func TestExemplarOfLightDrawsNothingForAnOpponentsCounters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Cold-Blooded Crew", []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}, "Exemplar of Light"))
	library := len(g.Library(0))
	exemplar := mustPermanentNamed(t, g, 0, "Exemplar of Light").ID

	mustOpponentCastAndResolve(t, g)

	if got := mustObject(t, g, exemplar).Power; got != 5 {
		t.Fatalf("Exemplar of Light's power = %d, want 5 with the two counters", got)
	}
	if got := len(g.Library(0)); got != library {
		t.Errorf("library = %d cards, want %d", got, library)
	}
}

// TestExemplarOfLightDrawsForTheCounterItEntersWith checks "you put": a permanent's controller puts the counters it enters with (122.6a), as those Giada, Font of
// Hope has her controller's Angels enter with, whichever player that is.
func TestExemplarOfLightDrawsForTheCounterItEntersWith(t *testing.T) {
	t.Parallel()

	for name, p := range map[string]model.PlayerID{"first_player": 0, "second_player": 1} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			start := mainPhase(nil)
			start.Active = p
			start.Players[p].Hand = []string{"Exemplar of Light"}
			start.Players[p].Library = engine.NewLibrary("Forest", "Forest", "Forest")
			for _, name := range []string{"Giada, Font of Hope", "Plains", "Plains", "Plains", "Plains"} {
				start.Battlefield = append(start.Battlefield, engine.Permanent{Card: name, Owner: p, EnteredUnder: p})
			}
			g := mustGameAt(t, start)
			library := len(g.Library(p))

			if err := g.CastSpell(p, g.Hand(p)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(%d, Exemplar of Light) returned unexpected error: %v", p, err)
			}
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, p, "Exemplar of Light").Power; got != 4 {
				t.Fatalf("Exemplar of Light's power = %d, want 4 with Giada's counter", got)
			}
			if got := len(g.Library(p)); got != library-1 {
				t.Errorf("library = %d cards, want %d: drew for the counter it entered with", got, library-1)
			}
		})
	}
}
