package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestHerosBladeAttachesToALegendaryCreatureYouControlEntering checks "Equipped creature gets +3/+2. Whenever a legendary creature you control enters, you may
// attach this Equipment to it.": a nonlegendary creature entering takes nothing.
func TestHerosBladeAttachesToALegendaryCreatureYouControlEntering(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Jarvis, Earth's Mightiest Butler", "Grizzly Bears"},
		with(lands("Forest", 4), "Hero's Blade", "Island")...))

	mustCastAndResolve(t, g, "Jarvis, Earth's Mightiest Butler")
	mustCastAndResolve(t, g, "Grizzly Bears")

	wantStats(t, g, model.KeywordFlying, stats{0, "Jarvis, Earth's Mightiest Butler", 4, 6, false}, stats{0, "Grizzly Bears", 2, 2, false})
}

// TestHerosBladeIgnoresAnOpponentsLegend checks "you control".
func TestHerosBladeIgnoresAnOpponentsLegend(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Jarvis, Earth's Mightiest Butler", []string{"Island", "Island", "Island"}, "Hero's Blade"))

	mustOpponentCastAndResolve(t, g)

	wantStats(t, g, model.KeywordFlying, stats{1, "Jarvis, Earth's Mightiest Butler", 1, 4, false})
}

// TestHerosBladeEquipsForFourAndMayStayWhereItIs checks "Equip {4}", and the "may".
func TestHerosBladeEquipsForFourAndMayStayWhereItIs(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, decliningToAttach{}, mainPhase([]string{"Jarvis, Earth's Mightiest Butler"},
		with(lands("Island", 7), "Hero's Blade", "Grizzly Bears")...))

	mustActivateAndResolve(t, g, "Hero's Blade", 2, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))
	mustCastAndResolve(t, g, "Jarvis, Earth's Mightiest Butler")

	wantStats(t, g, model.KeywordFlying, stats{0, "Grizzly Bears", 5, 4, false}, stats{0, "Jarvis, Earth's Mightiest Butler", 1, 4, false})
}

// decliningToAttach declines every "may attach".
type decliningToAttach struct{}

func (decliningToAttach) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionAttach {
		return []int{}, true
	}
	return engine.DefaultChooser{}.Choose(v, c)
}
