package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHolyMantleGivesPlus2Plus2AndProtectionFromCreatures checks "Enchanted creature gets +2/+2 and has protection from creatures":
// Mother of Runes, a creature, can't target the enchanted Grizzly Bears, which is 4/4.
func TestHolyMantleGivesPlus2Plus2AndProtectionFromCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Holy Mantle"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Mother of Runes"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}},
	})
	bears, mother := g.Permanents(0)[0], g.Permanents(0)[1]
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("CastSpell(0, Holy Mantle) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0)
	mustPass(t, g, 1)

	if o, _ := g.Object(bears); o.Power != 4 || o.Toughness != 4 {
		t.Errorf("Grizzly Bears is %d/%d, want 4/4", o.Power, o.Toughness)
	}
	err := g.ActivateAbility(0, mother, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}})
	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("ActivateAbility(0, Mother of Runes, Grizzly Bears) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
}
