package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// choosingType chooses the creature type as a permanent asks for one as it enters.
func choosingType(subtype string) engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionChooseCreatureType {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Text == subtype })}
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

// TestRule614_12_ThePermanentIsCheckedAsItWouldExistOnTheBattlefield checks 614.12: a second Metallic Mimic that chooses Bear would be a Bear on the battlefield,
// by its own static ability, so the first one's replacement effect applies to it.
func TestRule614_12_ThePermanentIsCheckedAsItWouldExistOnTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, choosingType("Bear"))
	colorless := model.ColorColorless
	mustCastWith(t, g, 0, "Metallic Mimic", engine.CastChoices{}, colorless, colorless)
	mustResolveStack(t, g)
	mustCastWith(t, g, 0, "Metallic Mimic", engine.CastChoices{}, colorless, colorless)
	mustResolveStack(t, g)

	permanents := g.Permanents(0)
	second := permanents[len(permanents)-1]
	wantPower(t, g, second, 3, 2, "the second Metallic Mimic")
}

// TestRule707_6_ACopyMakesItsOwnChoiceAsItEnters checks 707.6: Chameleon entering as a copy of a Metallic Mimic that chose Bear chooses its own type, Goblin.
func TestRule707_6_ACopyMakesItsOwnChoiceAsItEnters(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	subtype := "Bear"
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCopy {
			return copyChooser(&of).pick(v, c)
		}
		return choosingType(subtype).(picker).pick(v, c)
	}})
	colorless := model.ColorColorless
	mustCastWith(t, g, 0, "Metallic Mimic", engine.CastChoices{}, colorless, colorless)
	mustResolveStack(t, g)
	of = g.Permanents(0)[0]
	subtype = "Goblin"
	copied := mustEnterChameleon(t, g)

	if !engine.HasSubtype(g, copied, "Goblin") || engine.HasSubtype(g, copied, "Bear") {
		t.Error("the copy's types don't follow its own choice: want Goblin and not Bear")
	}
}
