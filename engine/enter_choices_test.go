package engine_test

// Choices made as a permanent enters (614.1c, 614.12a): "As this land enters, you may pay 3 life. If you don't, it enters tapped",
// on Soporific Springs, Shatterskull, the Hammer Pass and a shock land, Breeding Pool.

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// payingLife is the chooser of players who pay life when asked to if pay, and decline otherwise; it records the choices to pay life it is asked.
func payingLife(pay bool, asked *[]choices.Choice) picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionPayLife {
			return nil
		}
		*asked = append(*asked, c)
		if pay {
			return []int{0}
		}
		return []int{}
	}}
}

// TestRule614_12a_AsTheLandEntersItsControllerMayPayLife checks 614.1c, 614.12a, 119.4, 305.2: the back face of Sink into Stupor and of Shatterskull Smashing, played as a land,
// asks its controller as it enters whether to pay 3 life; paid, it enters untapped and they have lost the life, declined, it enters tapped. Either way it is the turn's land.
func TestRule614_12a_AsTheLandEntersItsControllerMayPayLife(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		card   string
		pay    bool
		tapped bool
		lost   int
	}{
		{name: "soporific_springs_paid", card: "Sink into Stupor", pay: true, tapped: false, lost: 3},
		{name: "soporific_springs_declined", card: "Sink into Stupor", pay: false, tapped: true, lost: 0},
		{name: "hammer_pass_paid", card: "Shatterskull Smashing", pay: true, tapped: false, lost: 3},
		{name: "hammer_pass_declined", card: "Shatterskull Smashing", pay: false, tapped: true, lost: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []choices.Choice
			g := mustNewGameInMainPhaseWith(t, payingLife(tc.pay, &asked))
			id := engine.PutInHand(g, 0, tc.card)[0]
			life := g.Life(0)

			permanent, err := g.PlayLandAs(0, id, model.FormBackFace)
			if err != nil {
				t.Fatalf("PlayLandAs(%s, back face) returned unexpected error: %v", tc.card, err)
			}

			if len(asked) != 1 || asked[0].Player != 0 || asked[0].Object != id {
				t.Fatalf("choices to pay life = %+v, want one, of player 0, about the card played", asked)
			}
			if got, _ := g.IsTapped(permanent); got != tc.tapped {
				t.Errorf("IsTapped(%s) = %t, want %t", g.Name(permanent), got, tc.tapped)
			}
			if got, want := g.Life(0), life-tc.lost; got != want {
				t.Errorf("Life(0) = %d, want %d", got, want)
			}
			if _, err := g.PlayLand(0, inHand(t, g, 0, "Island")); !errors.Is(err, engine.ErrLandAlreadyPlayed) {
				t.Errorf("PlayLand(Island) after it = %v, want %v (305.2)", err, engine.ErrLandAlreadyPlayed)
			}
		})
	}
}

// TestRule614_12a_AShockLandPutOntoTheBattlefieldByAnEffectAsksToo checks 614.1c, 614.12a: Breeding Pool, put onto the battlefield by Nature's Lore rather than played,
// asks its controller whether to pay 2 life as it enters, and enters tapped if they don't. Put onto the battlefield tapped by Farseek, it asks all the same,
// as the effect still applies: paying changes only their life.
func TestRule614_12a_AShockLandPutOntoTheBattlefieldByAnEffectAsksToo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		spell  string
		pay    bool
		tapped bool
		lost   int
	}{
		{name: "natures_lore_paid", spell: "Nature's Lore", pay: true, tapped: false, lost: 2},
		{name: "natures_lore_declined", spell: "Nature's Lore", pay: false, tapped: true, lost: 0},
		{name: "farseek_paid", spell: "Farseek", pay: true, tapped: true, lost: 2},
		{name: "farseek_declined", spell: "Farseek", pay: false, tapped: true, lost: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []choices.Choice
			paying := payingLife(tc.pay, &asked)
			g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action == model.ActionSearch {
					return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == "Breeding Pool" })}
				}
				return paying.pick(v, c)
			}})
			engine.PutOnTopOfLibrary(g, 0, "Breeding Pool", "Island")
			life := g.Life(0)

			mustCastWithManaInPool(t, g, 0, tc.spell, model.ColorGreen, model.ColorGreen)
			passAll(t, g)

			lands := g.Permanents(0)
			if got, want := names(g, lands), []string{"Breeding Pool"}; !slices.Equal(got, want) {
				t.Fatalf("Permanents(0) = %q, want %q", got, want)
			}
			if len(asked) != 1 || asked[0].Player != 0 {
				t.Fatalf("choices to pay life = %+v, want one, of player 0", asked)
			}
			if got, _ := g.IsTapped(lands[0]); got != tc.tapped {
				t.Errorf("IsTapped(Breeding Pool) = %t, want %t", got, tc.tapped)
			}
			if got, want := g.Life(0), life-tc.lost; got != want {
				t.Errorf("Life(0) = %d, want %d", got, want)
			}
		})
	}
}

// TestRule614_1c_TheShockLandAsksOnlyAsItEnters checks 614.1c: "As this land enters" watches for Breeding Pool entering, so it asks nothing as it leaves the battlefield,
// exiled or returned to its owner's hand.
func TestRule614_1c_TheShockLandAsksOnlyAsItEnters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		leave func(g *engine.Game, id model.ObjectID)
	}{
		{name: "exiled", leave: engine.ExilePermanent},
		{name: "returned_to_hand", leave: engine.ReturnToHand},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []choices.Choice
			g := mustNewGameInMainPhaseWith(t, payingLife(true, &asked))
			pool := engine.PutOntoBattlefield(g, 0, "Breeding Pool")
			life := g.Life(0)

			tc.leave(g, pool)

			if len(asked) != 0 {
				t.Errorf("choices to pay life = %+v, want none", asked)
			}
			if got := g.Life(0); got != life {
				t.Errorf("Life(0) = %d, want %d", got, life)
			}
		})
	}
}

// TestRule119_4_APlayerWithLessLifeThanThePaymentCantPayAsTheLandEnters checks 119.4, 614.12a: with 2 life, the player isn't asked to pay 3 for Soporific Springs,
// which enters tapped.
func TestRule119_4_APlayerWithLessLifeThanThePaymentCantPayAsTheLandEnters(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := mustNewGameInMainPhaseWith(t, payingLife(true, &asked))
	id := engine.PutInHand(g, 0, "Sink into Stupor")[0]
	engine.SetLife(g, 0, 2)

	permanent, err := g.PlayLandAs(0, id, model.FormBackFace)
	if err != nil {
		t.Fatalf("PlayLandAs(Sink into Stupor, back face) returned unexpected error: %v", err)
	}

	if len(asked) != 0 {
		t.Errorf("choices to pay life = %+v, want none", asked)
	}
	if got, _ := g.IsTapped(permanent); !got {
		t.Error("IsTapped(Soporific Springs) = false, want true")
	}
	if got := g.Life(0); got != 2 {
		t.Errorf("Life(0) = %d, want 2", got)
	}
}
