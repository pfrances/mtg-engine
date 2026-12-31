package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// warRoomDraw is the index of War Room's last ability.
const warRoomDraw = 1

// TestWarRoomCostsLifeForEachColorOfYourCommandersIdentity checks "{3}, {T}, Pay life equal to the number of colors in your commanders' color identity: Draw a card." (903.4, 601.2f):
// the colors of both partners count, those of an opponent's commander don't, and a colorless commander costs no life.
// A commander's color identity is its card's, its rules text, color indicator and back face included (903.4, 903.4d).
func TestWarRoomCostsLifeForEachColorOfYourCommandersIdentity(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		commanders []string
		want       int
	}{
		{name: "colorless", commanders: []string{"Graaz, Unstoppable Juggernaut"}},
		{name: "one color", commanders: []string{"Lyra Dawnbringer"}, want: 1},
		{name: "two colors", commanders: []string{"Tobias Andrion"}, want: 2},
		{name: "a color in the rules text", commanders: []string{"Lieutenant Hikaru Sulu"}, want: 2},
		{name: "a color indicator", commanders: []string{"Rograkh, Son of Rohgahh"}, want: 1},
		{name: "a back face's color indicator", commanders: []string{"Archangel Avacyn"}, want: 2},
		{name: "a back face's mana cost", commanders: []string{"Valentin, Dean of the Vein"}, want: 2},
		{name: "partners", commanders: []string{"Ishai, Ojutai Dragonspeaker", "Rograkh, Son of Rohgahh"}, want: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, warRoom := mustWarRoomGame(t, model.FormatCommander, 20, tc.commanders)

			if got := mustListedActivation(t, g, warRoom); got.Cost != (model.Cost{Mana: model.Generic(3), Tap: true, Life: tc.want}) || !got.Payable {
				t.Errorf("Actions(0) lists the draw at %+v, payable %t; want {3}, {T} and %d life, payable", got.Cost, got.Payable, tc.want)
			}
			if err := g.ActivateAbility(0, warRoom, warRoomDraw, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility(0, War Room) returned unexpected error: %v", err)
			}
			if got, want := mustPlayer(t, g, 0).Life, 20-tc.want; got != want {
				t.Errorf("Player(0).Life = %d, want %d", got, want)
			}
			mustResolveStack(t, g)
			if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Plains"}) {
				t.Errorf("Hand(0) = %q, want the card drawn", got)
			}
		})
	}
}

// TestWarRoomCostsItsLifeUnderAnEffectOnItsMana checks 601.2f: under Suppression Field the draw costs {5}, and still the life.
func TestWarRoomCostsItsLifeUnderAnEffectOnItsMana(t *testing.T) {
	t.Parallel()

	g, warRoom := mustWarRoomGame(t, model.FormatCommander, 20, []string{"Tobias Andrion"}, "Suppression Field", "Mountain", "Mountain")

	if err := g.ActivateAbility(0, warRoom, warRoomDraw, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, War Room) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).Life; got != 18 {
		t.Errorf("Player(0).Life = %d, want 18", got)
	}
}

// TestWarRoomNeedsThatMuchLifeToPay checks 119.4, 119.4b, 119.8: a player pays only life they have, and none if they can't lose life, but 0 life always.
func TestWarRoomNeedsThatMuchLifeToPay(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		commander string
		life      int
		others    []string
		want      error
	}{
		{name: "all their life", commander: "Tobias Andrion", life: 2},
		{name: "less life", commander: "Tobias Andrion", life: 1, want: engine.ErrNotEnoughLife},
		{name: "a life total that can't change", commander: "Tobias Andrion", life: 20, others: []string{"Platinum Emperion"}, want: engine.ErrNotEnoughLife},
		{name: "no life to pay and a life total that can't change", commander: "Graaz, Unstoppable Juggernaut", life: 20, others: []string{"Platinum Emperion"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, warRoom := mustWarRoomGame(t, model.FormatCommander, tc.life, []string{tc.commander}, tc.others...)

			if got := mustListedActivation(t, g, warRoom).Payable; got != (tc.want == nil) {
				t.Errorf("Actions(0) lists the draw payable = %t, want %t", got, tc.want == nil)
			}
			if err := g.ActivateAbility(0, warRoom, warRoomDraw, engine.CastChoices{}); !errors.Is(err, tc.want) {
				t.Errorf("ActivateAbility(0, War Room) error = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestWarRoomCantDrawWithoutACommander checks 903.4f and War Room's ruling: the number of colors is undefined, so the cost is unpayable, and nothing is paid. The land still taps for {C}.
func TestWarRoomCantDrawWithoutACommander(t *testing.T) {
	t.Parallel()

	g, warRoom := mustWarRoomGame(t, model.FormatNoCommander, 20, nil)

	if mustListedActivation(t, g, warRoom).Payable {
		t.Error("Actions(0) lists the draw as payable without a commander")
	}
	if err := g.ActivateAbility(0, warRoom, warRoomDraw, engine.CastChoices{}); !errors.Is(err, engine.ErrUndefinedCost) {
		t.Errorf("ActivateAbility(0, War Room) error = %v, want %v", err, engine.ErrUndefinedCost)
	}
	if got := tappedPermanents(g); got != 0 {
		t.Errorf("player 0 has %d tapped permanents, want none, as nothing was paid", got)
	}
	if err := g.TapForMana(0, warRoom, engine.ManaChoice{}); err != nil {
		t.Errorf("TapForMana(0, War Room) returned unexpected error: %v", err)
	}
}

// mustWarRoomGame has player 0, at the life, in their main phase with the commanders, control War Room, three Mountains and the other permanents, against a player whose commander is of four colors.
func mustWarRoomGame(t *testing.T, format model.Format, life int, commanders []string, others ...string) (g *engine.Game, warRoom model.ObjectID) {
	t.Helper()

	s := mainPhase(nil, permanentsNamed(append([]string{"War Room", "Mountain", "Mountain", "Mountain"}, others...)...)...)
	s.Players[0].Life = life
	s.Players[0].Library = engine.NewLibrary("Plains")
	for _, c := range commanders {
		s.Players[0].Commanders = append(s.Players[0].Commanders, engine.Commander{Card: c})
	}
	if format == model.FormatCommander {
		s.Players[1].Commanders = []engine.Commander{{Card: "Atraxa, Praetors' Voice"}}
	}
	g = mustGameOfFormatAt(t, format, nil, s)
	return g, mustPermanentNamed(t, g, 0, "War Room").ID
}
