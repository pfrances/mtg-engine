package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestShimmerMyrLetsItsControllerCastArtifactSpellsAsThoughTheyHadFlash checks "You may cast artifact spells as though they had flash.".
func TestShimmerMyrLetsItsControllerCastArtifactSpellsAsThoughTheyHadFlash(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		caster model.PlayerID
		spell  string
		cast   bool
	}{
		{name: "an artifact spell", caster: 0, spell: "Sol Ring", cast: true},
		{name: "a spell that is no artifact", caster: 0, spell: "Grizzly Bears", cast: false},
		{name: "an opponent's artifact spell", caster: 1, spell: "Sol Ring", cast: false},
	} {
		s := mainPhase(nil, permanentsNamed("Shimmer Myr")...)
		s.Active = 1 - test.caster
		s.Players[test.caster].Hand = []string{test.spell}
		s.Battlefield = append(s.Battlefield, slices.Repeat([]engine.Permanent{{Card: "Forest", Owner: test.caster, EnteredUnder: test.caster}}, 2)...)
		g := mustGameAt(t, s)
		mustPass(t, g, g.WaitsOn().Player) // the active player

		err := g.CastSpell(test.caster, g.Hand(test.caster)[0], engine.CastChoices{})

		if got := err == nil; got != test.cast {
			t.Errorf("%s: CastSpell() returned error %v, want a cast spell: %t", test.name, err, test.cast)
		}
	}
}
