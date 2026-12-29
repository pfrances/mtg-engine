package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestVoqEntersAsACopyOfACreatureCardInAGraveyard checks "You may have Voq enter as a copy of a creature card in a graveyard, except he's a Klingon Spy in addition to
// his other types and has menace.": he enters as a Hill Giant of an opponent's graveyard, whose card stays there (707.2, 614.12a).
func TestVoqEntersAsACopyOfACreatureCardInAGraveyard(t *testing.T) {
	t.Parallel()

	swamp := engine.Permanent{Card: "Swamp"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Voq, Torchbearer"}, Library: []string{"Swamp"}},
			{Life: 20, Graveyard: []string{"Night's Whisper", "Hill Giant"}},
		},
		Battlefield: []engine.Permanent{swamp, swamp, swamp, swamp},
	})

	mustCastFromHandAndResolve(t, g)

	permanents := g.Permanents(0)
	voq, _ := g.Object(permanents[len(permanents)-1])
	if voq.Name != "Hill Giant" || mustObject(t, g, voq.ID).Power != 3 || !voq.Subtypes.Has("Giant") || !voq.Subtypes.Has("Klingon") || !voq.Subtypes.Has("Spy") ||
		!voq.Keywords.Has(model.KeywordMenace) {
		t.Errorf("Voq is %q %v %v, want a Giant Klingon Spy copy of Hill Giant with menace", voq.Name, voq.Subtypes, voq.Keywords)
	}
	if got := len(g.Graveyard(1)); got != 2 {
		t.Errorf("len(Graveyard(1)) = %d, want 2: the card copied stays there", got)
	}
}
