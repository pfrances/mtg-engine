package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFilterLandsAddTwoManaOfTheirColorsForOneOfThem checks "{T}: Add {C}." and "{W/B}, {T}: Add {W}{W}, {W}{B}, or {B}{B}." on each filter land, paid with mana of either color.
func TestFilterLandsAddTwoManaOfTheirColorsForOneOfThem(t *testing.T) {
	t.Parallel()

	const white, blue, black, red, green = model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen
	basic := [...]string{white: "Plains", blue: "Island", black: "Swamp", red: "Mountain", green: "Forest"}
	for _, tc := range []struct {
		name          string
		first, second model.Color
	}{
		{name: "Fetid Heath", first: white, second: black},
		{name: "Mystic Gate", first: white, second: blue},
		{name: "Sunken Ruins", first: blue, second: black},
		{name: "Graven Cairns", first: black, second: red},
		{name: "Fire-Lit Thicket", first: red, second: green},
		{name: "Wooded Bastion", first: green, second: white},
		{name: "Rugged Prairie", first: red, second: white},
		{name: "Flooded Grove", first: green, second: blue},
		{name: "Cascade Bluffs", first: blue, second: red},
		{name: "Twilight Mire", first: black, second: green},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			colorless := mustGameAt(t, mainPhase(nil, permanentsNamed(tc.name)...))
			mustTapAbility(t, colorless, colorless.Permanents(0)[0], 0)
			if got, want := mustPlayer(t, colorless, 0).ManaPool, (model.Mana{model.ColorColorless: 1}); got != want {
				t.Errorf("%s's {T} added %v, want %v", tc.name, got, want)
			}

			outputs := [][2]model.Color{{tc.first, tc.first}, {tc.first, tc.second}, {tc.second, tc.second}}
			for i, output := range outputs {
				for _, paid := range []model.Color{tc.first, tc.second} {
					g := mustGameAt(t, mainPhase(nil, permanentsNamed(tc.name, basic[paid])...))
					mustTapAbility(t, g, g.Permanents(0)[1], 0)

					mustTapAbility(t, g, g.Permanents(0)[0], i+1)

					var want model.Mana
					want[output[0]]++
					want[output[1]]++
					if got := mustPlayer(t, g, 0).ManaPool; got != want {
						t.Errorf("%s paid with %s: ability %d added %v, want %v", tc.name, basic[paid], i+1, got, want)
					}
				}
			}
		})
	}
}

// mustTapAbility has player 0 activate the mana ability of the index of the permanent.
func mustTapAbility(t *testing.T, g *engine.Game, id model.ObjectID, ability int) {
	t.Helper()

	if err := g.TapForMana(0, id, engine.ManaChoice{Ability: ability}); err != nil {
		t.Fatalf("TapForMana(0, %s, ability %d) returned unexpected error: %v", mustObject(t, g, id).Name, ability, err)
	}
}

// TestFetidHeathPaysSignInBloodWithAPlains checks the Heath's filter as a cast pays with it: {B}{B} is paid with a Plains and a Fetid Heath, not with the Heath and a Forest.
func TestFetidHeathPaysSignInBloodWithAPlains(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		land string
		want bool
	}{
		{land: "Plains", want: true},
		{land: "Forest"},
	} {
		t.Run(tc.land, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{"Sign in Blood"}, permanentsNamed(tc.land, "Fetid Heath")...))
			if got := mustCastAction(t, g, g.Hand(0)[0]).Payable; got != tc.want {
				t.Errorf("Actions(0) lists Sign in Blood with Payable %t, want %t", got, tc.want)
			}
			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}})
			if (err == nil) != tc.want {
				t.Errorf("CastSpell(0, Sign in Blood) returned error %v, want cast %t", err, tc.want)
			}
		})
	}
}

// TestFetidHeathTakesNoRestrictedMana checks that Haven of the Spirit Dragon's {B}, which only Dragon creature spells may be paid with, doesn't pay the Heath's {W/B},
// an ability of a land (106.6).
func TestFetidHeathTakesNoRestrictedMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Sign in Blood"}, permanentsNamed("Haven of the Spirit Dragon", "Fetid Heath")...))
	if got := mustCastAction(t, g, g.Hand(0)[0]).Payable; got {
		t.Errorf("Actions(0) lists Sign in Blood with Payable %t, want false", got)
	}
	haven := g.Permanents(0)[0]
	if err := g.TapForMana(0, haven, engine.ManaChoice{Ability: 1, Color: model.ColorBlack}); err != nil {
		t.Fatalf("TapForMana(0, Haven of the Spirit Dragon) returned unexpected error: %v", err)
	}
	if err := g.TapForMana(0, g.Permanents(0)[1], engine.ManaChoice{Ability: 3}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("TapForMana(0, Fetid Heath) with the Haven's {B} error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
}
