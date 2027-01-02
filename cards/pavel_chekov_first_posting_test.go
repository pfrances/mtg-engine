package cards_test

import (
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// chekovChoices has Pavel Chekov's controller reveal or not as may says, each time they are asked, the first of may first, and once it says no more reveal;
// choose the kind of card at the index, 0 for land and 1 for nonland; and apply first the replacement whose text has first.
type chekovChoices struct {
	may   []bool
	kind  int
	first string
	asked int // how many times they were asked whether to reveal
}

func (c *chekovChoices) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action == model.ActionReveal {
		c.asked++
		if len(c.may) >= c.asked && !c.may[c.asked-1] {
			return nil, true
		}
		return []int{0}, true
	}
	if choice.Purpose.Action == model.ActionChooseCardKind {
		return []int{c.kind}, true
	}
	if choice.Purpose.Action == model.ActionApplyReplacement {
		return []int{slices.IndexFunc(choice.Options, func(o choices.Option) bool { return strings.Contains(o.Text, c.first) })}, true
	}
	return engine.DefaultChooser{}.Choose(v, choice)
}

const (
	revealLand = iota
	revealNonland
)

// chekovAt has player 0, who controls Pavel Chekov and the permanents named, hold the spell, with an Island and two Forests to cast it, and the library, the top card last.
func chekovAt(t *testing.T, c *chekovChoices, spell string, library []string, permanents ...string) *engine.Game {
	t.Helper()

	return mustGameChoosingAt(t, c, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{spell}, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary("Island", "Island")}},
		Battlefield: permanentsNamed(append([]string{"Pavel Chekov, First Posting", "Island", "Forest", "Forest"}, permanents...)...),
	})
}

// TestPavelChekovRevealsUntilACardOfTheKindChosen checks "you may instead choose land or nonland and reveal cards from the top of your library until you reveal a card
// of the chosen kind. Put that card into your hand and put all other cards revealed this way on the bottom of your library".
func TestPavelChekovRevealsUntilACardOfTheKindChosen(t *testing.T) {
	t.Parallel()

	library := []string{"Mountain", "Grizzly Bears", "Plains", "Swamp"}
	tests := []struct {
		name   string
		kind   int
		hand   string
		top    string // the card left on top of the library
		bottom []string
	}{
		{"nonland", revealNonland, "Grizzly Bears", "Mountain", []string{"Plains", "Swamp"}},
		{"land", revealLand, "Swamp", "Plains", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := chekovAt(t, &chekovChoices{kind: test.kind}, "Opt", library)

			mustCastAndResolve(t, g, "Opt")

			if got, want := names(g, g.Hand(0)), []string{test.hand}; !slices.Equal(got, want) {
				t.Errorf("Hand(0) = %v, want %v", got, want)
			}
			left := names(g, g.Library(0))
			if len(left) != 3 || left[len(left)-1] != test.top {
				t.Fatalf("Library(0) = %v, want 3 cards with %s on top", left, test.top)
			}
			bottom := left[:len(test.bottom)]
			slices.Sort(bottom)
			if !slices.Equal(bottom, test.bottom) {
				t.Errorf("bottom of the library = %v, want %v", bottom, test.bottom)
			}
		})
	}
}

func TestPavelChekovsControllerMayDrawInstead(t *testing.T) {
	t.Parallel()

	g := chekovAt(t, &chekovChoices{may: []bool{false}}, "Opt", []string{"Grizzly Bears", "Swamp"})

	mustCastAndResolve(t, g, "Opt")

	if got, want := names(g, g.Hand(0)), []string{"Swamp"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %v, want %v", got, want)
	}
	if got, want := names(g, g.Library(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Library(0) = %v, want %v", got, want)
	}
}

// TestPavelChekovPutsTheOtherCardsOnTheBottomInARandomOrder checks "in a random order": with no card of the kind, every card is revealed and put back in an order
// the game's random source gives, which is not the one they were in, for this seed.
func TestPavelChekovPutsTheOtherCardsOnTheBottomInARandomOrder(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Forest", "Plains", "Swamp", "Mountain", "Desert"}
	g := chekovAt(t, &chekovChoices{kind: revealNonland}, "Opt", library)

	mustCastAndResolve(t, g, "Opt")

	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("Hand(0) = %v, want empty: no card revealed is a nonland one", names(g, got))
	}
	got := names(g, g.Library(0))
	if slices.Equal(got, library) {
		t.Errorf("Library(0) = %v, want its cards in another order", got)
	}
	slices.Sort(got)
	if want := slices.Sorted(slices.Values(library)); !slices.Equal(got, want) {
		t.Errorf("Library(0) holds %v, want %v", got, want)
	}
}

// TestPavelChekovReplacesADrawFromAnEmptyLibrary checks 121.6a: the draw is replaced with no card there to draw, so none is drawn and its player doesn't lose (704.5b).
func TestPavelChekovReplacesADrawFromAnEmptyLibrary(t *testing.T) {
	t.Parallel()

	g := chekovAt(t, &chekovChoices{}, "Opt", nil)

	mustCastAndResolve(t, g, "Opt")

	if mustPlayer(t, g, 0).Lost {
		t.Errorf("Player(0).Lost = true, want false: the draw was replaced")
	}
}

// TestPavelChekovsCardIsNotDrawn checks 121.5: the card put into hand isn't drawn, so Niv-Mizzet, the Firemind's "Whenever you draw a card" doesn't trigger.
func TestPavelChekovsCardIsNotDrawn(t *testing.T) {
	t.Parallel()

	g := chekovAt(t, &chekovChoices{}, "Opt", []string{"Grizzly Bears", "Swamp"}, "Niv-Mizzet, the Firemind")

	mustCast(t, g, "Opt")
	passRound(t, g)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want empty: nothing was drawn", names(g, got))
	}
}

