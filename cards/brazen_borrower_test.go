package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestBrazenBorrowerCanBlockOnlyCreaturesWithFlying checks "This creature can block only creatures with flying." (509.1b).
func TestBrazenBorrowerCanBlockOnlyCreaturesWithFlying(t *testing.T) {
	t.Parallel()

	for attacker, want := range map[string]bool{"Hill Giant": false, "Serra Angel": true} {
		t.Run(attacker, func(t *testing.T) {
			t.Parallel()

			g, attacking, defending := mustAttackedGame(t, []string{attacker}, []string{"Brazen Borrower"})

			err := g.DeclareBlockers(1, []model.Block{{Blocker: defending[0], Attacker: attacking[0]}})
			if (err == nil) != want {
				t.Errorf("DeclareBlockers(1, Brazen Borrower blocks %s) returned error %v, want blocked %t", attacker, err, want)
			}
		})
	}
}

// TestPettyTheftReturnsAnOpponentsNonlandPermanent checks "Return target nonland permanent an opponent controls to its owner's hand.".
func TestPettyTheftReturnsAnOpponentsNonlandPermanent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Brazen Borrower"}, append(permanentsNamed("Island", "Island", "Grizzly Bears"), opponents("Hill Giant", "Forest")...)...))
	borrower := mustInHand(t, g, "Brazen Borrower")
	own := model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID)
	theft := engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: [][]model.Target{{own}}}
	if err := g.CastSpell(0, borrower, theft); err == nil {
		t.Fatalf("CastSpell(0, Petty Theft, your own creature) returned no error, want it refused")
	}
	theft.Targets[0][0] = model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID)
	if err := g.CastSpell(0, borrower, theft); err != nil {
		t.Fatalf("CastSpell(0, Petty Theft) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(1)), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Hand(1) = %q, want %q", got, want)
	}
}
