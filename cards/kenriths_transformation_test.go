package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestKenrithsTransformationMakesTheEnchantedCreatureAGreenElk checks "When this Aura enters, draw a card." and "Enchanted creature loses all abilities and is a green
// Elk creature with base power and toughness 3/3.": Darksteel Myr, a colorless 0/1 artifact creature with indestructible, is no artifact and no Myr, and is green alone.
func TestKenrithsTransformationMakesTheEnchantedCreatureAGreenElk(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Kenrith's Transformation"}, with(forests(2), "Darksteel Myr")...))
	myr := mustPermanentNamed(t, g, 0, "Darksteel Myr").ID

	mustCast(t, g, "Kenrith's Transformation", model.TargetObject(myr))
	mustResolveStack(t, g)

	o := mustObject(t, g, myr)
	if o.Colors != model.NewColors(model.ColorGreen) || o.Types != model.NewTypeSet(model.CardTypeCreature) || !o.Subtypes.Has("Elk") || o.Subtypes.Len() != 1 ||
		o.Power != 3 || o.Toughness != 3 || o.Keywords != 0 {
		t.Errorf("Darksteel Myr enchanted: colors %v, types %v, subtypes %v, %d/%d, keywords %v; want a green Elk creature 3/3 with none",
			o.Colors, o.Types, o.Subtypes, o.Power, o.Toughness, o.Keywords)
	}
	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("cards in hand = %d, want the one Kenrith's Transformation draws", got)
	}
}

// TestKenrithsTransformationAndTurnToFrogGiveTheColorOfTheLatest checks 613.7 in layer 5: the creature is the color of the effect with the later timestamp,
// the green of the Aura or the blue of Turn to Frog, and green again once Turn to Frog has ended.
func TestKenrithsTransformationAndTurnToFrogGiveTheColorOfTheLatest(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		cast  []string
		color model.Color
	}{
		{name: "the Aura then the Frog", cast: []string{"Kenrith's Transformation", "Turn to Frog"}, color: model.ColorBlue},
		{name: "the Frog then the Aura", cast: []string{"Turn to Frog", "Kenrith's Transformation"}, color: model.ColorGreen},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{"Kenrith's Transformation", "Turn to Frog"},
				with(append(forests(2), lands("Island", 2)...), "Hill Giant")...))
			giant := mustPermanentNamed(t, g, 0, "Hill Giant").ID

			for _, spell := range tc.cast {
				mustCast(t, g, spell, model.TargetObject(giant))
				mustResolveStack(t, g)
			}

			if got, want := mustObject(t, g, giant).Colors, model.NewColors(tc.color); got != want {
				t.Errorf("Hill Giant's colors = %v, want %v", got, want)
			}
			mustPassTo(t, g, 4, model.StepUpkeep)
			if got, want := mustObject(t, g, giant).Colors, model.NewColors(model.ColorGreen); got != want {
				t.Errorf("Hill Giant's colors once Turn to Frog has ended = %v, want %v", got, want)
			}
		})
	}
}
