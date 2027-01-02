package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWarstormSurgeHasAnEnteringCreatureDealDamageEqualToItsPower checks "Whenever a creature you control enters, it deals damage equal to its power to any
// target.": the creature is the source, so its lifelink and deathtouch apply (702.15b, 702.2b), and an opponent's creature triggers nothing.
func TestWarstormSurgeHasAnEnteringCreatureDealDamageEqualToItsPower(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		caster model.PlayerID
		life   int
		died   []string
	}{
		{name: "yours", life: 22, died: []string{"Craw Giant"}},
		{name: "an_opponents", caster: 1, life: 20},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, with(opponents("Craw Giant", "Swamp", "Swamp", "Swamp"), "Warstorm Surge", "Swamp", "Swamp", "Swamp")...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{"Vampire Nighthawk"}
			g := mustGameChoosingAt(t, targeting{"Craw Giant"}, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := names(g, g.Graveyard(1)); !slices.Equal(got, tc.died) {
				t.Errorf("Graveyard(1) = %q, want %q", got, tc.died)
			}
			if got := mustPlayer(t, g, 0).Life; got != tc.life {
				t.Errorf("life = %d, want %d", got, tc.life)
			}
		})
	}
}

// TestWarstormSurgeTriggersForEachCreatureThatEntersAtOnce checks that two creatures entering together each deal damage (603.2c, 603.6a).
func TestWarstormSurgeTriggersForEachCreatureThatEntersAtOnce(t *testing.T) {
	t.Parallel()

	g := mustReturnAtOnce(t, targeting{"Charix, the Raging Isle"}, []string{"Hill Giant", "Grizzly Bears"},
		append(permanentsNamed("Warstorm Surge"), opponents("Charix, the Raging Isle")...)...)

	if got := mustPermanentNamed(t, g, 1, "Charix, the Raging Isle").Damage; got != 5 {
		t.Errorf("damage on Charix = %d, want 3 and 2", got)
	}
}

// TestWarstormSurgeReadsTheCreatureAsItLastExisted checks that a creature gone before the ability resolves deals damage equal to the power it had (608.2h).
func TestWarstormSurgeReadsTheCreatureAsItLastExisted(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Craw Giant"}, mainPhase([]string{"Hill Giant", "Lightning Bolt"},
		with(opponents("Craw Giant"), "Warstorm Surge", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...))
	mustCast(t, g, "Hill Giant")
	passRound(t, g) // the spell resolves, and the Surge's ability is put on the stack
	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID))

	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(0)), []string{"Hill Giant", "Lightning Bolt"}; !slices.Equal(slices.Sorted(slices.Values(got)), want) {
		t.Fatalf("Graveyard(0) = %q, want %q", got, want)
	}
	if got := mustPermanentNamed(t, g, 1, "Craw Giant").Damage; got != 3 {
		t.Errorf("damage on Craw Giant = %d, want 3", got)
	}
}
