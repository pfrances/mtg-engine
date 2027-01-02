package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// targetingPlayer targets the player, and chooses as [engine.DefaultChooser] does otherwise.
type targetingPlayer model.PlayerID

func (p targetingPlayer) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionTarget {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool {
		return o.Kind == choices.OptionKindPlayer && o.Player == model.PlayerID(p)
	})}, true
}

// TestBloodArtistDrainsWhenAnyCreatureDies checks "Whenever this creature or another creature dies, target player loses 1 life and you gain 1 life.":
// an opponent's creature, then Blood Artist itself.
func TestBloodArtistDrainsWhenAnyCreatureDies(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targetingPlayer(1), mainPhase([]string{"Go for the Throat", "Go for the Throat"},
		with(opponents("Hill Giant"), "Blood Artist", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp")...))

	for i, dying := range []model.ObjectID{mustPermanentNamed(t, g, 1, "Hill Giant").ID, mustPermanentNamed(t, g, 0, "Blood Artist").ID} {
		mustCast(t, g, "Go for the Throat", model.TargetObject(dying))
		mustResolveStack(t, g)

		if you, them := mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life; you != 21+i || them != 19-i {
			t.Errorf("after death %d, life = %d and %d, want %d and %d", i+1, you, them, 21+i, 19-i)
		}
	}
}
