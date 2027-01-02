package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPlazaOfHeroesAddsMana checks "{T}: Add {C}.", "{T}: Add one mana of any color. Spend this mana only to cast a legendary spell." and "{T}: Add one mana
// of any color among legendary permanents you control.": Padeem, Consul of Innovation is blue.
func TestPlazaOfHeroesAddsMana(t *testing.T) {
	t.Parallel()

	const padeem = "Padeem, Consul of Innovation"
	yours, theirs := engine.Permanent{Card: padeem}, engine.Permanent{Card: padeem, Owner: 1, EnteredUnder: 1}
	tests := []struct {
		name   string
		card   string
		others []engine.Permanent
		target []model.Target
		want   error
	}{
		{name: "colorless", card: "Sol Ring"},
		{name: "any_color_for_a_legendary_spell", card: padeem, others: lands("Mountain", 3)},
		{name: "not_for_a_spell_that_is_not_legendary", card: "Opt", want: engine.ErrNotEnoughMana},
		{name: "a_color_among_your_legendary_permanents", card: "Opt", others: []engine.Permanent{yours}},
		{name: "not_another_color", card: "Lightning Bolt", others: []engine.Permanent{yours}, target: []model.Target{model.TargetPlayer(1)}, want: engine.ErrNotEnoughMana},
		{name: "not_among_their_permanents", card: "Opt", others: []engine.Permanent{theirs}, want: engine.ErrNotEnoughMana},
		{name: "not_among_permanents_that_are_not_legendary", card: "Opt", others: []engine.Permanent{{Card: "Merfolk of the Pearl Trident"}}, want: engine.ErrNotEnoughMana},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{tc.card}, append([]engine.Permanent{{Card: "Plaza of Heroes"}}, tc.others...)...))
			var choices engine.CastChoices
			if tc.target != nil {
				choices.Targets = [][]model.Target{tc.target}
			}

			if err := g.CastSpell(0, g.Hand(0)[0], choices); !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, %s) error = %v, want %v", tc.card, err, tc.want)
			}
		})
	}
}

// TestPlazaOfHeroesIsExiledToProtectALegendaryCreature checks "{3}, {T}, Exile this land: Target legendary creature gains hexproof and indestructible until end
// of turn.".
func TestPlazaOfHeroesIsExiledToProtectALegendaryCreature(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, append(lands("Mountain", 3), engine.Permanent{Card: "Plaza of Heroes"}, engine.Permanent{Card: "Padeem, Consul of Innovation"}, engine.Permanent{Card: "Hill Giant"})...)
	s.Players[0].Library = engine.NewLibrary("Island", "Island")
	s.Players[1].Library = engine.NewLibrary("Island", "Island")
	g := mustGameAt(t, s)
	creature := func(name string) model.Target { return model.TargetObject(mustPermanentNamed(t, g, 0, name).ID) }
	assertCantActivate(t, g, "Plaza of Heroes", 3, engine.CastChoices{Targets: [][]model.Target{{creature("Hill Giant")}}})

	mustActivateAndResolve(t, g, "Plaza of Heroes", 3, creature("Padeem, Consul of Innovation"))

	if got, want := names(g, g.Exile()), []string{"Plaza of Heroes"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	protected := model.NewKeywordSet(model.KeywordHexproof, model.KeywordIndestructible)
	if got := mustPermanentNamed(t, g, 0, "Padeem, Consul of Innovation").Keywords; got&protected != protected {
		t.Errorf("Padeem's keywords = %v, want hexproof and indestructible", got)
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	if got := mustPermanentNamed(t, g, 0, "Padeem, Consul of Innovation").Keywords; got&protected != 0 {
		t.Errorf("Padeem's keywords on the next turn = %v, want neither", got)
	}
}

// TestPlazaOfHeroesProtectionHasItsCostAndItsTarget checks "{3}, {T}" and "Target legendary creature".
func TestPlazaOfHeroesProtectionHasItsCostAndItsTarget(t *testing.T) {
	t.Parallel()

	const padeem, spear = "Padeem, Consul of Innovation", "The Spear of Bashenga"
	tests := []struct {
		name   string
		lands  int
		tapped bool
		target string
	}{
		{name: "three_mana", lands: 2, target: padeem},
		{name: "tapping_the_plaza", lands: 3, tapped: true, target: padeem},
		{name: "a_creature", lands: 3, target: spear},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			plaza := engine.Permanent{Card: "Plaza of Heroes", Tapped: tc.tapped}
			g := mustGameAt(t, mainPhase(nil, append(lands("Mountain", tc.lands), plaza, engine.Permanent{Card: tc.target})...))
			target := model.TargetObject(mustPermanentNamed(t, g, 0, tc.target).ID)

			assertCantActivate(t, g, "Plaza of Heroes", 3, engine.CastChoices{Targets: [][]model.Target{{target}}})
		})
	}
}
