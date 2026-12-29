package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestFerociousColonistGetsAsMuchAsTheOpponentsAttackedInTheCombat(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, battlefrontStart("Ferocious Colonist"))
	mustAttackBoth(t, g)

	colonist := g.Permanents(0)[0]
	if p, q := mustObject(t, g, colonist).Power, mustObject(t, g, colonist).Toughness; p != 2 || q != 3 {
		t.Errorf("Ferocious Colonist = %d/%d, want 2/3", p, q)
	}
}

func TestFerociousColonistCountsNoOpponentOfAnEarlierCombat(t *testing.T) {
	t.Parallel()

	s := assaultStart(model.StepPrecombatMain)
	s.Players = []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}}
	s.Battlefield[len(s.Battlefield)-1].Card = "Ferocious Colonist"
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears"})
	g := mustGameAt(t, s)
	creatures := g.Permanents(0)
	colonist, bears := creatures[len(creatures)-2], creatures[len(creatures)-1]
	attack := func(attacks ...engine.Attack) {
		t.Helper()

		mustPassTo(t, g, g.Turn(), model.StepBeginningOfCombat)
		passRound(g)
		if err := g.DeclareAttackers(0, attacks); err != nil {
			t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
		}
		mustResolveStack(t, g)
	}
	attack(engine.Attack{Attacker: bears, Defender: 1})
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	mustActivateAssault(t, g)
	attack(engine.Attack{Attacker: colonist, Defender: 2})

	if p, q := mustObject(t, g, colonist).Power, mustObject(t, g, colonist).Toughness; p != 1 || q != 2 {
		t.Errorf("Ferocious Colonist = %d/%d, want 1/2", p, q)
	}
}
