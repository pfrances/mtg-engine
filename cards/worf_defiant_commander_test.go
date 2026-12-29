package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestWorfDefiantCommanderCreatesAKlingonWarrior(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Worf, Defiant Commander"}}, {Life: 20}},
	}
	for _, land := range []string{"Plains", "Swamp", "Mountain", "Mountain", "Mountain"} {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: land})
	}
	g := mustGameAt(t, s)
	for _, id := range g.Permanents(0) {
		if err := g.TapForMana(0, id, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(0, %s) returned unexpected error: %v", mustObject(t, g, id).Name, err)
		}
	}
	mustCastFromHandAndResolve(t, g)

	permanents := g.Permanents(0)
	if got := mustObject(t, g, permanents[len(permanents)-1]).Name; got != "Klingon Warrior Token" {
		t.Errorf("last permanent of player 0 = %q, want a Klingon Warrior Token", got)
	}
}

func TestWorfDefiantCommanderExilesAsManyCardsAsOpponentsAttackedToPlayUntilTheEndOfTheNextTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, battlefrontStart("Worf, Defiant Commander"))
	mustAttackBoth(t, g)

	exiled := g.Exile()
	if len(exiled) != 2 {
		t.Fatalf("exiled cards = %q, want 2", names(g, exiled))
	}
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	if _, err := g.PlayLand(0, exiled[0]); err != nil {
		t.Errorf("PlayLand(0, exiled Island) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, 6, model.StepPrecombatMain)
	if _, err := g.PlayLand(0, exiled[1]); err != nil {
		t.Errorf("PlayLand(0, exiled Island) on the next turn returned unexpected error: %v", err)
	}
}
