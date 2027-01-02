package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule701_6a_DestinySpinnerKeepsCreatureAndEnchantmentSpellsOfItsControllerFromBeingCountered checks 701.6a, 101.2, 611.3a: Destiny Spinner's "Creature and enchantment spells
// you control can't be countered" is about the spells on the stack its filter matches, seen from it: player 1's Counterspell doesn't counter player 0's Grizzly Bears nor
// Phyrexian Arena under player 0's Spinner, and counters their Opt, an instant, their Bears under player 1's Spinner, and a Destiny Spinner cast with none on the battlefield,
// whose ability functions only there (ruling of 2020-01-24). Counterspell resolves either way: the spell that can't be countered stays on the stack.
func TestRule701_6a_DestinySpinnerKeepsCreatureAndEnchantmentSpellsOfItsControllerFromBeingCountered(t *testing.T) {
	t.Parallel()

	const none = -1
	tests := []struct {
		name      string
		spinner   model.PlayerID // who controls a Destiny Spinner on the battlefield; none for nobody
		spell     string
		mana      []model.Color
		countered bool
	}{
		{name: "a_creature_spell_of_its_controller", spinner: 0, spell: "Grizzly Bears", mana: mana(G, G)},
		{name: "an_enchantment_spell_of_its_controller", spinner: 0, spell: "Phyrexian Arena", mana: mana(B, B, B)},
		{name: "an_instant_of_its_controller", spinner: 0, spell: "Opt", mana: mana(U), countered: true},
		{name: "a_creature_spell_of_an_opponent", spinner: 1, spell: "Grizzly Bears", mana: mana(G, G), countered: true},
		{name: "destiny_spinner_as_a_spell", spinner: none, spell: "Destiny Spinner", mana: mana(G, G), countered: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			if tc.spinner != none {
				engine.PutOntoBattlefield(g, tc.spinner, "Destiny Spinner")
			}
			engine.PutOnTopOfLibrary(g, 0, "Plains") // what Opt has its caster draw
			spell := mustCastWith(t, g, 0, tc.spell, engine.CastChoices{}, tc.mana...)
			mustPass(t, g, 0) // player 1 receives priority
			mustCastWith(t, g, 1, "Counterspell", engine.CastChoices{Targets: oneEach(model.TargetObject(spell))}, U, U)

			passAll(t, g) // Counterspell resolves

			if got := slices.Contains(g.Stack(), spell); got == tc.countered {
				t.Errorf("Stack() holds %s = %t after Counterspell resolved, want %t", tc.spell, got, !tc.countered)
			}
			if got := names(g, g.Graveyard(0)); slices.Contains(got, tc.spell) != tc.countered {
				t.Errorf("Graveyard(0) = %q, want %s in it %t", got, tc.spell, tc.countered)
			}
		})
	}
}

// TestDestinySpinnerMakesALandAnElementalCreatureTheSizeOfItsControllersEnchantments checks Destiny Spinner's "{3}{G}: Target land you control becomes an X/X Elemental creature
// with trample and haste until end of turn, where X is the number of enchantments you control. It's still a land.", 613.1d, 613.4b: with the Spinner, an enchantment itself,
// and Phyrexian Arena, a Forest becomes a 2/2 Elemental land creature with trample and haste, still a Forest, which stays 2/2 when a third enchantment enters (ruling of 2020-01-24: X is locked in
// as the ability resolves), and is a land only once the turn ends.
func TestDestinySpinnerMakesALandAnElementalCreatureTheSizeOfItsControllersEnchantments(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spinner := engine.PutOntoBattlefield(g, 0, "Destiny Spinner")
	engine.PutOntoBattlefield(g, 0, "Phyrexian Arena")
	forest := engine.PutOntoBattlefield(g, 0, "Forest")
	for _, c := range mana(G, G, G, G) {
		engine.AddMana(g, 0, c)
	}
	if err := g.ActivateAbility(0, spinner, 1, engine.CastChoices{Targets: oneEach(model.TargetObject(forest))}); err != nil {
		t.Fatalf("ActivateAbility(0, Destiny Spinner) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	engine.PutOntoBattlefield(g, 0, "Phyrexian Arena")

	if !engine.HasType(g, forest, model.CardTypeCreature) || !engine.HasType(g, forest, model.CardTypeLand) {
		t.Errorf("Forest is a creature %t, a land %t, want both", engine.HasType(g, forest, model.CardTypeCreature), engine.HasType(g, forest, model.CardTypeLand))
	}
	if !engine.HasSubtype(g, forest, "Elemental") || !engine.HasSubtype(g, forest, "Forest") {
		t.Errorf("Forest is an Elemental %t, a Forest %t, want both", engine.HasSubtype(g, forest, "Elemental"), engine.HasSubtype(g, forest, "Forest"))
	}
	if g.Power(forest) != 2 || g.Toughness(forest) != 2 {
		t.Errorf("Forest is %d/%d, want 2/2", g.Power(forest), g.Toughness(forest))
	}
	if !engine.HasKeyword(g, forest, model.KeywordTrample) || !engine.HasKeyword(g, forest, model.KeywordHaste) {
		t.Errorf("Forest has trample %t, haste %t, want both", engine.HasKeyword(g, forest, model.KeywordTrample), engine.HasKeyword(g, forest, model.KeywordHaste))
	}
	mustPassUntil(t, g, 2, model.StepUpkeep)
	if engine.HasType(g, forest, model.CardTypeCreature) {
		t.Error("Forest is a creature on turn 2, want it a land only")
	}
}

// TestRule701_6a_ARuleAboutSpellsDoesntKeepAnAbilityFromBeingCountered checks 701.6a, 702.21a: "Spells you control can't be countered this turn", the effect Veil of Summer's resolution
// creates for player 1, is about spells only, so it doesn't keep Phyrexian Fleshgorger's ward from countering the triggered ability of player 1's Hullbreaker Horror that targets it,
// which an ability on the stack controlled by player 1 is not a spell.
func TestRule701_6a_ARuleAboutSpellsDoesntKeepAnAbilityFromBeingCountered(t *testing.T) {
	t.Parallel()

	var fleshgorger model.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionChooseMode {
			return []int{0} // "Return target nonland permanent to its owner's hand."
		}
		if c.Purpose.Action == model.ActionTarget {
			return indexes(c, fleshgorger)
		}
		return nil
	}})
	fleshgorger = engine.PutOntoBattlefield(g, 0, "Phyrexian Fleshgorger")
	horror := engine.PutOntoBattlefield(g, 1, "Hullbreaker Horror")
	engine.Create(g, horror, 1, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{
		Scope: model.Matching{Zones: model.NewZoneSet(model.ZoneStack), Filter: model.ObjectFilter{Controller: model.You()}},
		Mod:   model.CantBeCountered{},
	}}})
	engine.SetLife(g, 1, 5)
	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Opt", engine.CastChoices{}, model.ColorBlue)
	resolveStack(t, g)

	if !controls(g, 0, fleshgorger) {
		t.Errorf("Permanents(0) = %q, want Phyrexian Fleshgorger: ward countered the Horror's ability", permanentNames(g, 0))
	}
}
