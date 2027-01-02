package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule614_10_ATurnWhoseUntapStepIsSkippedStillBegins checks 614.10, 302.6: nothing of a skipped untap step happens, so a tapped permanent stays tapped,
// but the turn begins, so a creature its player controlled before it can attack.
func TestRule614_10_ATurnWhoseUntapStepIsSkippedStillBegins(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, stasis())}, engine.Start{
		Turn: 3, Active: 1, Step: model.StepEnd,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Stasis"}, {Card: "Island", Tapped: true}, {Card: "Grizzly Bears", SummoningSick: true}},
	})

	passRound(t, g) // to the upkeep of player 0's turn

	island, bears := mustPermanentNamed(t, g, "Island"), mustPermanentNamed(t, g, "Grizzly Bears")
	if tapped, _ := g.IsTapped(island); !tapped {
		t.Error("IsTapped(Island) after a skipped untap step = false, want true")
	}
	passAll(t, g) // upkeep
	passAll(t, g) // draw
	mustReachDeclareAttackers(t, g)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Errorf("DeclareAttackers(0, Grizzly Bears) returned unexpected error: %v", err)
	}
}

// TestRule500_11_ACombatStepWithAttackersCanBeSkipped checks 500.11, 614.10: a skip replaces the step as it would begin, also one that has something to do, here
// with an attacker to deal its damage. No printed card skips the combat damage step, so the test builds its own.
func TestRule500_11_ACombatStepWithAttackersCanBeSkipped(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, combatDamageSkipper())}, engine.Start{
		Turn: 3, Step: model.StepDeclareAttackers,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Combat Damage Skipper"}, {Card: "Grizzly Bears"}},
	})
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: mustPermanentNamed(t, g, "Grizzly Bears"), Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears) returned unexpected error: %v", err)
	}

	passRound(t, g) // to the declare blockers step, where player 1 has no creature to block with
	passRound(t, g)

	if s, life := g.Step(), g.Life(1); s != model.StepEndOfCombat || life != 20 {
		t.Errorf("step = %v with player 1 at %d life, want EndOfCombat at 20", s, life)
	}
}

// stasis is Stasis, without its upkeep cost.
func stasis() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name:     "Stasis",
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlue: 1}},
		Oracle:   "Players skip their untap steps.\nAt the beginning of your upkeep, sacrifice this enchantment unless you pay {U}.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{
				Effect: model.SkipStep("Players skip their untap steps.", model.APlayer(), model.StepUntap),
			}}}},
		},
	}), "its upkeep sacrifice unless {U} is paid")
}

// combatDamageSkipper is an artifact that reads "Players skip their combat damage steps".
func combatDamageSkipper() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:   "Combat Damage Skipper",
		Types:  model.NewTypeSet(model.CardTypeArtifact),
		Oracle: "Players skip their combat damage steps.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{
				Effect: model.SkipStep("Players skip their combat damage steps.", model.APlayer(), model.StepCombatDamage),
			}}}},
		},
	})
}
