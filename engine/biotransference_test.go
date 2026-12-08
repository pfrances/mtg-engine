package engine_test

// Biotransference: "Creatures you control are artifacts in addition to their other types. The same is true for creature spells you control and creature cards you own that aren't on the
// battlefield. Whenever you cast an artifact spell, you lose 1 life and create a 2/2 black Necron Warrior artifact creature token." (603.2, 613.1d)

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_2_BiotransferenceTriggersOnAnArtifactSpellYouCast checks 603.2, 613.1d: with Biotransference, player 0 casting Sol Ring, an artifact, or Grizzly Bears, a creature spell
// that is an artifact on the stack only because of Biotransference, loses 1 life and creates a Necron Warrior, a 2/2 black artifact creature token.
func TestRule603_2_BiotransferenceTriggersOnAnArtifactSpellYouCast(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		spell string
		mana  []engine.Color
	}{
		{"Sol Ring", []engine.Color{engine.ColorColorless}},
		{"Grizzly Bears", []engine.Color{engine.ColorGreen, engine.ColorColorless}},
	} {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Biotransference")
			life := g.Life(0)

			mustCastWith(t, g, 0, tc.spell, engine.CastChoices{}, tc.mana...)
			resolveStack(t, g)

			if got := g.Life(0); got != life-1 {
				t.Errorf("Life(0) after casting %s = %d, want %d", tc.spell, got, life-1)
			}
			var warrior engine.ObjectID
			for _, id := range g.Permanents(0) {
				if g.Name(id) == "Necron Warrior Token" {
					warrior = id
				}
			}
			if warrior == 0 {
				t.Fatalf("Permanents(0) = %q after casting %s, want a Necron Warrior token", permanentNames(g, 0), tc.spell)
			}
			wantPower(t, g, warrior, 2, 2, "the Necron Warrior")
			if !engine.HasType(g, warrior, engine.CardTypeArtifact) || !engine.HasType(g, warrior, engine.CardTypeCreature) || !engine.HasSubtype(g, warrior, "Warrior") || engine.Colors(g, warrior) != model.NewColors(model.ColorBlack) {
				t.Errorf("the Necron Warrior is an artifact = %t, a creature = %t, a Warrior = %t, black = %t, want a black Warrior artifact creature", engine.HasType(g, warrior, engine.CardTypeArtifact),
					engine.HasType(g, warrior, engine.CardTypeCreature), engine.HasSubtype(g, warrior, "Warrior"), engine.Colors(g, warrior) == model.NewColors(model.ColorBlack))
			}
		})
	}
}
