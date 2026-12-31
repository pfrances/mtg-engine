package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// recordingChooser is [engine.DefaultChooser], which keeps what each choice asked was for.
type recordingChooser struct {
	engine.DefaultChooser

	asked *[]model.Action
}

func (r recordingChooser) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	*r.asked = append(*r.asked, c.Purpose.Action)
	return r.DefaultChooser.Choose(v, c)
}

// TestBloodbraidElfPutsTheRestOnTheBottomInARandomOrder checks "Cascade", which ends "put all cards exiled this way that weren't cast on the bottom of your library in a random order":
// their owner isn't asked for an order.
func TestBloodbraidElfPutsTheRestOnTheBottomInARandomOrder(t *testing.T) {
	t.Parallel()

	asked := new([]model.Action)
	g := mustGameChoosingAt(t, recordingChooser{asked: asked}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Bloodbraid Elf"}, Library: engine.NewLibrary("Island", "Grizzly Bears", "Swamp", "Plains")},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{{Card: "Mountain"}, {Card: "Mountain"}, {Card: "Forest"}, {Card: "Forest"}},
	})

	mustCastFromHandAndResolve(t, g)

	library := names(g, g.Library(0))
	if len(library) != 3 || library[2] != "Island" {
		t.Errorf("Library(0), bottom first = %q, want the two lands exiled under Island", library)
	}
	if slices.Contains(*asked, model.ActionPutOnBottom) {
		t.Errorf("the choices asked were for %v, want none of an order on the bottom", *asked)
	}
}
