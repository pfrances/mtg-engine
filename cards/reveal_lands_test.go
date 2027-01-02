package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule614_1c_ARevealLandEntersUntappedWithACardToReveal checks "you may reveal [a type or another] card from your hand" on each reveal land: with a basic land of either type,
// which the default chooser reveals, it enters untapped and adds the mana of that type; with a basic land of neither, it enters tapped.
func TestRule614_1c_ARevealLandEntersUntappedWithACardToReveal(t *testing.T) {
	t.Parallel()

	const white, blue, black, red, green = model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen
	lands := []struct {
		card          string
		first, second string
		neither       string
		firstMana     model.Color
		secondMana    model.Color
	}{
		{card: "Choked Estuary", first: "Island", second: "Swamp", neither: "Forest", firstMana: blue, secondMana: black},
		{card: "Foreboding Ruins", first: "Swamp", second: "Mountain", neither: "Island", firstMana: black, secondMana: red},
		{card: "Fortified Village", first: "Forest", second: "Plains", neither: "Island", firstMana: green, secondMana: white},
		{card: "Frostboil Snarl", first: "Island", second: "Mountain", neither: "Swamp", firstMana: blue, secondMana: red},
		{card: "Necroblossom Snarl", first: "Swamp", second: "Forest", neither: "Island", firstMana: black, secondMana: green},
		{card: "Furycalm Snarl", first: "Mountain", second: "Plains", neither: "Forest", firstMana: red, secondMana: white},
		{card: "Port Town", first: "Plains", second: "Island", neither: "Forest", firstMana: white, secondMana: blue},
		{card: "Shineshadow Snarl", first: "Plains", second: "Swamp", neither: "Mountain", firstMana: white, secondMana: black},
		{card: "Vineglimmer Snarl", first: "Forest", second: "Island", neither: "Plains", firstMana: green, secondMana: blue},
	}
	for _, land := range lands {
		reveals := []struct {
			card    string
			ability int
			mana    model.Color
			tapped  bool
		}{
			{card: land.first, ability: 1, mana: land.firstMana},
			{card: land.second, ability: 2, mana: land.secondMana},
			{card: land.neither, tapped: true},
		}
		for _, tc := range reveals {
			t.Run(land.card+"/"+tc.card, func(t *testing.T) {
				t.Parallel()

				g := mustGameAt(t, engine.Start{
					Turn: 3, Step: model.StepPrecombatMain,
					Players: []engine.PlayerStart{{Life: 20, Hand: []string{land.card, tc.card}}, {Life: 20}},
				})

				played, err := g.PlayLand(0, g.Hand(0)[0])
				if err != nil {
					t.Fatalf("PlayLand(%s) returned unexpected error: %v", land.card, err)
				}

				if got := mustPermanent(t, g, played).Tapped; got != tc.tapped {
					t.Fatalf("Object(%s).Tapped = %t, want %t", land.card, got, tc.tapped)
				}
				if tc.tapped {
					return
				}
				if err := g.TapForMana(0, played, engine.ManaChoice{Ability: tc.ability}); err != nil {
					t.Fatalf("TapForMana(0, %s, ability %d) returned unexpected error: %v", land.card, tc.ability, err)
				}
				if got := mustPlayer(t, g, 0).ManaPool[tc.mana]; got != 1 {
					t.Errorf("Player(0).ManaPool[%v] = %d, want 1", tc.mana, got)
				}
			})
		}
	}
}
