package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSamKirkInvestigatesForAnOpponentsCreatureSpell checks "Whenever an opponent casts a creature spell, investigate.".
func TestSamKirkInvestigatesForAnOpponentsCreatureSpell(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		caster model.PlayerID
		spell  string
		clues  int
	}{{1, "Grizzly Bears", 1}, {0, "Grizzly Bears", 0}, {1, "Sol Ring", 0}} {
		s := engine.Start{
			Turn: 3, Active: c.caster, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
			Battlefield: append(permanentsNamed("Sam Kirk, Xenoanthropologist"),
				engine.Permanent{Card: "Forest", Owner: c.caster, EnteredUnder: c.caster}, engine.Permanent{Card: "Forest", Owner: c.caster, EnteredUnder: c.caster}),
		}
		s.Players[c.caster].Hand = []string{c.spell}
		g := mustGameAt(t, s)

		if err := g.CastSpell(c.caster, g.Hand(c.caster)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", c.caster, c.spell, err)
		}
		mustResolveStack(t, g)

		if got := permanentsCount(g, "Clue Token"); got != c.clues {
			t.Errorf("player %d cast %s: %d Clue tokens, want %d", c.caster, c.spell, got, c.clues)
		}
	}
}
