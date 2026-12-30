package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMagmaquakeDealsXDamageToCreaturesWithoutFlyingAndPlaneswalkers checks "Magmaquake deals X damage to each creature without flying and each planeswalker.":
// its caster's too, but no flier and no player.
func TestMagmaquakeDealsXDamageToCreaturesWithoutFlyingAndPlaneswalkers(t *testing.T) {
	t.Parallel()

	walker := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 3)}
	g := mustGameAt(t, spellStart("Magmaquake", []string{"Mountain", "Mountain", "Mountain"},
		append(opponents("Serra Angel", "Craw Giant"), walker, engine.Permanent{Card: "Hill Giant"})...))

	var choices engine.CastChoices
	choices.X = 1
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(0, Magmaquake) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	got := []int{
		mustPermanentNamed(t, g, 0, "Hill Giant").Damage,
		mustPermanentNamed(t, g, 1, "Craw Giant").Damage,
		mustPermanentNamed(t, g, 1, "Serra Angel").Damage,
		mustPermanentNamed(t, g, 1, "Liliana, the Last Hope").Counters.Of(model.CounterKindLoyalty),
	}
	if want := []int{1, 1, 0, 2}; !slices.Equal(got, want) {
		t.Errorf("damage on Hill Giant, Craw Giant and Serra Angel, then Liliana's loyalty = %v, want %v", got, want)
	}
	if got, want := lifeOfEach(g), []int{20, 20}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}
