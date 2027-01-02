package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestOutpostSiegeChoosingKhansExilesTheTopCardToPlayAtYourUpkeep checks "Khans — At the beginning of your upkeep, exile the top card of your library. Until end of turn, you may play that card.",
// and that the Dragons ability isn't one it has.
func TestOutpostSiegeChoosingKhansExilesTheTopCardToPlayAtYourUpkeep(t *testing.T) {
	t.Parallel()

	s := siegeStart("Outpost Siege", "Grizzly Bears")
	g := mustGameChoosingAt(t, choosingText{action: model.ActionChooseAnchorWord, text: "Khans"}, s)
	mustCastFromHandAndResolve(t, g)

	mustPassTo(t, g, g.Turn()+2, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := len(g.Exile()); got != 1 {
		t.Errorf("len(Exile()) after your upkeep = %d, want 1", got)
	}
}

// TestOutpostSiegeChoosingDragonsDealsDamageAsYourCreatureLeaves checks "Dragons — Whenever a creature you control leaves the battlefield, this enchantment deals 1 damage to any target.",
// and that the Khans ability isn't one it has.
func TestOutpostSiegeChoosingDragonsDealsDamageAsYourCreatureLeaves(t *testing.T) {
	t.Parallel()

	s := siegeStart("Outpost Siege", "Grizzly Bears")
	s.Players[0].Hand = append(s.Players[0].Hand, "Lightning Bolt")
	g := mustGameChoosingAt(t, dragons{}, s)
	mustCastFromHandAndResolve(t, g)

	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))
	mustResolveStack(t, g)

	if got := lifeOfEach(g); !slices.Equal(got, []int{20, 19}) {
		t.Errorf("life totals = %v, want [20 19]", got)
	}
	mustPassTo(t, g, g.Turn()+2, model.StepPrecombatMain)
	if got := len(g.Exile()); got != 0 {
		t.Errorf("len(Exile()) after your upkeep = %d, want 0", got)
	}
}

// TestOutpostSiegeDealsNoDamageAsAnOpponentsCreatureLeaves checks "a creature you control".
func TestOutpostSiegeDealsNoDamageAsAnOpponentsCreatureLeaves(t *testing.T) {
	t.Parallel()

	s := siegeStart("Outpost Siege")
	s.Players[0].Hand = append(s.Players[0].Hand, "Lightning Bolt")
	s.Battlefield = append(s.Battlefield, opponents("Grizzly Bears")...)
	g := mustGameChoosingAt(t, dragons{}, s)
	mustCastFromHandAndResolve(t, g)

	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 1, "Grizzly Bears").ID))
	mustResolveStack(t, g)

	if got := lifeOfEach(g); !slices.Equal(got, []int{20, 20}) {
		t.Errorf("life totals = %v, want [20 20]", got)
	}
}

// dragons chooses Dragons, and the opponent as the target of damage.
type dragons struct{ engine.DefaultChooser }

func (dragons) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionTarget {
		if i := slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindPlayer && o.Player == 1 }); i >= 0 {
			return []int{i}, true
		}
	}
	return choosingText{action: model.ActionChooseAnchorWord, text: "Dragons"}.Choose(v, c)
}
