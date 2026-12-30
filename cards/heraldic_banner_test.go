package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestHeraldicBannerPumpsTheCreaturesOfTheColorChosen checks "As this artifact enters, choose a color.", "Creatures you control of the chosen color get +1/+0."
// and "{T}: Add one mana of the chosen color.".
func TestHeraldicBannerPumpsTheCreaturesOfTheColorChosen(t *testing.T) {
	t.Parallel()

	start := chosenTypeStart([]string{"Heraldic Banner", "Grizzly Bears", "Merfolk of the Pearl Trident"})
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Merfolk of the Pearl Trident", Owner: 1, EnteredUnder: 1})
	g := mustGameChoosingAt(t, paintingWith(model.ColorBlue), start)
	mustCastAndResolve(t, g, "Heraldic Banner")
	mustCastAndResolve(t, g, "Grizzly Bears")
	mustCastAndResolve(t, g, "Merfolk of the Pearl Trident")

	bears, merfolk := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, mustPermanentNamed(t, g, 0, "Merfolk of the Pearl Trident").ID
	if b, m, tough := mustObject(t, g, bears).Power, mustObject(t, g, merfolk).Power, mustObject(t, g, merfolk).Toughness; b != 2 || m != 2 || tough != 1 {
		t.Errorf("Power of the Bears and the Merfolk, Toughness of the Merfolk = %d, %d, %d, want 2, 2, 1", b, m, tough)
	}

	if got := mustObject(t, g, mustPermanentNamed(t, g, 1, "Merfolk of the Pearl Trident").ID).Power; got != 1 {
		t.Errorf("Power of the opponent's Merfolk = %d, want 1", got)
	}

	banner := mustPermanentNamed(t, g, 0, "Heraldic Banner").ID
	if err := g.TapForMana(0, banner, engine.ManaChoice{Ability: 2, Color: model.ColorGreen}); err == nil {
		t.Error("TapForMana(Heraldic Banner, green) returned no error, want one: the color chosen is blue")
	}
	if err := g.TapForMana(0, banner, engine.ManaChoice{Ability: 2, Color: model.ColorBlue}); err != nil {
		t.Fatalf("TapForMana(Heraldic Banner, blue) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool[model.ColorBlue]; got != 1 {
		t.Errorf("Player(0).ManaPool[blue] = %d, want 1", got)
	}
}

// TestHeraldicBannerThatChoseNoColorAddsNothing checks that a Banner that didn't choose a color, as one on the battlefield from the start, pumps nothing and adds no mana (607.5a).
func TestHeraldicBannerThatChoseNoColorAddsNothing(t *testing.T) {
	t.Parallel()

	start := chosenTypeStart([]string{"Merfolk of the Pearl Trident"})
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Heraldic Banner"})
	g := mustGameAt(t, start)
	mustCastAndResolve(t, g, "Merfolk of the Pearl Trident")

	merfolk, banner := mustPermanentNamed(t, g, 0, "Merfolk of the Pearl Trident").ID, mustPermanentNamed(t, g, 0, "Heraldic Banner").ID
	if got := mustObject(t, g, merfolk).Power; got != 1 {
		t.Errorf("Object(Merfolk of the Pearl Trident).Power = %d, want 1", got)
	}
	if err := g.TapForMana(0, banner, engine.ManaChoice{Ability: 2, Color: model.ColorBlue}); err != nil {
		t.Fatalf("TapForMana(Heraldic Banner) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool[model.ColorBlue]; got != 0 {
		t.Errorf("Player(0).ManaPool[blue] = %d, want 0: it adds nothing", got)
	}
}

// TestHeraldicBannerPaysWithTheColorChosen checks that the game taps the Banner to pay for a spell of the color chosen, and can't for one of another color.
func TestHeraldicBannerPaysWithTheColorChosen(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		color model.Color
		cast  bool
	}{{color: model.ColorBlue, cast: true}, {color: model.ColorGreen, cast: false}} {
		t.Run(tc.color.String(), func(t *testing.T) {
			t.Parallel()

			start := chosenTypeStart([]string{"Heraldic Banner", "Merfolk of the Pearl Trident"})
			start.Battlefield = []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"}}
			g := mustGameChoosingAt(t, paintingWith(tc.color), start)
			mustCastAndResolve(t, g, "Heraldic Banner")

			err := g.CastSpell(0, mustInHand(t, g, "Merfolk of the Pearl Trident"), engine.CastChoices{})
			if (err == nil) != tc.cast {
				t.Errorf("CastSpell(Merfolk of the Pearl Trident) with %s chosen = %v, want cast %t", tc.color, err, tc.cast)
			}
		})
	}
}

// countingColorChoices counts the times a player is asked for a color.
type countingColorChoices struct{ asked int }

func (c *countingColorChoices) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action == model.ActionChooseColor {
		c.asked++
	}
	return engine.DefaultChooser{}.Choose(v, choice)
}

// TestHeraldicBannerChoosesAColorOnlyAsItEnters checks that the Banner leaving the battlefield asks for no color (614.1c).
func TestHeraldicBannerChoosesAColorOnlyAsItEnters(t *testing.T) {
	t.Parallel()

	chooser := &countingColorChoices{}
	g := mustGameChoosingAt(t, chooser, chosenTypeStart([]string{"Heraldic Banner", "Beast Within"}))
	mustCastAndResolve(t, g, "Heraldic Banner")

	mustCast(t, g, "Beast Within", model.TargetObject(mustPermanentNamed(t, g, 0, "Heraldic Banner").ID))
	mustResolveStack(t, g)

	if chooser.asked != 1 {
		t.Errorf("times asked for a color = %d, want 1", chooser.asked)
	}
}
