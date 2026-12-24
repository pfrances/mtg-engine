package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestKorokGivesCreaturesPlusOneForEachOpponentAttacked(t *testing.T) {
	t.Parallel()

	s := battlefrontStart("Korok, Liberated Rage")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	mustAttackBoth(t, g)

	for _, id := range g.Permanents(0) {
		if p, q := g.Power(id), g.Toughness(id); p != 4 || q != 4 {
			t.Errorf("%s = %d/%d, want 4/4", g.Name(id), p, q)
		}
	}
	if id := g.Permanents(1)[0]; g.Power(id) != 3 || g.Toughness(id) != 3 {
		t.Errorf("an opponent's Hill Giant = %d/%d, want 3/3", g.Power(id), g.Toughness(id))
	}
}
