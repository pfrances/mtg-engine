package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSpiritMantleGivesPlus1Plus1AndProtectionFromCreatures checks "Enchanted creature gets +1/+1 and has protection from creatures.".
func TestSpiritMantleGivesPlus1Plus1AndProtectionFromCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Spirit Mantle"}, permanentsNamed("Grizzly Bears", "Mother of Runes", "Plains", "Plains")...))
	bears, mother := g.Permanents(0)[0], g.Permanents(0)[1]

	mustCast(t, g, "Spirit Mantle", model.TargetObject(bears))
	mustResolveStack(t, g)

	if o := mustObject(t, g, bears); o.Power != 3 || o.Toughness != 3 {
		t.Errorf("Grizzly Bears is %d/%d, want 3/3", o.Power, o.Toughness)
	}
	err := g.ActivateAbility(0, mother, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}})
	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("ActivateAbility(0, Mother of Runes, Grizzly Bears) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
}
