package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSpireOfIndustryPaysLifeForAnyColorWithAnArtifact checks "{T}, Pay 1 life: Add one mana of any color. Activate only if you control an artifact." (602.5b, 119.4).
func TestSpireOfIndustryPaysLifeForAnyColorWithAnArtifact(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		battlefield []engine.Permanent
		wantErr     error
		wantLife    int
	}{
		{name: "with an artifact", battlefield: []engine.Permanent{{Card: "Spire of Industry"}, {Card: "Sol Ring"}}, wantLife: 19},
		{name: "with no artifact", battlefield: []engine.Permanent{{Card: "Spire of Industry"}}, wantErr: engine.ErrActivationCondition, wantLife: 20},
		{name: "with an opponent's artifact", battlefield: []engine.Permanent{{Card: "Spire of Industry"}, {Card: "Sol Ring", Owner: 1, EnteredUnder: 1}}, wantErr: engine.ErrActivationCondition, wantLife: 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}, Battlefield: tc.battlefield,
			})

			err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: 1, Color: model.ColorRed})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("TapForMana(0, Spire of Industry, {Ability: 1}) returned error %v, want %v", err, tc.wantErr)
			}
			if got := mustPlayer(t, g, 0).Life; got != tc.wantLife {
				t.Errorf("Player(0).Life = %d, want %d", got, tc.wantLife)
			}
		})
	}
}

// TestSpireOfIndustryIsListedAsItCanBeActivated checks that its second ability is payable only with an artifact (602.5b), and that the game never activates it as a
// cost is paid with priority, the life it asks being paid for good (601.2g).
func TestSpireOfIndustryIsListedAsItCanBeActivated(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		beside []engine.Permanent
		want   bool
	}{
		{name: "with an artifact", beside: []engine.Permanent{{Card: "Sol Ring"}}, want: true},
		{name: "with no artifact"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}, Battlefield: []engine.Permanent{{Card: "Spire of Industry"}},
			}
			s.Battlefield = append(s.Battlefield, tc.beside...)
			g := mustGameAt(t, s)
			spire := g.Permanents(0)[0]

			second := listedAbility(t, g, spire, 1)
			actions := g.Actions(0)
			i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Object == spire && a.Ability == second })
			if i < 0 {
				t.Fatalf("Actions(0) = %v, want Spire of Industry's second ability listed", actions)
			}
			if a := actions[i]; a.Payable != tc.want || a.AutoActivated {
				t.Errorf("Actions(0) lists Spire of Industry's second ability with Payable %t and AutoActivated %t, want %t and false", a.Payable, a.AutoActivated, tc.want)
			}
		})
	}
}

// TestSpireOfIndustryPaysAMadnessCost checks that the game pays life for Spire of Industry's mana to cast a spell as another resolves, when it has no priority to
// activate it (608.2g), and only with an artifact: Fiery Temper, discarded to pay for Thrill of Possibility, is cast for {R} (702.35a).
func TestSpireOfIndustryPaysAMadnessCost(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		beside   []engine.Permanent
		wantLife [2]int
	}{
		{name: "with an artifact", beside: []engine.Permanent{{Card: "Sol Ring"}}, wantLife: [2]int{19, 17}},
		{name: "with no artifact", wantLife: [2]int{20, 20}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 20, Hand: []string{"Thrill of Possibility", "Fiery Temper"}, Library: []string{"Island", "Island"}},
					{Life: 20, Library: []string{"Island"}},
				},
				Battlefield: []engine.Permanent{{Card: "Mountain"}, {Card: "Mountain"}, {Card: "Spire of Industry"}},
			}
			s.Battlefield = append(s.Battlefield, tc.beside...)
			g := mustGameChoosingAt(t, atOpponent{}, s)

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Paid: []model.ObjectID{g.Hand(0)[1]}}); err != nil {
				t.Fatalf("CastSpell(0, Thrill of Possibility) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := [2]int{mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life}; got != tc.wantLife {
				t.Errorf("Life of players 0 and 1 = %v, want %v", got, tc.wantLife)
			}
		})
	}
}
