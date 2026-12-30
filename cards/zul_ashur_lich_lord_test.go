package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestZulAshurLetsYouCastAZombieCreatureCardFromYourGraveyardThisTurn checks "{T}: You may cast target Zombie creature card from your graveyard this turn.": no
// card that is no Zombie, none of an opponent's, and no more after the turn.
func TestZulAshurLetsYouCastAZombieCreatureCardFromYourGraveyardThisTurn(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(swamps(4), "Zul Ashur, Lich Lord")...)
	s.Players[0].Graveyard = []string{"Severed Legion", "Vengeful Dead", "Hill Giant"}
	s.Players[1].Graveyard = []string{"Khenra Eternal"}
	g := mustGameAt(t, s)
	zul := mustPermanentNamed(t, g, 0, "Zul Ashur, Lich Lord").ID

	var candidates []string
	for _, c := range g.ActivationOptions(0, zul, listedAbility(t, g, zul, 0), engine.CastChoices{}).Modes[0].Targets[0].Candidates {
		candidates = append(candidates, mustObject(t, g, c.Object).Name)
	}
	if slices.Sort(candidates); !slices.Equal(candidates, []string{"Severed Legion", "Vengeful Dead"}) {
		t.Fatalf("targets = %q, want the two Zombies of your graveyard", candidates)
	}
	legion := mustCardIn(t, g, 0, "Severed Legion")
	mustActivate(t, g, "Zul Ashur, Lich Lord", 1, targetingObject(legion))
	mustResolveStack(t, g)

	if err := g.CastSpell(0, mustCardIn(t, g, 0, "Vengeful Dead"), engine.CastChoices{}); err == nil {
		t.Error("CastSpell(Vengeful Dead), not targeted, returned no error, want one")
	}
	if err := g.CastSpell(0, legion, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Severed Legion) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPermanentNamed(t, g, 0, "Severed Legion")
}

// TestZulAshursPermissionEndsWithTheTurn checks "this turn".
func TestZulAshursPermissionEndsWithTheTurn(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(swamps(3), "Zul Ashur, Lich Lord")...)
	s.Players[0].Graveyard = []string{"Severed Legion"}
	g := mustGameAt(t, s)
	legion := mustCardIn(t, g, 0, "Severed Legion")
	mustActivate(t, g, "Zul Ashur, Lich Lord", 1, targetingObject(legion))
	mustResolveStack(t, g)

	mustPassTo(t, g, 5, model.StepPrecombatMain)

	if err := g.CastSpell(0, legion, engine.CastChoices{}); err == nil {
		t.Error("CastSpell(Severed Legion) returned no error in a later turn, want one")
	}
}

// TestZulAshurHasWardPayTwoLife checks "Ward—Pay 2 life.".
func TestZulAshurHasWardPayTwoLife(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		chooser engine.Chooser
		life    int
		dies    bool
	}{
		{"paid", nil, 18, true},
		{"not paid", decliner{declined: []model.Action{model.ActionPayLife}}, 20, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := opponentsTurn("Go for the Throat", []string{"Swamp", "Swamp"}, "Zul Ashur, Lich Lord")
			g := mustGameChoosingAt(t, tc.chooser, s)

			choices := targetingObject(mustPermanentNamed(t, g, 0, "Zul Ashur, Lich Lord").ID)
			if err := g.CastSpell(1, g.Hand(1)[0], choices); err != nil {
				t.Fatalf("CastSpell(1, Go for the Throat) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := mustPlayer(t, g, 1).Life; got != tc.life {
				t.Errorf("Player(1).Life = %d, want %d", got, tc.life)
			}
			if got := countNamed(g, 0, "Zul Ashur, Lich Lord") == 0; got != tc.dies {
				t.Errorf("Zul Ashur dies = %v, want %v", got, tc.dies)
			}
		})
	}
}
