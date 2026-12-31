package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSylviaBrightspearsPartnerWithFindsOneKhorvathBrightflame checks "partner with Khorvath Brightflame": "target player may search their library for a card named
// Khorvath Brightflame, reveal it, put it into their hand, then shuffle." Of the two the targeted player's library holds, they find one.
func TestSylviaBrightspearsPartnerWithFindsOneKhorvathBrightflame(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Sylvia Brightspear"}, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Khorvath Brightflame", "Khorvath Brightflame")},
		},
		Battlefield: []engine.Permanent{{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}},
	})

	mustCastFromHandAndResolve(t, g)

	if got, want := names(g, g.Hand(1)), []string{"Khorvath Brightflame"}; !slices.Equal(got, want) {
		t.Errorf("Hand(1) = %q, want %q", got, want)
	}
}
