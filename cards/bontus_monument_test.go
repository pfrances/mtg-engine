package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBontusMonumentMakesBlackCreatureSpellsYouCastCostOneLess checks "Black creature spells you cast cost {1} less to cast.".
func TestBontusMonumentMakesBlackCreatureSpellsYouCastCostOneLess(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		caster  model.PlayerID
		card    string
		generic int
		targets [][]model.Target
	}{
		{0, "Severed Legion", 0, nil},
		{0, "Grizzly Bears", 1, nil},
		{0, "Diabolic Edict", 1, [][]model.Target{{model.TargetPlayer(1)}}},
		{1, "Severed Legion", 1, nil},
	} {
		s := mainPhase(nil, permanentsNamed("Bontu's Monument")...)
		s.Active = tc.caster
		s.Players[tc.caster].Hand = []string{tc.card}
		g := mustGameAt(t, s)

		var choices engine.CastChoices
		choices.Targets = tc.targets
		total, err := g.CastCost(tc.caster, g.Hand(tc.caster)[0], choices)
		if err != nil {
			t.Fatalf("CastCost(%d, %s) returned unexpected error: %v", tc.caster, tc.card, err)
		}
		if got := total.Cost.Mana.Generic; got != tc.generic {
			t.Errorf("player %d casts %s for %d generic mana, want %d", tc.caster, tc.card, got, tc.generic)
		}
	}
}

// TestBontusMonumentDrainsAsYouCastACreatureSpell checks "Whenever you cast a creature spell, each opponent loses 1 life and you gain 1 life.".
func TestBontusMonumentDrainsAsYouCastACreatureSpell(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		caster model.PlayerID
		card   string
		life   []int
	}{
		{0, "Grizzly Bears", []int{21, 19}},
		{0, "Careful Study", []int{20, 20}},
		{1, "Grizzly Bears", []int{20, 20}},
	} {
		s := mainPhase(nil, with(theirs("Island", "Island", "Forest"), "Bontu's Monument", "Island", "Island", "Forest")...)
		s.Active = tc.caster
		s.Players[tc.caster].Hand = []string{tc.card}
		g := mustGameAt(t, s)

		if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", tc.caster, tc.card, err)
		}
		mustResolveStack(t, g)

		if got := lifeOfEach(g); !slices.Equal(got, tc.life) {
			t.Errorf("player %d casting %s: life = %v, want %v", tc.caster, tc.card, got, tc.life)
		}
	}
}
