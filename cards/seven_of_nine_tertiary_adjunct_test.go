package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestSevenOfNineChargesAnArtifactAsANonlandCardIsDiscarded checks "{T}: Draw a card, then discard a card. When you discard a nonland card this way, put two
// charge counters on up to one target artifact.": the card drawn is the only one of the hand, so it is the one discarded. Grizzly Bears is no artifact, and
// "up to one" lets its controller target nothing. A card Library of Leng has put on top of the library instead has no characteristics to be read (701.9c).
func TestSevenOfNineChargesAnArtifactAsANonlandCardIsDiscarded(t *testing.T) {
	t.Parallel()

	targets := targeting{"Grizzly Bears", "Seven of Nine, Tertiary Adjunct"}
	for _, tc := range []struct {
		name    string
		drawn   string
		beside  []string // the permanents on the battlefield beside Grizzly Bears and Seven of Nine
		chooser engine.Chooser
		want    int
	}{
		{name: "nonland", drawn: "Negate", chooser: targets, want: 2},
		{name: "land", drawn: "Island", chooser: targets},
		{name: "no_target", drawn: "Negate", chooser: targeting(nil)},
		{name: "put_on_top_of_the_library", drawn: "Negate", beside: []string{"Library of Leng"}, chooser: discardingOnTop{targets}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, tc.chooser, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(tc.drawn)}, {Life: 20}},
				Battlefield: permanentsNamed(append([]string{"Grizzly Bears", "Seven of Nine, Tertiary Adjunct"}, tc.beside...)...),
			})
			seven := mustPermanentNamed(t, g, 0, "Seven of Nine, Tertiary Adjunct").ID

			if err := g.ActivateAbility(0, seven, 0, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility(0, Seven of Nine) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := mustObject(t, g, seven).Counters.Of(model.CounterKindCharge); got != tc.want {
				t.Errorf("Seven of Nine has %d charge counters after discarding %s, want %d", got, tc.drawn, tc.want)
			}
		})
	}
}

// discardingOnTop puts a discarded card on top of the library, and chooses the targets as its targeting does.
type discardingOnTop struct{ targeting }

func (d discardingOnTop) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionPutDiscardOnTop {
		return []int{0}, true
	}
	return d.targeting.Choose(v, c)
}
