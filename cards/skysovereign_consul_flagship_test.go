package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSkysovereignDealsDamageAsItEnters checks "Whenever Skysovereign enters or attacks, it deals 3 damage to target creature or planeswalker an opponent controls.".
func TestSkysovereignDealsDamageAsItEnters(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		theirs []string
		want   int
	}{{theirs: []string{"Hill Giant"}, want: 1}, {want: 0}} {
		permanents := append(append(lands("Forest", 5), permanentsNamed("Grizzly Bears")...), theirs(test.theirs...)...)
		g := mustGameChoosingAt(t, targeting{"Grizzly Bears", "Hill Giant"}, mainPhase([]string{"Skysovereign, Consul Flagship"}, permanents...))

		mustCastAndResolve(t, g, "Skysovereign, Consul Flagship")

		if got := len(g.Graveyard(1)); got != test.want {
			t.Errorf("against %q: %d cards in Graveyard(1), want %d", test.theirs, got, test.want)
		}
		if got := countNamed(g, 0, "Grizzly Bears"); got != 1 {
			t.Errorf("against %q: its controller's Grizzly Bears was destroyed", test.theirs)
		}
	}
}

// TestSkysovereignDealsDamageAsItAttacks checks "or attacks", once crewed (Crew 3).
func TestSkysovereignDealsDamageAsItAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Grizzly Bears"}, mainPhase(nil, append(permanentsNamed("Skysovereign, Consul Flagship", "Hill Giant"), theirs("Grizzly Bears")...)...))
	ship, crew := mustPermanentNamed(t, g, 0, "Skysovereign, Consul Flagship").ID, mustPermanentNamed(t, g, 0, "Hill Giant").ID
	if err := g.ActivateAbility(0, ship, 2, engine.CastChoices{Paid: []model.ObjectID{crew}}); err != nil {
		t.Fatalf("ActivateAbility(crew) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: ship, Defender: 1})
	mustResolveStack(t, g)

	if got := countNamed(g, 1, "Grizzly Bears"); got != 0 {
		t.Errorf("player 1 controls %d Grizzly Bears, want it destroyed", got)
	}
}

// TestSkysovereignDealsDamageToAPlaneswalker checks "or planeswalker": 3 damage takes three of its loyalty counters (120.3c).
func TestSkysovereignDealsDamageToAPlaneswalker(t *testing.T) {
	t.Parallel()

	karn := engine.Permanent{Card: "Karn, Living Legacy", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 4)}
	g := mustGameAt(t, mainPhase([]string{"Skysovereign, Consul Flagship"}, append(lands("Forest", 5), karn)...))

	mustCastAndResolve(t, g, "Skysovereign, Consul Flagship")

	if got := mustPermanentNamed(t, g, 1, "Karn, Living Legacy").Counters.Of(model.CounterKindLoyalty); got != 1 {
		t.Errorf("Karn has %d loyalty counters, want 1", got)
	}
}

// TestSkysovereignIsNotCrewedByTwoPower checks "Crew 3".
func TestSkysovereignIsNotCrewedByTwoPower(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Skysovereign, Consul Flagship", "Grizzly Bears")...))

	assertCantActivate(t, g, "Skysovereign, Consul Flagship", 2, engine.CastChoices{Paid: []model.ObjectID{g.Permanents(0)[1]}})
}
