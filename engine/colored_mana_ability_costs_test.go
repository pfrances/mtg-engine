package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// tollOf is an enchantment whose controller's attacker may attack them only if its controller pays the mana: a cost of any mana the test says.
func tollOf(mana model.ManaCost) *model.OracleCard {
	creatures := model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}
	return model.Permanent(model.CopiableValues{
		Name:  "Test Toll",
		Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: creatures, Mod: model.CantAttackYouUnlessPaid{Mana: mana},
		}}}}},
	})
}

// symbolsOf is the mana cost of the colored mana symbols.
func symbolsOf(colors ...model.Color) model.ManaCost {
	var c model.ManaCost
	for _, color := range colors {
		c.Symbols[color]++
	}
	return c
}

// TestRule601_2h_AManaAbilityThatAsksColoredManaIsPaidWithOtherMana checks 601.2g-h, 605.3a, 107.4e: the hybrid mana a mana ability asks is paid with mana of one of its halves
// from other mana abilities, never with its own permanent's mana, and two that ask it pay each other in the order that works, whichever entered first.
func TestRule601_2h_AManaAbilityThatAsksColoredManaIsPaidWithOtherMana(t *testing.T) {
	t.Parallel()

	const white, blue, black = model.ColorWhite, model.ColorBlue, model.ColorBlack
	for _, tc := range []struct {
		name  string
		cost  model.ManaCost
		lands []string
		want  bool
	}{
		{name: "a_plains_pays_the_heath", cost: symbolsOf(black, black), lands: []string{"Plains", "Fetid Heath"}, want: true},
		{name: "the_heath_alone", cost: symbolsOf(black), lands: []string{"Fetid Heath"}},
		{name: "the_heath_and_a_forest", cost: symbolsOf(black), lands: []string{"Fetid Heath", "Forest"}},
		{name: "the_heath_never_pays_itself", cost: symbolsOf(white, white, white), lands: []string{"Plains", "Fetid Heath"}},
		// Plains pays the Gate's {W/U}, the Gate's {U} pays the Ruins' {U/B}: the Ruins entered first.
		{name: "two_filters_chain", cost: symbolsOf(blue, black, black), lands: []string{"Plains", "Sunken Ruins", "Mystic Gate"}, want: true},
		{name: "two_filters_chain_the_other_way", cost: symbolsOf(white, black, black), lands: []string{"Plains", "Mystic Gate", "Fetid Heath"}, want: true},
		// Island pays the Bluffs' {U/R} for {U}{U}, which brings nothing closer by itself: each {U} then pays the Gate's {W/U} or the Ruins' {U/B}.
		{name: "a_filter_first_doubles_what_two_others_ask", cost: symbolsOf(white, white, black, black), lands: []string{"Island", "Cascade Bluffs", "Mystic Gate", "Sunken Ruins"}, want: true},
		{name: "two_filters_add_no_more_than_three", cost: model.ManaCost{Generic: 4}, lands: []string{"Plains", "Sunken Ruins", "Mystic Gate"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := declareIntoToll(t, engine.DefaultChooser{}, tc.cost, tc.lands...)

			if got := err == nil; got != tc.want {
				t.Errorf("DeclareAttackers(0, into a toll) with %v error = %v, want paid %t", tc.lands, err, tc.want)
			}
			if !tc.want && !errors.Is(err, engine.ErrNotEnoughMana) {
				t.Errorf("DeclareAttackers(0, into a toll) with %v error = %v, want %v", tc.lands, err, engine.ErrNotEnoughMana)
			}
		})
	}
}

// declareIntoToll has player 0 attack player 1, whose toll asks the mana, with Grizzly Bears and the lands on the battlefield, and returns why the declaration was refused.
func declareIntoToll(t *testing.T, chooser engine.Chooser, cost model.ManaCost, lands ...string) error {
	t.Helper()

	battlefield := []engine.Permanent{{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Test Toll")}
	for _, name := range lands {
		battlefield = append(battlefield, engine.Permanent{Card: name})
	}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, tollOf(cost)), Chooser: chooser}, startAt(model.StepPrecombatMain, battlefield...))
	mustReachDeclareAttackers(t, g)
	return g.DeclareAttackers(0, []model.Attack{{Attacker: g.Permanents(0)[0], Defender: 1}})
}

