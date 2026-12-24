package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSunTitanReturnsACheapPermanentCardAsItEntersOrAttacks checks "Whenever this creature enters or attacks, you may return target permanent card with mana value 3
// or less from your graveyard to the battlefield.": Hill Giant, of mana value 4, and Growth Spiral, an instant, aren't offered.
func TestSunTitanReturnsACheapPermanentCardAsItEntersOrAttacks(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name          string
		attacks, deny bool
		returned      bool
	}{
		{name: "enters", returned: true},
		{name: "attacks", attacks: true, returned: true},
		{name: "declined", deny: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Graveyard: []string{"Hill Giant", "Growth Spiral", "Sol Ring", "Grizzly Bears", "Glorious Anthem"}}, {Life: 20}},
				Battlefield: slices.Repeat([]engine.Permanent{{Card: "Plains"}}, 6),
			}
			if test.attacks {
				s.Battlefield = []engine.Permanent{{Card: "Sun Titan"}}
			} else {
				s.Players[0].Hand = []string{"Sun Titan"}
			}
			var offered []string
			var chooser engine.Chooser = seeingTargets{&offered}
			if test.deny {
				chooser = decliner{declined: []model.Action{model.ActionPutOntoBattlefield}}
			}
			g := mustGameChoosingAt(t, chooser, s)

			if test.attacks {
				mustAttackWithFirstAndResolve(t, g)
			} else {
				mustCastFromHandAndResolve(t, g)
			}

			returned := slices.DeleteFunc(names(g, g.Permanents(0)), func(name string) bool { return name == "Sun Titan" || name == "Plains" })
			if got := len(returned) == 1; got != test.returned {
				t.Errorf("returned to the battlefield: %q, want one card %t", returned, test.returned)
			}
			slices.Sort(offered)
			if want := []string{"Glorious Anthem", "Grizzly Bears", "Sol Ring"}; !test.deny && !slices.Equal(offered, want) {
				t.Errorf("targets = %q, want %q", offered, want)
			}
		})
	}
}
