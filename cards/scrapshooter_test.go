package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestScrapshooterPromisedAGiftHasTheOpponentDrawAndDestroys checks "Gift a card" (702.174a, 702.174b, 702.174e) and
// "When this creature enters, if the gift was promised, destroy target artifact or enchantment an opponent controls".
func TestScrapshooterPromisedAGiftHasTheOpponentDrawAndDestroys(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, giftStart("Scrapshooter", []string{"Forest", "Forest", "Forest"}, append(opponents("Sol Ring"), permanentsNamed("Mind Stone")...)...))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Optional: []int{0}, GiftTo: 1}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := len(g.Hand(1)); got != 1 {
		t.Errorf("len(Hand(1)) = %d, want the card of the gift", got)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	mustPermanentNamed(t, g, 0, "Mind Stone")
}

// TestScrapshooterDestroysOnlyWhatAnOpponentControls checks that its caster's own artifact isn't a target, their opponent having none.
func TestScrapshooterDestroysOnlyWhatAnOpponentControls(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, giftStart("Scrapshooter", []string{"Forest", "Forest", "Forest"}, permanentsNamed("Mind Stone")...))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Optional: []int{0}, GiftTo: 1}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Mind Stone")
}

// TestScrapshooterWithoutAGiftNeitherGivesNorDestroys checks that neither linked ability triggers unless the gift was promised (702.174b, 603.4).
func TestScrapshooterWithoutAGiftNeitherGivesNorDestroys(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Scrapshooter", []string{"Forest", "Forest", "Forest"}, opponents("Sol Ring")...))

	mustCast(t, g, "Scrapshooter")
	mustPass(t, g, 0)
	mustPass(t, g, 1)

	mustPermanentNamed(t, g, 0, "Scrapshooter")
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() as it enters = %q, want nothing: nothing was promised", names(g, got))
	}

	if got := len(g.Hand(1)); got != 0 {
		t.Errorf("len(Hand(1)) = %d, want no card: nothing was promised", got)
	}
	mustPermanentNamed(t, g, 1, "Sol Ring")
}

// TestScrapshooterGiftsTheOpponentChosen checks that the gift goes to the opponent chosen (702.174a), among several.
func TestScrapshooterGiftsTheOpponentChosen(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Forest", "Forest", "Forest")...)
	s.Players[0].Hand = []string{"Scrapshooter"}
	g := mustGameAt(t, s)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Optional: []int{0}, GiftTo: 2}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := []int{len(g.Hand(1)), len(g.Hand(2))}, []int{0, 1}; !slices.Equal(got, want) {
		t.Errorf("hands of the opponents = %v, want %v", got, want)
	}
}

// TestScrapshooterCannotPromiseItsOwnControllerAGift checks that the gift is promised to an opponent (702.174a).
func TestScrapshooterCannotPromiseItsOwnControllerAGift(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Scrapshooter", []string{"Forest", "Forest", "Forest"}))

	for _, to := range []model.PlayerID{0, 2} {
		if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Optional: []int{0}, GiftTo: to}); !errors.Is(err, engine.ErrNotAnOpponent) {
			t.Errorf("CastSpell(gift to player %d) error = %v, want %v", to, err, engine.ErrNotAnOpponent)
		}
	}
}

// promisingThePlayerListedLast has the gift promised to the last of the players offered, and chooses as [engine.DefaultChooser] does otherwise.
type promisingThePlayerListedLast struct{ engine.DefaultChooser }

func (p promisingThePlayerListedLast) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionCast && c.Options[0].Kind == choices.OptionKindPlayer {
		return []int{len(c.Options) - 1}, true
	}
	return p.DefaultChooser.Choose(v, c)
}

// TestScrapshooterAsksWhichOpponentIsPromisedTheGift checks that the caster of the listed cast with the gift chooses the opponent (601.2b, 702.174a).
func TestScrapshooterAsksWhichOpponentIsPromisedTheGift(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Forest", "Forest", "Forest")...)
	s.Players[0].Hand = []string{"Scrapshooter"}
	g := mustGameAt(t, s)
	g.SetChooser(promisingThePlayerListedLast{})

	actions := g.Actions(0)
	i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Kind == engine.ActionKindCast && len(a.Optional) > 0 })
	if i < 0 {
		t.Fatalf("Actions(0) = %v, want casting Scrapshooter with its gift listed", actions)
	}
	if err := g.Perform(0, actions[i]); err != nil {
		t.Fatalf("Perform() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := []int{len(g.Hand(1)), len(g.Hand(2))}, []int{0, 1}; !slices.Equal(got, want) {
		t.Errorf("hands of the opponents = %v, want %v", got, want)
	}
}
