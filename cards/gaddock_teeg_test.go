package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestGaddockTeegForbidsASpellWithXInItsManaCostThoughXIsZero checks "Noncreature spells with {X} in their mana costs can't be cast.":
// Stroke of Genius, of mana value 3 as Omniscience casts it, its X being 0, still has {X} in its mana cost (107.3b, 118.9c).
func TestGaddockTeegForbidsASpellWithXInItsManaCostThoughXIsZero(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		teeg []engine.Permanent
		want error
	}{
		{name: "with_gaddock_teeg", teeg: opponents("Gaddock Teeg"), want: spellcast.ErrProhibited},
		{name: "without_him"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{"Stroke of Genius"}, with(tc.teeg, "Omniscience")...))

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{
				Way:     spellcast.Way{AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost},
				Targets: [][]model.Target{{model.TargetPlayer(0)}},
			})

			if !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, Stroke of Genius, without paying its mana cost) error = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestGaddockTeegAllowsASpellWithXInAnAdditionalCostOnly checks "Noncreature spells with {X} in their mana costs can't be cast.":
// the X of Toxic Deluge is that of the life it has you pay, and its mana cost has none (107.3b).
func TestGaddockTeegAllowsASpellWithXInAnAdditionalCostOnly(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Toxic Deluge"}, with(opponents("Gaddock Teeg"), "Swamp", "Swamp", "Swamp")...))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: 1}); err != nil {
		t.Errorf("CastSpell(0, Toxic Deluge, X 1) error = %v, want none", err)
	}
}
