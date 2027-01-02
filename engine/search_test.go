package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule701_23a_PathToExileLetsItsTargetsControllerSearchForABasicLand checks 701.23a, 701.24a, 608.2h: Path to Exile exiles its target,
// then that creature's controller searches their library for a basic land card, which DefaultChooser finds, and puts it onto the battlefield tapped, then shuffles.
func TestRule701_23a_PathToExileLetsItsTargetsControllerSearchForABasicLand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	before := g.LibrarySize(1)

	mustCastWith(t, g, 0, "Path to Exile", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorWhite)
	passAll(t, g)

	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	lands := g.Permanents(1)
	if got, want := names(g, lands), []string{"Island"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(1) = %q, want %q", got, want)
	}
	if tapped, _ := g.IsTapped(lands[0]); !tapped {
		t.Errorf("IsTapped(Island) = false, want true: it is put onto the battlefield tapped")
	}
	if got, want := g.LibrarySize(1), before-1; got != want {
		t.Errorf("LibrarySize(1) = %d, want %d", got, want)
	}
}

// mustNewGameOfForestsInMainPhase starts a four-player game in which every library holds only Forests, and moves it to player 0's first precombat main phase.
func mustNewGameOfForestsInMainPhase(t *testing.T) *engine.Game {
	t.Helper()

	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = []string{"Forest", "Forest", "Forest", "Forest", "Forest"}
	}
	g := mustNewGameFrom(t, engine.Config{}, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g
}

// TestRule701_23a_FarseekFindsOnlyALandOfTheSubtypesNamed checks 701.23a, 205.3i: Farseek searches for a Plains, Island, Swamp or Mountain card,
// so it finds the Swamp in a library of Forests, and puts it onto the battlefield tapped.
func TestRule701_23a_FarseekFindsOnlyALandOfTheSubtypesNamed(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfForestsInMainPhase(t)
	engine.PutOnTopOfLibrary(g, 0, "Swamp", "Forest")

	mustCastWithManaInPool(t, g, 0, "Farseek", model.ColorGreen, model.ColorGreen)
	passAll(t, g)

	lands := g.Permanents(0)
	if got, want := names(g, lands), []string{"Swamp"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(0) = %q, want %q", got, want)
	}
	if tapped, _ := g.IsTapped(lands[0]); !tapped {
		t.Errorf("IsTapped(Swamp) = false, want true")
	}
}

// TestNaturesLoreAndThreeVisitsPutAForestOntoTheBattlefieldUntapped checks Nature's Lore and Three Visits: each searches its caster's library for a Forest card,
// and puts it onto the battlefield untapped (110.5b).
func TestNaturesLoreAndThreeVisitsPutAForestOntoTheBattlefieldUntapped(t *testing.T) {
	t.Parallel()

	for _, card := range []string{"Nature's Lore", "Three Visits"} {
		t.Run(card, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t) // a library of Islands
			engine.PutOnTopOfLibrary(g, 0, "Forest", "Island")

			mustCastWithManaInPool(t, g, 0, card, model.ColorGreen, model.ColorGreen)
			passAll(t, g)

			lands := g.Permanents(0)
			if got, want := names(g, lands), []string{"Forest"}; !slices.Equal(got, want) {
				t.Fatalf("Permanents(0) = %q, want %q", got, want)
			}
			if tapped, _ := g.IsTapped(lands[0]); tapped {
				t.Errorf("IsTapped(Forest) = true, want false")
			}
		})
	}
}

// TestRule701_23d_DemonicTutorFindsTheCardItsCasterChooses checks 701.23a, 701.23d: Demonic Tutor has its caster search their library for a card, any one they choose,
// which they must find since the search is for a quantity of cards, and put it into their hand.
func TestRule701_23d_DemonicTutorFindsTheCardItsCasterChooses(t *testing.T) {
	t.Parallel()

	var mayFindNone []bool
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		mayFindNone = append(mayFindNone, c.Least == 0)
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == "Sol Ring" })}
	}})
	engine.PutOnTopOfLibrary(g, 0, "Sol Ring", "Island")
	before := g.LibrarySize(0)

	mustCastWithManaInPool(t, g, 0, "Demonic Tutor", model.ColorBlack, model.ColorBlack)
	passAll(t, g)

	if got := names(g, g.Hand(0)); !slices.Contains(got, "Sol Ring") {
		t.Errorf("Hand(0) = %q, want it to hold Sol Ring", got)
	}
	if got, want := g.LibrarySize(0), before-1; got != want {
		t.Errorf("LibrarySize(0) = %d, want %d", got, want)
	}
	if want := []bool{false}; !slices.Equal(mayFindNone, want) {
		t.Errorf("searched, allowed to find none %v, want %v", mayFindNone, want)
	}
}

