package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// choosingType chooses the creature type as a permanent asks for one as it enters.
func choosingType(subtype string) engine.Chooser {
	return picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionChooseCreatureType {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Text == subtype })}
	}}
}

// TestRule607_2d_TheLinkedAbilityReadsTheValueChosenAsItEntered checks 607.2d and 614.12a: Vanquisher's Banner's +1/+1 is for the creature type its controller
// chose as it entered.
func TestRule607_2d_TheLinkedAbilityReadsTheValueChosenAsItEntered(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, choosingType("Bear"))
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	colorless := model.ColorColorless
	mustCastWith(t, g, 0, "Vanquisher's Banner", engine.CastChoices{}, colorless, colorless, colorless, colorless, colorless)
	mustResolveStack(t, g)

	wantPower(t, g, bears, 3, 3, "Grizzly Bears, of the chosen type")
	wantPower(t, g, giant, 3, 3, "Hill Giant, of another")
}

// TestRule607_5a_WithNoChoiceMadeTheValueIsUndefined checks 607.5a: a Vanquisher's Banner that was on the battlefield as the game began chose no type,
// so no creature is of the chosen one.
func TestRule607_5a_WithNoChoiceMadeTheValueIsUndefined(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, choosingType("Bear"))
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Vanquisher's Banner")

	wantPower(t, g, bears, 2, 2, "Grizzly Bears")
}
