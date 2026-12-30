package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// sacrificeRecorder chooses the first want of the permanents offered to be sacrificed, which it records, and otherwise chooses as [engine.DefaultChooser] does.
type sacrificeRecorder struct {
	want    int
	offered *[]model.ObjectID
}

func (r sacrificeRecorder) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionSacrifice {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	for _, o := range c.Options {
		*r.offered = append(*r.offered, o.Object)
	}
	chosen := make([]int, r.want)
	for i := range chosen {
		chosen[i] = i
	}
	return chosen, true
}

// TestGodEternalBontuSacrificesAnyNumberOfOtherPermanentsAndDrawsThatMany checks "When God-Eternal Bontu enters, sacrifice any number of other permanents,
// then draw that many cards.": Bontu and the opponent's permanents are none of them, and what is sacrificed stays in the graveyard, as only her own death
// moves a card.
func TestGodEternalBontuSacrificesAnyNumberOfOtherPermanentsAndDrawsThatMany(t *testing.T) {
	t.Parallel()

	for _, sacrificed := range []int{0, 2, 5} {
		var offered []model.ObjectID
		g := mustGameChoosingAt(t, sacrificeRecorder{want: sacrificed, offered: &offered},
			mainPhase([]string{"God-Eternal Bontu"}, with(theirs("Hill Giant"), "Swamp", "Swamp", "Swamp", "Swamp", "Swamp")...))
		swampsOfYours := slices.Clone(g.Permanents(0))

		mustCastAndResolve(t, g, "God-Eternal Bontu")

		if slices.Sort(offered); !slices.Equal(offered, swampsOfYours) {
			t.Errorf("permanents offered = %q, want your five Swamps", names(g, offered))
		}
		if got := len(g.Permanents(0)); got != 6-sacrificed {
			t.Errorf("player 0 has %d permanents, want %d", got, 6-sacrificed)
		}
		if got := len(g.Graveyard(0)); got != sacrificed {
			t.Errorf("Graveyard(0) has %d cards, want the %d Swamps sacrificed", got, sacrificed)
		}
		if got := handSize(g); got != sacrificed {
			t.Errorf("player 0 has %d cards in hand, want %d", got, sacrificed)
		}
		mustPermanentNamed(t, g, 0, "God-Eternal Bontu")
	}
}

// TestGodEternalBontuGoesThirdFromTheTopAsItDiesOrIsExiled checks "When God-Eternal Bontu dies or is put into exile from the battlefield, you may put her into
// her owner's library third from the top.".
func TestGodEternalBontuGoesThirdFromTheTopAsItDiesOrIsExiled(t *testing.T) {
	t.Parallel()

	library := []string{"Forest", "Island", "Forest", "Island", "God-Eternal Bontu", "Forest", "Island"} // the top last
	for _, tc := range []struct {
		spell   string
		lands   []string
		chooser engine.Chooser
		library []string
		exile   []string
	}{
		{"Rout", []string{"Plains", "Plains", "Plains", "Plains", "Plains"}, nil, library, nil},
		{"Swords to Plowshares", []string{"Plains"}, nil, library, nil},
		{"Swords to Plowshares", []string{"Plains"}, decliner{declined: []model.Action{model.ActionPutOnTop}}, slices.Delete(slices.Clone(library), 4, 5), []string{"God-Eternal Bontu"}},
	} {
		s := mainPhase([]string{tc.spell}, permanentsNamed(append([]string{"God-Eternal Bontu"}, tc.lands...)...)...)
		g := mustGameChoosingAt(t, tc.chooser, s)

		var targets []model.Target
		if tc.spell == "Swords to Plowshares" {
			targets = []model.Target{model.TargetObject(mustPermanentNamed(t, g, 0, "God-Eternal Bontu").ID)}
		}
		mustCast(t, g, tc.spell, targets...)
		mustResolveStack(t, g)

		if got := names(g, g.Library(0)); !slices.Equal(got, tc.library) {
			t.Errorf("%s: Library(0) = %q, want %q", tc.spell, got, tc.library)
		}
		if got := names(g, g.Exile()); !slices.Equal(got, tc.exile) {
			t.Errorf("%s: Exile() = %q, want %q", tc.spell, got, tc.exile)
		}
	}
}

// TestGodEternalBontuReturnedToHandStaysThere checks "dies or is put into exile": not any way of leaving the battlefield.
func TestGodEternalBontuReturnedToHandStaysThere(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Crashing Tide"}, permanentsNamed("God-Eternal Bontu", "Island", "Island", "Island")...))

	mustCast(t, g, "Crashing Tide", model.TargetObject(mustPermanentNamed(t, g, 0, "God-Eternal Bontu").ID))
	mustResolveStack(t, g)

	mustInHand(t, g, "God-Eternal Bontu")
}
