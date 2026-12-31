package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestAvengersTowerManaPaysForHeroes checks "{T}: Add one mana of any color. Spend this mana only to cast a Hero spell or to activate an ability of a Hero source.":
// it casts a Hero and not Grizzly Bears.
func TestAvengersTowerManaPaysForHeroes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		card string
		cast bool
	}{
		{card: "Nakia, Wakandan Operative", cast: true}, // the Islands make no green mana
		{card: "Grizzly Bears"},
	} {
		t.Run(tc.card, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{tc.card}, permanentsNamed("Avengers Tower", "Island", "Island")...))

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); (err == nil) != tc.cast {
				t.Errorf("CastSpell(0, %s) returned error %v, want it cast = %t", tc.card, err, tc.cast)
			}
		})
	}
}

// TestAvengersTowerManaActivatesAbilitiesOfHeroes checks "or to activate an ability of a Hero source": the mana helps activate Nakia's ability, not Mind Stone's.
func TestAvengersTowerManaActivatesAbilitiesOfHeroes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		source      string
		permanents  []string
		activatable bool
	}{
		{source: "Nakia, Wakandan Operative", permanents: []string{"Avengers Tower", "Island", "Nakia, Wakandan Operative"}, activatable: true},
		{source: "Mind Stone", permanents: []string{"Avengers Tower", "Mind Stone"}},
	} {
		t.Run(tc.source, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, permanentsNamed(tc.permanents...)...))
			mustTapForColor(t, g, g.Permanents(0)[0], 1, model.ColorRed) // or its {C}, which pays for anything, would be tapped to pay
			source := mustPermanentNamed(t, g, 0, tc.source).ID
			var choices engine.CastChoices
			if tc.activatable {
				choices.Targets = [][]model.Target{{model.TargetObject(source)}}
			}

			if err := g.ActivateAbility(0, source, 1, choices); (err == nil) != tc.activatable {
				t.Errorf("ActivateAbility(%s) returned error %v, want it activated = %t", tc.source, err, tc.activatable)
			}
		})
	}
}

// TestAvengersTowerPutsAHeroOfTheTopThreeIntoHand checks "{4}, {T}: Look at the top three cards of your library. You may reveal a Hero card from among them and put it into
// your hand. Put the rest on the bottom of your library in any order." (401.4): the fourth card is not looked at.
func TestAvengersTowerPutsAHeroOfTheTopThreeIntoHand(t *testing.T) {
	t.Parallel()

	const hero = "Nakia, Wakandan Operative"
	for _, tc := range []struct {
		name    string
		chooser engine.Chooser
		library []string // the top one last
		hand    []string
		after   []string // the library once the rest is on the bottom, in the order chosen
	}{
		{
			name: "a_hero", chooser: orderingTheBottomFromTheSecond{}, library: []string{"Swamp", hero, "Mountain", "Forest"},
			hand: []string{hero}, after: []string{"Forest", "Mountain", "Swamp"},
		},
		{
			name: "declined", chooser: orderingTheBottomFromTheSecond{decliner{declined: []model.Action{model.ActionPutIntoHand}}},
			library: []string{"Swamp", hero, "Mountain", "Forest"}, after: []string{"Forest", hero, "Mountain", "Swamp"},
		},
		{
			name: "the_hero_fourth", chooser: orderingTheBottomFromTheSecond{}, library: []string{hero, "Swamp", "Mountain", "Forest"},
			after: []string{"Forest", "Swamp", "Mountain", hero},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, append(permanentsNamed("Avengers Tower"), lands("Island", 4)...)...)
			s.Players[0].Library = engine.NewLibrary(tc.library...)
			g := mustGameChoosingAt(t, tc.chooser, s)

			mustActivateAndResolve(t, g, "Avengers Tower", 2)

			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.hand)
			}
			if got := names(g, g.Library(0)); !slices.Equal(got, tc.after) {
				t.Errorf("Library(0) = %q, want %q", got, tc.after)
			}
		})
	}
}

// orderingTheBottomFromTheSecond puts cards on the bottom of a library in the order offered, but the first one last, and makes every other choice as its decliner does.
type orderingTheBottomFromTheSecond struct{ decliner }

func (o orderingTheBottomFromTheSecond) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action != model.ActionPutOnBottom {
		return o.decliner.Choose(v, c)
	}
	for i := range c.Options {
		chosen = append(chosen, (i+1)%len(c.Options))
	}
	return chosen, true
}
