package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// leylineTyrant is Leyline Tyrant as far as it keeps mana.
func leylineTyrant() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Leyline Tyrant", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 2}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Dragon"), Power: 4, Toughness: 4,
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Oracle: "Flying\nYou don't lose unspent red mana as steps and phases end.\n" +
			"When this creature dies, you may pay any amount of {R}. When you do, it deals that much damage to any target.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.KeepUnspentMana{Players: model.You(), Color: model.ColorRed}}}}},
		},
	}), "the dies trigger")
}

// TestRule500_5_UnspentManaARuleKeepsStaysAsStepsAndTurnsEnd checks 500.5, 703.4q, 613.11: the unspent red mana of the player a rule keeps it for stays in their pool
// as the turn's steps end, the cleanup step included, while the rest of their mana and an opponent's red mana empty.
func TestRule500_5_UnspentManaARuleKeepsStaysAsStepsAndTurnsEnd(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		tyrant bool
		red    int
	}{
		{name: "kept", tyrant: true, red: 1},
		{name: "no_rule"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, nil)
			if tc.tyrant {
				engine.PutCardOntoBattlefield(g, 0, leylineTyrant())
			}
			for _, land := range []string{"Mountain", "Forest"} {
				if err := g.TapForMana(0, engine.PutOntoBattlefield(g, 0, land), engine.ManaChoice{}); err != nil {
					t.Fatalf("TapForMana(0, %s) returned unexpected error: %v", land, err)
				}
			}

			mustPass(t, g, 0)
			if err := g.TapForMana(1, engine.PutOntoBattlefield(g, 1, "Mountain"), engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana(1, Mountain) returned unexpected error: %v", err)
			}

			mustPassUntil(t, g, g.Turn()+1, model.StepUpkeep)

			if red, green := g.ManaInPool(0, model.ColorRed), g.ManaInPool(0, model.ColorGreen); red != tc.red || green != 0 {
				t.Errorf("ManaInPool(0) = %d red, %d green, want %d, 0", red, green, tc.red)
			}
			if got := g.ManaInPool(1, model.ColorRed); got != 0 {
				t.Errorf("ManaInPool(1, red) = %d, want 0: the rule is about player 0", got)
			}
		})
	}
}
