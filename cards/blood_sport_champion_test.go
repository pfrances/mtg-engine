package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestBloodSportChampion_Kicked(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		optional []int
		want     bool
		tapped   int
	}{
		{"not kicked", nil, false, 2},
		{"kicked", []int{0}, true, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Blood-Sport Champion"}}, {Life: 20}},
				Battlefield: []engine.Permanent{
					{Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"},
					{Card: "Llanowar Elves"}, {Card: "Merfolk of the Pearl Trident", Owner: 1, EnteredUnder: 1},
				},
			})
			card := mustInHand(t, g, "Blood-Sport Champion")
			if err := g.CastSpell(0, card, engine.CastChoices{Optional: tc.optional}); err != nil {
				t.Fatalf("CastSpell(Blood-Sport Champion, optional %v) returned unexpected error: %v", tc.optional, err)
			}
			mustResolveStack(t, g)

			if got := tappedPermanents(g); got != tc.tapped {
				t.Errorf("%d permanents are tapped, want the %d Swamps that paid", got, tc.tapped)
			}
			elves := mustPermanentNamed(t, g, 0, "Llanowar Elves")
			if got := elves.Keywords.Has(model.KeywordDeathtouch); got != tc.want {
				t.Errorf("Llanowar Elves has deathtouch: %t, want %t", got, tc.want)
			}
			merfolk := mustPermanentNamed(t, g, 1, "Merfolk of the Pearl Trident")
			if merfolk.Keywords.Has(model.KeywordDeathtouch) {
				t.Error("the opponent's Merfolk has deathtouch, want only the creatures you control")
			}
		})
	}
}
