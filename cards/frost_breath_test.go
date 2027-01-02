package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// A player's untap step doesn't use up an effect that keeps another player's creature from untapping during its controller's next untap step, as an exert's effect is used up in its exerter's (701.43a, 611.2).
func TestFrostBreathOutlastsItsCastersUntapStep(t *testing.T) {
	t.Parallel()

	s := celebrantStart()
	s.Players[0].Hand = []string{"Frost Breath"}
	s.Battlefield = []engine.Permanent{{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}}
	g := mustGameAt(t, s)
	bears := g.Permanents(1)[0]
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	mustPass(t, g, 1)
	mustCast(t, g, "Frost Breath", model.TargetObject(bears))
	mustResolveStack(t, g)

	mustPassTo(t, g, 6, model.StepUpkeep)

	if !mustPermanent(t, g, bears).Tapped {
		t.Error("Object(Grizzly Bears).Tapped = false after its controller's next untap step, want true")
	}
}
