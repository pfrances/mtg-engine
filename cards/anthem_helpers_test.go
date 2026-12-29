package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// stats is what an anthem test expects of a player's permanent of the name.
type stats struct {
	player           model.PlayerID
	name             string
	power, toughness int
	keyword          bool // whether it has the keyword the anthem gives
}

// wantStats checks the power, the toughness and the keyword of each permanent.
func wantStats(t *testing.T, g *engine.Game, keyword model.Keyword, want ...stats) {
	t.Helper()

	for _, w := range want {
		o := mustPermanentNamed(t, g, w.player, w.name)
		got := stats{w.player, w.name, o.Power, o.Toughness, o.Keywords.Has(keyword)}
		if got != w {
			t.Errorf("%+v, want %+v", got, w)
		}
	}
}
