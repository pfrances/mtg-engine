package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const killmonger = "Killmonger, Ruthless Usurper"

// TestKillmongerGrowsWithTheDefendersArtifactsAndTakesOne checks "Trample", "Whenever Killmonger attacks, he gets +1/+0 until end of turn for each artifact defending
// player controls." and "Whenever Killmonger deals combat damage to a player, that player sacrifices an artifact of their choice and you create a Treasure token.".
func TestKillmongerGrowsWithTheDefendersArtifactsAndTakesOne(t *testing.T) {
	t.Parallel()

	var chooser []model.PlayerID
	g := mustGameChoosingAt(t, sacrificingNamed{"Mind Stone", &chooser}, mainPhase(nil, with(theirs("Sol Ring", "Mind Stone", "Mountain"), killmonger, "Sol Ring")...))

	mustAttackWith(t, g, []string{killmonger}, []model.PlayerID{1})
	mustResolveStack(t, g)
	if got, want := powerToughness(t, g, killmonger), [2]int{5, 3}; got != want {
		t.Errorf("Killmonger is %v, want %v", got, want)
	}
	if !mustPermanentNamed(t, g, 0, killmonger).Keywords.Has(model.KeywordTrample) {
		t.Error("Killmonger has no trample")
	}

	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got := names(g, g.Permanents(1)); !slices.Equal(got, []string{"Sol Ring", "Mountain"}) {
		t.Errorf("Permanents(1) = %q, want the artifact they chose gone", got)
	}
	if !slices.Equal(chooser, []model.PlayerID{1}) {
		t.Errorf("players asked what to sacrifice = %v, want the damaged one", chooser)
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	if got, want := powerToughness(t, g, killmonger), [2]int{3, 3}; got != want {
		t.Errorf("Killmonger on the next turn is %v, want %v", got, want)
	}
	mustPermanentNamed(t, g, 0, "Sol Ring")
	if got := countNamed(g, 0, "Treasure Token"); got != 1 {
		t.Errorf("Treasures = %d, want 1", got)
	}
}

// sacrificingNamed sacrifices the permanent of that name, records who is asked, and chooses as [engine.DefaultChooser] does otherwise.
type sacrificingNamed struct {
	name  string
	asked *[]model.PlayerID
}

func (s sacrificingNamed) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionSacrifice {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	*s.asked = append(*s.asked, c.Player)
	return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return nameOf(v, o.Object) == s.name })}, true
}
