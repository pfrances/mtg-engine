package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSkycloudExpansePaysOneForWhiteAndBlue checks "{1}, {T}: Add {W}{U}.": the {1} is paid from the pool as the ability is activated, and without it the ability
// isn't (602.2b, 605.3a).
func TestSkycloudExpansePaysOneForWhiteAndBlue(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Skycloud Expanse"}, {Card: "Mountain"}},
	})
	expanse, mountain := g.Permanents(0)[0], g.Permanents(0)[1]

	if err := g.TapForMana(0, expanse, engine.ManaChoice{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("TapForMana(0, Skycloud Expanse) with an empty pool returned error %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if err := g.TapForMana(0, mountain, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Mountain) returned unexpected error: %v", err)
	}
	if err := g.TapForMana(0, expanse, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Skycloud Expanse) returned unexpected error: %v", err)
	}
	for color, want := range (model.Mana{model.ColorWhite: 1, model.ColorBlue: 1}) {
		if got := mustPlayer(t, g, 0).ManaPool[model.Color(color)]; got != want {
			t.Errorf("Player(0).ManaPool[%v] = %d, want %d", color, got, want)
		}
	}
}

// TestSkycloudExpanseInPayingASpell checks that the game pays a cost with Skycloud Expanse only when mana from elsewhere can pay its {1} first (601.2g, 601.2h),
// and that what it pays the {1} with is mana the rest of the cost can do without.
func TestSkycloudExpanseInPayingASpell(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		spell       string
		battlefield []string
		targeted    []int // the permanents of player 0 the spell targets, in a target slot each
		want        bool
	}{
		{name: "red mana pays the one", spell: "Lavinia, Azorius Renegade", battlefield: []string{"Skycloud Expanse", "Mountain"}, want: true},
		{name: "white mana pays the one", spell: "Lavinia, Azorius Renegade", battlefield: []string{"Skycloud Expanse", "Plains"}, want: true},
		{name: "the other of the two it adds is left over", spell: "Swords to Plowshares", battlefield: []string{"Skycloud Expanse", "Mountain", "Grizzly Bears"}, targeted: []int{2}, want: true},
		{name: "one Expanse pays the other's one", spell: "Lavinia, Azorius Renegade", battlefield: []string{"Skycloud Expanse", "Skycloud Expanse", "Mountain"}, want: true},
		{name: "no Expanse pays its own one", spell: "Lavinia, Azorius Renegade", battlefield: []string{"Skycloud Expanse", "Skycloud Expanse"}},
		{name: "the white spent on the one is missed", spell: "Grand Abolisher", battlefield: []string{"Skycloud Expanse", "Plains"}},
		{name: "what pays the one adds no mana to the rest", spell: "Adept Watershaper", battlefield: []string{"Skycloud Expanse", "Plains"}},
		{name: "a second white pays the one", spell: "Grand Abolisher", battlefield: []string{"Skycloud Expanse", "Plains", "Plains"}, want: true},
		{name: "the red pays the one once the white is in the pool", spell: "Grand Abolisher", battlefield: []string{"Skycloud Expanse", "Plains", "Mountain"}, want: true},
		{name: "a lantern's free way leaves the Expanse's other one", spell: "Captain Kirk, Boldly Going", battlefield: []string{"Sol Ring", "Skycloud Expanse", "Chromatic Lantern"}, want: true},
		{name: "an Expanse with a lantern's free way is tapped once", spell: "Cultivate", battlefield: []string{"Skycloud Expanse", "Chromatic Lantern"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{tc.spell}}, {Life: 20}},
			}
			for _, card := range tc.battlefield {
				s.Battlefield = append(s.Battlefield, engine.Permanent{Card: card})
			}
			g := mustGameAt(t, s)

			if got := mustCastAction(t, g, g.Hand(0)[0]).Payable; got != tc.want {
				t.Errorf("Actions(0) lists casting %s with Payable %t, want %t", tc.spell, got, tc.want)
			}
			var choices engine.CastChoices
			for _, i := range tc.targeted {
				choices.Targets = append(choices.Targets, []model.Target{model.TargetObject(g.Permanents(0)[i])})
			}
			err := g.CastSpell(0, g.Hand(0)[0], choices)
			if (err == nil) != tc.want {
				t.Errorf("CastSpell(0, %s) with %q returned error %v, want cast %t", tc.spell, tc.battlefield, err, tc.want)
			}
		})
	}
}