// TestPavelChekovFinishesRevealingBeforeTheNextDraw checks 121.6b: of the three cards Harmonize draws, each draw replaced takes its card before the next one begins.
func TestPavelChekovFinishesRevealingBeforeTheNextDraw(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Opt", "Plains", "Grizzly Bears", "Forest", "Swamp"}
	g := chekovAt(t, &chekovChoices{may: []bool{true, false, true}, kind: revealNonland}, "Harmonize", library, "Forest")

	mustCastAndResolve(t, g, "Harmonize")

	// The first draw reveals Swamp, Forest and Grizzly Bears, the second draws Plains, and the third reveals Opt.
	got := names(g, g.Hand(0))
	slices.Sort(got)
	if want := []string{"Grizzly Bears", "Opt", "Plains"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %v, want %v", got, want)
	}
}

// TestPavelChekovReplacesTheDrawOfHisControllersDrawStep checks 504.1 and 121.5: the turn's draw replaced, no card has been drawn in the draw step, so the one
// Howling Mine then has its controller draw is the first, which Alhammarret's Archive leaves alone.
func TestPavelChekovReplacesTheDrawOfHisControllersDrawStep(t *testing.T) {
	t.Parallel()

	choices := &chekovChoices{may: []bool{true, false}, kind: revealNonland, first: "draw two"}
	g := mustGameChoosingAt(t, choices, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island", "Plains", "Grizzly Bears", "Swamp")}, {Life: 20}},
		Battlefield: permanentsNamed("Pavel Chekov, First Posting", "Howling Mine", "Alhammarret's Archive"),
	})

	mustPassTo(t, g, 3, model.StepPrecombatMain)

	if got, want := choices.asked, 2; got != want {
		t.Errorf("asked to reveal %d times, want %d", got, want)
	}
	got := names(g, g.Hand(0))
	slices.Sort(got)
	if want := []string{"Grizzly Bears", "Plains"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %v, want %v", got, want)
	}
}

func TestPavelChekovLeavesAnOpponentsDrawsAlone(t *testing.T) {
	t.Parallel()

	choices := &chekovChoices{}
	g := chekovAt(t, choices, "Opt", []string{"Island", "Island"}, "Howling Mine")

	mustPassTo(t, g, 4, model.StepPrecombatMain)

	if got, want := choices.asked, 0; got != want {
		t.Errorf("asked to reveal %d times in the opponent's draw step, want %d", got, want)
	}
}

// TestPavelChekovAndAlhammarretsArchive checks 616.1: the player chooses which applies first. A draw the Archive makes into two is two draws, each of which
// Chekov may replace (121.2, 616.1g); a draw Chekov replaces is no draw to make into two (614.6); and Chekov declined has had its opportunity with the two
// draws the Archive then makes of it (614.5).
func TestPavelChekovAndAlhammarretsArchive(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Plains", "Grizzly Bears", "Forest", "Opt", "Swamp"}
	tests := []struct {
		name  string
		first string
		may   []bool
		asked int
		hand  []string
	}{
		{"the Archive first", "draw two", nil, 2, []string{"Grizzly Bears", "Opt"}},
		{"the Archive first, Chekov for the first draw alone", "draw two", []bool{true, false}, 2, []string{"Forest", "Opt"}},
		{"Chekov first", "reveal", nil, 1, []string{"Opt"}},
		{"Chekov declined first", "reveal", []bool{false}, 1, []string{"Opt", "Swamp"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			choices := &chekovChoices{may: test.may, kind: revealNonland, first: test.first}
			g := chekovAt(t, choices, "Opt", library, "Alhammarret's Archive")

			mustCastAndResolve(t, g, "Opt")

			if got, want := choices.asked, test.asked; got != want {
				t.Errorf("asked to reveal %d times, want %d", got, want)
			}
			got := names(g, g.Hand(0))
			slices.Sort(got)
			if !slices.Equal(got, test.hand) {
				t.Errorf("Hand(0) = %v, want %v", got, test.hand)
			}
		})
	}
}

// TestTwoPavelChekovs checks 614.6 and 614.5 with a Colossal Clone Master's copy of him: a draw one of them replaces is no draw left for the other to replace,
// and one the first declines the other may still replace.
func TestTwoPavelChekovs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		may   []bool
		asked int
		hand  []string
	}{
		{"the first accepts", nil, 1, []string{"Grizzly Bears"}},
		{"the first declines", []bool{false}, 2, []string{"Grizzly Bears"}},
		{"both decline", []bool{false, false}, 2, []string{"Swamp"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			choices := &chekovChoices{may: test.may, kind: revealNonland, first: "reveal"}
			g := mustGameChoosingAt(t, choices, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Colossal Clone Master", "Opt"}, Library: engine.NewLibrary("Grizzly Bears", "Swamp")}, {Life: 20}},
				Battlefield: permanentsNamed("Pavel Chekov, First Posting",
					"Forest", "Forest", "Forest", "Forest", "Forest", "Island", "Island", "Island"),
			})
			mustCastFromHandAndResolve(t, g)

			mustCastAndResolve(t, g, "Opt")

			if got, want := choices.asked, test.asked; got != want {
				t.Errorf("asked to reveal %d times, want %d", got, want)
			}
			if got := names(g, g.Hand(0)); !slices.Equal(got, test.hand) {
				t.Errorf("Hand(0) = %v, want %v", got, test.hand)
			}
		})
	}
}
