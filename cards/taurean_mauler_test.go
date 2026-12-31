package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTaureanMaulerIsADragonInEveryZone checks changeling, "This card is every creature type." (702.73a): as a spell a Dragon reduction applies to it.
func TestTaureanMaulerIsADragonInEveryZone(t *testing.T) {
	t.Parallel()

	if got := genericCostWith(t, "Taurean Mauler", permanentsNamed("Dragonlord's Servant")...); got != 1 {
		t.Errorf("generic of Taurean Mauler beside Dragonlord's Servant = %d, want 1", got)
	}
	s := mainPhase([]string{"Taurean Mauler"})
	s.Players[0].Graveyard, s.Players[0].Library = []string{"Taurean Mauler"}, engine.NewLibrary("Taurean Mauler")
	g := mustGameAt(t, s)
	for zone, id := range map[string]model.ObjectID{"hand": g.Hand(0)[0], "graveyard": g.Graveyard(0)[0], "library": g.Library(0)[0]} {
		if o := mustObject(t, g, id); !o.Subtypes.Has("Dragon") || !o.Subtypes.Has("Shapeshifter") {
			t.Errorf("Taurean Mauler in the %s is not every creature type", zone)
		}
	}
}

// TestTaureanMaulerGrowsAsAnOpponentCastsASpell checks "Whenever an opponent casts a spell, you may put a +1/+1 counter on this creature.".
func TestTaureanMaulerGrowsAsAnOpponentCastsASpell(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caster   model.PlayerID
		chooser  engine.Chooser
		counters int
	}{
		{name: "an_opponents_spell", caster: 1, counters: 1},
		{name: "declined", caster: 1, chooser: decliner{declined: []model.Action{model.ActionPutCounters}}},
		{name: "your_spell"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, append(permanentsNamed("Taurean Mauler", "Forest", "Forest"), opponents("Forest", "Forest")...)...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{"Grizzly Bears"}
			g := mustGameChoosingAt(t, tc.chooser, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, 0, "Taurean Mauler").Counters.Of(model.CounterKindPlusOnePlusOne); got != tc.counters {
				t.Errorf("+1/+1 counters = %d, want %d", got, tc.counters)
			}
		})
	}
}
