package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestKappaCannoneerCostsATapOfAnArtifactForEachGenericMana checks "Improvise" (702.126a) and "Whenever this creature or another artifact you control enters, put a +1/+1 counter on this creature. It can't be blocked this turn.".
func TestKappaCannoneerCostsATapOfAnArtifactForEachGenericMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Kappa Cannoneer"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Island"},
			{Card: "Gingerbrute"}, {Card: "Gingerbrute"}, {Card: "Gingerbrute"}, {Card: "Gingerbrute"}, {Card: "Gingerbrute"},
		},
	})

	mustCastFromHandAndResolve(t, g)

	if got, want := tappedPermanents(g), 6; got != want { // the Island for {U} and five artifacts for {5}
		t.Errorf("tapped permanents after casting = %d, want %d", got, want)
	}
	cannoneer := mustPermanentNamed(t, g, 0, "Kappa Cannoneer")
	if got, want := cannoneer.Counters.Of(model.CounterKindPlusOnePlusOne), 1; got != want {
		t.Errorf("+1/+1 counters after it entered = %d, want %d", got, want)
	}
}

// TestKappaCannoneerGrowsForAnArtifactItsControllerControlsEntering checks "Whenever this creature or another artifact you control enters": not a creature that is no artifact,
// and not an opponent's artifact.
func TestKappaCannoneerGrowsForAnArtifactItsControllerControlsEntering(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caster   model.PlayerID
		card     string
		counters int
	}{
		{name: "another artifact of yours", caster: 0, card: "Gingerbrute", counters: 1},
		{name: "a creature that is no artifact", caster: 0, card: "Grizzly Bears"},
		{name: "an opponent's artifact", caster: 1, card: "Gingerbrute"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			players := []engine.PlayerStart{{Life: 20}, {Life: 20}}
			players[tc.caster].Hand = []string{tc.card}
			g := mustGameAt(t, engine.Start{
				Turn: 3, Active: tc.caster, Step: model.StepPrecombatMain, Players: players,
				Battlefield: []engine.Permanent{
					{Card: "Kappa Cannoneer"},
					{Card: "Forest", Owner: tc.caster, EnteredUnder: tc.caster}, {Card: "Forest", Owner: tc.caster, EnteredUnder: tc.caster},
				},
			})

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", tc.caster, tc.card, err)
			}
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, 0, "Kappa Cannoneer").Counters.Of(model.CounterKindPlusOnePlusOne); got != tc.counters {
				t.Errorf("+1/+1 counters = %d, want %d", got, tc.counters)
			}
		})
	}
}

// TestKappaCannoneerCantBeBlockedTheTurnAnArtifactEnters checks "It can't be blocked this turn.".
func TestKappaCannoneerCantBeBlockedTheTurnAnArtifactEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Gingerbrute"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Kappa Cannoneer"}, {Card: "Forest"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	})
	cannoneer, bears := g.Permanents(0)[0], g.Permanents(1)[0]
	mustCastFromHandAndResolve(t, g)
	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, g.Turn(), model.StepDeclareBlockers)

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: bears, Attacker: cannoneer}}); err == nil {
		t.Error("DeclareBlockers(1) blocking Kappa Cannoneer returned no error, want one: it can't be blocked")
	}
}
