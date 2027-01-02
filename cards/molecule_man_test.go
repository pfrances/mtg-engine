package cards_test

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// miracleChooser reveals the cards it is offered to reveal and casts what it may if it is told to, and records who was asked to reveal what.
type miracleChooser struct {
	reveal, cast bool
	asked        *[]string // the player and the card of each choice to reveal
}

func (m miracleChooser) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	do := m.cast
	if c.Purpose.Action == model.ActionReveal {
		do = m.reveal
		*m.asked = append(*m.asked, fmt.Sprintf("%d %s", c.Player, nameOf(v, c.Object)))
	} else if c.Purpose.Action != model.ActionCast {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	if do {
		return []int{0}, true
	}
	return []int{}, true
}

// TestMoleculeManGivesMiracleToTheFirstCardYouDrawEachTurn checks "Nonland cards in your hand have miracle {0}.": the nonland card drawn first this turn may be
// revealed (702.94a, 702.94b) and then cast for {0}, with no land to pay with. Its owner alone is asked, and only about such a card.
func TestMoleculeManGivesMiracleToTheFirstCardYouDrawEachTurn(t *testing.T) {
	t.Parallel()

	const moleculeMan, giant = "Molecule Man", "Hill Giant"
	for _, tc := range []struct {
		name         string
		draws        string // the card of player 0's draw
		battlefield  []engine.Permanent
		reveal, cast bool
		asked        []string
		permanents   int // of player 0, afterwards
		seen         int // cards in player 0's hand that player 1 sees
	}{
		{name: "cast", draws: giant, battlefield: permanentsNamed(moleculeMan), reveal: true, cast: true, asked: []string{"0 Hill Giant"}, permanents: 2},
		{name: "revealed_not_cast", draws: giant, battlefield: permanentsNamed(moleculeMan), reveal: true, asked: []string{"0 Hill Giant"}, permanents: 1, seen: 1},
		{name: "not_revealed", draws: giant, battlefield: permanentsNamed(moleculeMan), asked: []string{"0 Hill Giant"}, permanents: 1},
		{name: "land", draws: "Forest", battlefield: permanentsNamed(moleculeMan), reveal: true, cast: true, permanents: 1},
		{name: "no_molecule_man", draws: giant, reveal: true, cast: true},
		{name: "a_card_with_another_keyword", draws: "Necrogen Rotpriest", reveal: true, cast: true}, // toxic is a keyword with a parameter too
		{name: "opponents_molecule_man", draws: giant, battlefield: theirs(moleculeMan), reveal: true, cast: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []string
			g := mustGameChoosingAt(t, miracleChooser{reveal: tc.reveal, cast: tc.cast, asked: &asked}, engine.Start{
				Turn: 3, Step: model.StepUpkeep,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(tc.draws)}, {Life: 20}},
				Battlefield: tc.battlefield,
			})

			passRound(g) // upkeep, then the draw of the draw step
			mustResolveStack(t, g)

			if !slices.Equal(asked, tc.asked) {
				t.Errorf("asked to reveal %q, want %q", asked, tc.asked)
			}
			if got := len(g.Permanents(0)); got != tc.permanents {
				t.Errorf("player 0 has %d permanents, want %d", got, tc.permanents)
			}
			seen := 0
			for _, id := range g.Hand(0) {
				if _, ok := g.ViewOf(1).Object(id); ok {
					seen++
				}
			}
			if seen != tc.seen {
				t.Errorf("player 1 sees %d cards of player 0's hand, want %d", seen, tc.seen)
			}
		})
	}
}

// TestMoleculeManGivesMiracleToTheFirstCardOfTheTurnOnly checks 702.94a: of the two cards Careful Study draws, the second has no miracle to reveal.
func TestMoleculeManGivesMiracleToTheFirstCardOfTheTurnOnly(t *testing.T) {
	t.Parallel()

	var asked []string
	s := carefulStudyStart("Molecule Man")
	s.Players[0].Library = engine.NewLibrary("Hill Giant", "Grizzly Bears")
	g := mustGameChoosingAt(t, miracleChooser{asked: &asked}, s)

	mustCastFromHandAndResolve(t, g)

	if want := []string{"0 Grizzly Bears"}; !slices.Equal(asked, want) {
		t.Errorf("asked to reveal %q, want %q", asked, want)
	}
}

// TestMoleculeMansMiracleCardStaysRevealedThroughBrainstorm checks 702.94b: the card stays revealed while its miracle ability waits to be put on the stack, so the
// opponent goes on knowing it in its owner's hand as Brainstorm has them put two other cards from it back on their library.
func TestMoleculeMansMiracleCardStaysRevealedThroughBrainstorm(t *testing.T) {
	t.Parallel()

	var asked []string
	g := mustGameChoosingAt(t, landsBackChooser{miracleChooser{reveal: true, asked: &asked}}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Brainstorm"}, Library: engine.NewLibrary("Forest", "Forest", "Hill Giant")}, {Life: 20}},
		Battlefield: permanentsNamed("Molecule Man", "Island"),
	})

	mustCast(t, g, "Brainstorm")
	passRound(g)

	if _, seen := g.ViewOf(1).Object(mustInHand(t, g, "Hill Giant")); !seen {
		t.Errorf("player 1 doesn't see Hill Giant, want it revealed while its miracle ability is on the stack")
	}
}

// TestMoleculeMansMiracleCardStaysRevealedAsAnotherOfItsNameLeaves checks 702.94b: the opponent doesn't lose track of the revealed Opt as its owner casts the other
// one in their hand with the miracle ability still on the stack, as it is revealed, so it isn't the one that left.
func TestMoleculeMansMiracleCardStaysRevealedAsAnotherOfItsNameLeaves(t *testing.T) {
	t.Parallel()

	var asked []string
	g := mustGameChoosingAt(t, miracleChooser{reveal: true, asked: &asked}, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Opt"}, Library: engine.NewLibrary("Forest", "Opt")}, {Life: 20}},
		Battlefield: permanentsNamed("Molecule Man", "Island"),
	})
	held := mustInHand(t, g, "Opt")

	passRound(g) // upkeep, then the draw of the draw step
	drawn := g.Hand(0)[slices.IndexFunc(g.Hand(0), func(id model.ObjectID) bool { return id != held })]
	if err := g.CastSpell(0, held, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Opt) returned unexpected error: %v", err)
	}

	if _, seen := g.ViewOf(1).Object(drawn); !seen {
		t.Errorf("player 1 doesn't see the Opt drawn, want it revealed while its miracle ability is on the stack")
	}
}

// landsBackChooser is a [miracleChooser] that puts Forests back on its library.
type landsBackChooser struct{ miracleChooser }

func (l landsBackChooser) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionChooseToPutOnTop {
		return l.miracleChooser.Choose(v, c)
	}
	var picked []int
	for i, o := range c.Options {
		if nameOf(v, o.Object) == "Forest" && len(picked) < c.Most {
			picked = append(picked, i)
		}
	}
	return picked, true
}
