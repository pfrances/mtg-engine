package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// testGreenFive is a {2}{G}{G}{G} artifact, more than the mana abilities the tests activate for it add.
func testGreenFive() *model.OracleCard {
	return costing("Test Green Five", model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorGreen: 3}})
}

// testEcho is "Whenever you tap a permanent for {C}, add an additional {C}.".
func testEcho() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Echo", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.TriggeredManaAbility{TapsFor: model.ColorColorless, Adds: model.Mana{model.ColorColorless: 1}}},
	})
}

// TestRule734_1_ARefusedCastReversesTheManaAbilitiesThatCanBe checks 734.1, 601.2h: a player who activates two Forests and Ancient Tomb for a {2}{G}{G}{G} spell, the Tomb before or between them,
// and stops short has the Forests' abilities reversed with the cast. The Tomb's, which dealt damage, stays: it is tapped, its mana is in the pool, with the {C}
// a triggered mana ability added for it (605.4a), the game's observer is told of it,
// Manabarbs' ability that it triggered is on the stack (117.5), and the cast returns ErrNotReversed.
func TestRule734_1_ARefusedCastReversesTheManaAbilitiesThatCanBe(t *testing.T) {
	t.Parallel()

	for _, order := range [][]string{{"Forest", "Ancient Tomb", "Forest"}, {"Ancient Tomb", "Forest", "Forest"}} {
		t.Run(order[0]+" first", func(t *testing.T) {
			t.Parallel()

			o := &observed{}
			s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Ancient Tomb"},
				engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"}, permanentOfPlayer(1, "Manabarbs"), engine.Permanent{Card: "Test Echo"})
			s.Players[0].Hand = []string{"Test Green Five"}
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, testGreenFive(), manabarbs(), testEcho()), Chooser: activating(order...), Observer: o}, s)
			forest, tomb := permanentNamed(g, 0, "Forest"), permanentNamed(g, 0, "Ancient Tomb")
			spell := inHand(t, g, 0, "Test Green Five")

			err := g.CastSpell(0, spell, engine.CastChoices{})

			if !errors.Is(err, engine.ErrNotEnoughMana) || !errors.Is(err, engine.ErrNotReversed) {
				t.Fatalf("CastSpell(0, Test Green Five) error = %v, want %v and %v", err, engine.ErrNotEnoughMana, engine.ErrNotReversed)
			}
			for _, id := range g.Permanents(0) {
				if tapped, _ := g.IsTapped(id); tapped && g.Name(id) == "Forest" {
					t.Error("IsTapped(Forest) = true, want false: its ability is reversed")
				}
			}
			if tapped, _ := g.IsTapped(tomb); !tapped {
				t.Error("IsTapped(Ancient Tomb) = false, want true: its damage can't be taken back")
			}
			if green, colorless := g.ManaInPool(0, model.ColorGreen), g.ManaInPool(0, model.ColorColorless); green != 0 || colorless != 3 {
				t.Errorf("ManaInPool(0) = %d green and %d colorless, want Ancient Tomb's {C}{C} and the {C} it brought alone", green, colorless)
			}
			if got := g.Stack(); len(got) != 1 {
				t.Errorf("Stack() = %q, want Manabarbs' ability for Ancient Tomb alone", names(g, got))
			}
			if got := g.Hand(0); !slices.Contains(got, spell) {
				t.Errorf("Hand(0) = %q, want the spell back in it", names(g, got))
			}
			if told, reversed := tapsOf(o.events(), tomb), tapsOf(o.events(), forest); len(told) == 0 || len(reversed) != 0 {
				t.Errorf("observer was told %v of Ancient Tomb and %v of the Forest, want the Tomb's tapping alone", told, reversed)
			}
		})
	}
}

// TestRule734_2_APlayerRetainsPriorityAfterARefusedCastThatSacrificedATreasure checks 734.2, 117.5: the player who sacrificed a Treasure for a cast and stopped
// has priority again, so the token is no longer in their graveyard (704.5d), and the observer is told of the sacrifice.
func TestRule734_2_APlayerRetainsPriorityAfterARefusedCastThatSacrificedATreasure(t *testing.T) {
	t.Parallel()

	o := &observed{}
	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Forest"})
	s.Players[0].Hand = []string{"Grizzly Bears"}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, model.TreasureToken()), Chooser: activating(treasureName), Observer: o}, s)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)

	err := g.CastSpell(0, inHand(t, g, 0, "Grizzly Bears"), engine.CastChoices{})

	if !errors.Is(err, engine.ErrNotReversed) {
		t.Fatalf("CastSpell(0, Grizzly Bears) error = %v, want %v", err, engine.ErrNotReversed)
	}
	if got := g.Graveyard(0); len(got) != 0 {
		t.Errorf("Graveyard(0) = %q, want the Treasure token gone", names(g, got))
	}
	if !slices.ContainsFunc(o.events(), func(e model.Event) bool { _, ok := e.(model.Sacrificed); return ok }) {
		t.Errorf("observer was told %v, want the Treasure's sacrifice", o.events())
	}
}

// testStar is a mana ability that asks mana and can't be reversed, "{1}, {T}, Sacrifice this artifact: Add one mana of any color.".
func testStar() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Star", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{Mana: model.Generic(1), Tap: true, SacrificeSelf: true}, Kind: model.ManaAbilityKindAnyColor}},
	})
}

// TestRule734_1_ManaSpentOnAnAbilityThatCantBeReversedKeepsItsSource checks 734.1: the Mountain's {R} paid the {1} of a sacrificed artifact's mana ability,
// so the Mountain stays tapped.
func TestRule734_1_ManaSpentOnAnAbilityThatCantBeReversedKeepsItsSource(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, costing("Test Green Three", model.ManaCost{Symbols: model.Mana{model.ColorGreen: 3}}), testStar()), activating("Mountain", "Test Star"),
		[]string{"Test Green Three"}, []string{"Mountain", "Test Star", "Forest", "Forest"}, nil)

	err := g.CastSpell(0, inHand(t, g, 0, "Test Green Three"), engine.CastChoices{})

	if !errors.Is(err, engine.ErrNotReversed) {
		t.Fatalf("CastSpell(0, Test Green Three) error = %v, want %v", err, engine.ErrNotReversed)
	}
	if tapped, _ := g.IsTapped(permanentNamed(g, 0, "Mountain")); !tapped {
		t.Error("IsTapped(Mountain) = false, want true: its mana was spent on the ability that stays")
	}
	if red, green := g.ManaInPool(0, model.ColorRed), g.ManaInPool(0, model.ColorGreen); red != 0 || green != 1 {
		t.Errorf("ManaInPool(0) = %d red and %d green, want the {G} of the sacrificed artifact alone", red, green)
	}
}
