package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestPowerPackExilesAnInstantOrSorceryCardOfYoursChosenAtRandom checks "Whenever Power Pack deals combat damage to a player, exile target instant or sorcery card
// from your graveyard chosen at random.": nobody chooses the target, which the game's seed decides.
func TestPowerPackExilesAnInstantOrSorceryCardOfYoursChosenAtRandom(t *testing.T) {
	t.Parallel()

	exiled := map[string]int{}
	asked := 0
	for seed := range uint64(20) {
		g := mustPowerPackHit(t, seed, countingTargetChoices{asked: &asked}, "Opt", "Grizzly Bears", "Night's Whisper")

		got := names(g, g.Exile())
		if len(got) != 1 || (got[0] != "Opt" && got[0] != "Night's Whisper") {
			t.Fatalf("seed %d: Exile() = %q, want an instant or sorcery card of player 0", seed, got)
		}
		exiled[got[0]]++
		if again := names(g, mustPowerPackHit(t, seed, nil, "Opt", "Grizzly Bears", "Night's Whisper").Exile()); !slices.Equal(again, got) {
			t.Errorf("seed %d: Exile() = %q the second time, want %q", seed, again, got)
		}
	}
	if asked != 0 {
		t.Errorf("a player was asked to choose a target %d times, want it chosen at random", asked)
	}
	if len(exiled) != 2 {
		t.Errorf("the cards exiled over the seeds = %v, want both", exiled)
	}
}

// TestPowerPackLetsYouCastTheCardAtYourNextUpkeep checks "At the beginning of your next upkeep, you may cast that card without paying its mana cost.
// If that spell would be put into your graveyard, exile it instead.".
func TestPowerPackLetsYouCastTheCardAtYourNextUpkeep(t *testing.T) {
	t.Parallel()

	g := mustPowerPackHit(t, 1, nil, "Night's Whisper")
	mustPassTo(t, g, 4, model.StepEnd) // an opponent's upkeep is not yours
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Night's Whisper"}) || len(g.Hand(0)) != 0 {
		t.Fatalf("Exile(), Hand(0) = %q, %q before your upkeep, want the card still exiled", got, names(g, g.Hand(0)))
	}
	mustPassTo(t, g, 5, model.StepDraw)

	if got := len(g.Hand(0)); got != 3 { // two of Night's Whisper, one of the draw step
		t.Errorf("player 0 holds %d cards, want the 2 of Night's Whisper cast without paying and the one drawn", got)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Night's Whisper"}) {
		t.Errorf("Exile() = %q, want the spell exiled instead of put into the graveyard", got)
	}
	if got := names(g, g.Graveyard(0)); len(got) != 0 {
		t.Errorf("Graveyard(0) = %q, want it empty", got)
	}
}

// TestPowerPackLetsYouCastTheCardOnlyAtYourNextUpkeep checks "you may cast that card" at "your next upkeep": declined, it is not offered again (603.7b).
func TestPowerPackLetsYouCastTheCardOnlyAtYourNextUpkeep(t *testing.T) {
	t.Parallel()

	chooser := &decliningOnceToCast{}
	g := mustPowerPackHit(t, 1, chooser, "Night's Whisper")
	mustPassTo(t, g, 7, model.StepDraw)

	if chooser.asked != 1 {
		t.Errorf("player 0 was asked to cast the card %d times, want once", chooser.asked)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Night's Whisper"}) {
		t.Errorf("Exile() = %q, want the card still exiled", got)
	}
}

// mustPowerPackHit is a game of the seed in which Power Pack has dealt combat damage to player 1 and its ability has resolved,
// with the cards in player 0's graveyard.
func mustPowerPackHit(t *testing.T, seed uint64, chooser engine.Chooser, graveyard ...string) *engine.Game {
	t.Helper()

	s := mainPhase(nil, permanentsNamed("Power Pack")...)
	s.Players[0].Graveyard = graveyard
	s.Players[1].Graveyard = []string{"Lightning Bolt"}
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest", "Forest")
	g := mustGameConfiguredAt(t, engine.Config{Format: model.FormatNoCommander, Seed: seed, Chooser: chooser}, s)
	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	return g
}

// countingTargetChoices counts how often a player is asked to choose a target, and chooses as [engine.DefaultChooser] does.
type countingTargetChoices struct {
	engine.DefaultChooser

	asked *int
}

func (c countingTargetChoices) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action == model.ActionTarget {
		*c.asked++
	}
	return c.DefaultChooser.Choose(v, choice)
}

// decliningOnceToCast declines to cast the first time it is asked, and counts how often it is.
type decliningOnceToCast struct {
	engine.DefaultChooser

	asked int
}

func (d *decliningOnceToCast) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionCast {
		return d.DefaultChooser.Choose(v, c)
	}
	d.asked++
	if d.asked == 1 {
		return nil, true
	}
	return d.DefaultChooser.Choose(v, c)
}
