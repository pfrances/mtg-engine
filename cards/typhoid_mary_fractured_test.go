package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestTyphoidMaryChoosesAModeAtRandom checks "Whenever Typhoid Mary attacks, choose one at random.": nobody chooses it, and the game's seed decides.
func TestTyphoidMaryChoosesAModeAtRandom(t *testing.T) {
	t.Parallel()

	modes := map[int]bool{}
	asked := 0
	for seed := range uint64(30) {
		done := typhoidMarysModes(t, seed, choosingTheMode{asked: &asked}, false)
		if len(done) != 1 {
			t.Fatalf("seed %d: the modes that happened = %v, want one", seed, done)
		}
		modes[done[0]] = true
		if again := typhoidMarysModes(t, seed, choosingTheMode{asked: &asked}, false); !slices.Equal(again, done) {
			t.Errorf("seed %d: the modes %v the second time, want %v", seed, again, done)
		}
	}
	if len(modes) != 3 || asked != 0 {
		t.Errorf("over the seeds, the modes = %v and a player was asked %d times, want all three and never", modes, asked)
	}
}

// TestTyphoidMaryLetsYouChooseAfterYouDiscarded checks "If you discarded a card this turn, you choose one instead.".
func TestTyphoidMaryLetsYouChooseAfterYouDiscarded(t *testing.T) {
	t.Parallel()

	for want := range 3 {
		asked := 0
		if got := typhoidMarysModes(t, 1, choosingTheMode{mode: want, asked: &asked}, true); !slices.Equal(got, []int{want}) || asked != 1 {
			t.Errorf("the modes %v with the player asked %d times, want mode %d chosen once", got, asked, want)
		}
	}
}

// TestTyphoidMaryHasEachOpponentLoseLife checks "Each opponent loses 2 life", and you gain 2.
func TestTyphoidMaryHasEachOpponentLoseLife(t *testing.T) {
	t.Parallel()

	var drained [][]int
	for seed := range uint64(30) {
		g := mustGameConfiguredAt(t, engine.Config{Format: model.FormatNoCommander, Seed: seed}, threePlayers(permanentsNamed("Typhoid Mary, Fractured")...))
		mustPassTo(t, g, 3, model.StepDeclareAttackers)
		mustDeclareAttackers(t, g, model.Attack{Attacker: g.Permanents(0)[0], Defender: 1})
		mustResolveStack(t, g)
		if got := lifeOfEach(g); got[0] != 20 {
			drained = append(drained, got)
		}
	}

	if len(drained) == 0 {
		t.Fatal("no seed picks the life mode")
	}
	for _, got := range drained {
		if !slices.Equal(got, []int{22, 18, 18}) {
			t.Errorf("life = %v, want [22 18 18]", got)
		}
	}
}

// TestTyphoidMaryChoosesAtRandomAfterAnOpponentDiscarded checks "If you discarded a card": what an opponent discards doesn't count.
func TestTyphoidMaryChoosesAtRandomAfterAnOpponentDiscarded(t *testing.T) {
	t.Parallel()

	asked := 0
	s := mainPhase([]string{"Mind Rot"}, permanentsNamed("Typhoid Mary, Fractured", "Swamp", "Swamp", "Swamp")...)
	s.Players[1].Hand = []string{"Opt", "Opt"}
	g := mustGameConfiguredAt(t, engine.Config{Format: model.FormatNoCommander, Seed: 1, Chooser: choosingTheMode{asked: &asked}}, s)
	mustCast(t, g, "Mind Rot", model.TargetPlayer(1))
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Typhoid Mary, Fractured").ID, Defender: 1})
	mustResolveStack(t, g)

	if discarded := len(g.Graveyard(1)); discarded != 2 || asked != 0 {
		t.Errorf("player 1 discarded %d cards and player 0 was asked for a mode %d times, want 2 and never", discarded, asked)
	}
}

// TestTyphoidMaryDoesNothingAsAnotherCreatureAttacks checks "Whenever Typhoid Mary attacks".
func TestTyphoidMaryDoesNothingAsAnotherCreatureAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Typhoid Mary, Fractured", "Grizzly Bears")...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, Defender: 1})

	if got := len(g.Stack()); got != 0 {
		t.Errorf("the stack holds %d abilities, want none", got)
	}
}

// typhoidMarysModes attacks with Typhoid Mary, having discarded two cards earlier in the turn or not, and returns which of her modes happened:
// 0 for the Treasure, 1 for the card and 2 for the life.
func typhoidMarysModes(t *testing.T, seed uint64, chooser engine.Chooser, discarding bool) []int {
	t.Helper()

	var hand []string
	if discarding {
		hand = []string{"Careful Study"}
	}
	s := mainPhase(hand, permanentsNamed("Typhoid Mary, Fractured", "Island")...)
	g := mustGameConfiguredAt(t, engine.Config{Format: model.FormatNoCommander, Seed: seed, Chooser: chooser}, s)
	if discarding {
		mustCastAndResolve(t, g, "Careful Study")
	}
	cards := len(g.Hand(0))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Typhoid Mary, Fractured").ID, Defender: 1})
	mustResolveStack(t, g)

	var done []int
	if countNamed(g, 0, "Treasure Token") == 1 {
		done = append(done, 0)
	}
	if len(g.Hand(0)) == cards+1 {
		done = append(done, 1)
	}
	if got := lifeOfEach(g); slices.Equal(got, []int{22, 18}) {
		done = append(done, 2)
	}
	return done
}

// choosingTheMode chooses the mode of that number when asked for a mode, which it counts, and otherwise as [engine.DefaultChooser] does.
type choosingTheMode struct {
	engine.DefaultChooser

	mode  int
	asked *int
}

func (c choosingTheMode) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action != model.ActionChooseMode {
		return c.DefaultChooser.Choose(v, choice)
	}
	*c.asked++
	return []int{c.mode}, true
}