// TestRule701_23b_ASearchForCardsWithAStatedQualityMayFindAnyNumberUpToThoseAskedFor checks 701.23b: Cultivate's controller, who searches for up to two basic land cards,
// may find both Forests of their library, one or none; [engine.DefaultChooser] finds as many as it may.
func TestRule701_23b_ASearchForCardsWithAStatedQualityMayFindAnyNumberUpToThoseAskedFor(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		choose      []int // nil for what DefaultChooser chooses
		battlefield []string
		hand        []string
	}{
		{name: "both", battlefield: []string{"Forest"}, hand: []string{"Forest"}},
		{name: "one", choose: []int{1}, battlefield: []string{"Forest"}},
		{name: "none", choose: []int{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var bounds [][2]int
			g := mustResolveASearch(t, searchBounds(&bounds, tc.choose), "Cultivate", []model.Color{model.ColorGreen, model.ColorGreen, model.ColorGreen},
				[]string{"Forest", "Forest", "Grizzly Bears"})

			if got, want := bounds, [][2]int{{0, 2}}; !slices.Equal(got, want) {
				t.Errorf("asked to find at least and at most %v, want %v", got, want)
			}
			if got := names(g, g.Permanents(0)); !slices.Equal(got, tc.battlefield) {
				t.Errorf("Permanents(0) = %q, want %q", got, tc.battlefield)
			}
			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.hand)
			}
		})
	}
}

// TestRule701_23d_ASearchForAQuantityOfCardsFindsThatManyOrAllThereAre checks 701.23d: a player who searches for two cards must find two of the three
// their library holds, and the one of a library that holds one.
func TestRule701_23d_ASearchForAQuantityOfCardsFindsThatManyOrAllThereAre(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		library []string
		bounds  [][2]int
		found   int
	}{
		{name: "three_cards", library: []string{"Forest", "Grizzly Bears", "Island"}, bounds: [][2]int{{2, 2}}, found: 2},
		{name: "one_card", library: []string{"Forest"}, found: 1}, // the one way to find it, which no player is asked
		{name: "no_card", found: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var found []model.ObjectID
			var bounds [][2]int

			mustResolveASearch(t, searchBounds(&bounds, nil), "Probe", nil, tc.library, searchProbe(2, model.ObjectFilter{}, &found))

			if !slices.Equal(bounds, tc.bounds) {
				t.Errorf("asked to find at least and at most %v, want %v", bounds, tc.bounds)
			}
			if len(found) != tc.found {
				t.Errorf("Search(0, 2) found %v, want %d cards", found, tc.found)
			}
		})
	}
}

// TestRule107_1b_ASearchForANegativeNumberOfCardsFindsNone checks 107.1b: a number below zero is zero instead, so a search for it finds no card.
func TestRule107_1b_ASearchForANegativeNumberOfCardsFindsNone(t *testing.T) {
	t.Parallel()

	var found []model.ObjectID
	var bounds [][2]int
	basic := model.ObjectFilter{Supertypes: model.NewSupertypeSet(model.SupertypeBasic)}

	mustResolveASearch(t, searchBounds(&bounds, nil), "Probe", nil, []string{"Forest"}, searchProbe(-1, basic, &found))

	if len(found) != 0 || len(bounds) != 0 {
		t.Errorf("Search(0, -1, basic) found %v, asked %v, want nothing found and nothing asked", found, bounds)
	}
}

// searchProbe returns a sorcery whose controller searches for n cards that match, and keeps in found those they find.
func searchProbe(n int, f model.ObjectFilter, found *[]model.ObjectID) *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: "Probe", Types: model.NewTypeSet(model.CardTypeSorcery),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { *found = ctx.Search(ctx.You(), n, f) })}}})
}

// mustResolveASearch has player 0, whose library holds the cards given from the bottom up, cast the sorcery of the name, one of the fixtures or of own,
// with the mana given, and everyone pass until it has resolved.
func mustResolveASearch(t *testing.T, chooser engine.Chooser, name string, mana []model.Color, library []string, own ...*model.OracleCard) *engine.Game {
	t.Helper()

	g := mustNewGameFrom(t, engine.Config{Catalog: mustCatalog(t, own...), Chooser: chooser}, []engine.Deck{{Library: []string{"Island"}}, {Library: []string{"Island"}}})
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.EmptyLibrary(g, 0)
	engine.PutOnTopOfLibrary(g, 0, library...)
	mustCastWithManaInPool(t, g, 0, name, mana...)
	passAll(t, g)
	return g
}

// searchBounds chooses, of a search, the options given, nil being those [engine.DefaultChooser] would, and adds to bounds at least and at most how many the search lets it find.
func searchBounds(bounds *[][2]int, chosen []int) picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionSearch {
			return nil
		}
		*bounds = append(*bounds, [2]int{c.Least, c.Most})
		return chosen
	}}
}