// TestRule601_2b_TheHalfOfAHybridSymbolInAManaAbilityIsTheOneThatPaysTheCost checks 601.2b, 107.4e: the toll is {W}{B}{B}, and its player takes the Heath's {B}{B}:
// the Heath's {W/B} is announced as {B}, whose Swamp pays it, so that the Plains' {W} is left for the toll.
func TestRule601_2b_TheHalfOfAHybridSymbolInAManaAbilityIsTheOneThatPaysTheCost(t *testing.T) {
	t.Parallel()

	const blackBlack = 3 // the index of "Add {B}{B}" among the Heath's abilities
	var announced []model.Color
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionPayHybrid {
			announced = append(announced, c.Options[0].Color)
		}
		if c.Purpose.Action == model.ActionActivateMana {
			for i, o := range c.Options {
				if v.Name(o.Object) == "Fetid Heath" && o.Number == blackBlack {
					return []int{i}
				}
			}
		}
		return nil
	}}

	err := declareIntoToll(t, chooser, symbolsOf(model.ColorWhite, model.ColorBlack, model.ColorBlack), "Swamp", "Plains", "Fetid Heath")
	if err != nil {
		t.Errorf("DeclareAttackers(0, into a toll of {W}{B}{B}) error = %v, want nil", err)
	}
	if len(announced) != 1 || announced[0] != model.ColorBlack {
		t.Errorf("the {W/B} of Fetid Heath was offered %v first, want black", announced)
	}
}

// TestRule605_3a_AManaAbilityThatAsksColoredManaIsActivatedWithPriority checks 605.3a, 602.2b, 601.2b: Fetid Heath's {W/B} is paid from the pool, and refused without it,
// and {C} isn't mana of one of its halves (107.4e).
func TestRule605_3a_AManaAbilityThatAsksColoredManaIsActivatedWithPriority(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Fetid Heath"}, engine.Permanent{Card: "Swamp"}))
	heath, swamp := g.Permanents(0)[0], g.Permanents(0)[1]
	whiteBlack := engine.ManaChoice{Ability: 2}

	if err := g.TapForMana(0, heath, whiteBlack); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("TapForMana(0, Fetid Heath) with an empty pool error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	mustTapForMana(t, g, 0, swamp)
	if err := g.TapForMana(0, heath, whiteBlack); err != nil {
		t.Fatalf("TapForMana(0, Fetid Heath) with {B} returned unexpected error: %v", err)
	}
	if got, want := mustPlayer(t, g, 0).ManaPool, (model.Mana{model.ColorWhite: 1, model.ColorBlack: 1}); got != want {
		t.Errorf("Player(0).ManaPool = %v, want %v", got, want)
	}
}

// TestRule609_4b_ManaSpentAsThoughOfAnyColorPaysWhatAManaAbilityAsks checks 609.4b: under Chromatic Orrery a Forest's {G} pays Fetid Heath's {W/B}.
func TestRule609_4b_ManaSpentAsThoughOfAnyColorPaysWhatAManaAbilityAsks(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Fetid Heath"}, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Chromatic Orrery"}))
	mustTapForMana(t, g, 0, g.Permanents(0)[1])

	if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: 3}); err != nil {
		t.Fatalf("TapForMana(0, Fetid Heath) with {G} under Chromatic Orrery returned unexpected error: %v", err)
	}
	if got, want := mustPlayer(t, g, 0).ManaPool, (model.Mana{model.ColorBlack: 2}); got != want {
		t.Errorf("Player(0).ManaPool = %v, want %v", got, want)
	}
}
