package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestBastionProtectorRaisesYourCommandersAndMakesThemIndestructible checks "Commander creatures you control get +2/+2 and have indestructible.":
// neither your other creatures nor an opponent's commander.
func TestBastionProtectorRaisesYourCommandersAndMakesThemIndestructible(t *testing.T) {
	t.Parallel()

	g := mustGameOfFormatAt(t, model.FormatCommander, nil, marshalStart("Tobias Andrion", "Lyra Dawnbringer",
		with(theirs("Lyra Dawnbringer"), "Bastion Protector", "Tobias Andrion", "Grizzly Bears")...))

	wantStats(t, g, model.KeywordIndestructible,
		stats{0, "Tobias Andrion", 6, 6, true},
		stats{0, "Grizzly Bears", 2, 2, false},
		stats{0, "Bastion Protector", 3, 3, false},
		stats{1, "Lyra Dawnbringer", 5, 5, false},
	)
}

// TestBastionProtectorRaisesNoNoncreatureCommander checks "Commander creatures".
func TestBastionProtectorRaisesNoNoncreatureCommander(t *testing.T) {
	t.Parallel()

	permanents := permanentsNamed("Bastion Protector", "Freyalise, Llanowar's Fury")
	permanents[1].Counters = model.CountersOf(model.CounterKindLoyalty, 3)
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, marshalStart("Freyalise, Llanowar's Fury", "Lyra Dawnbringer", permanents...))

	wantStats(t, g, model.KeywordIndestructible, stats{0, "Freyalise, Llanowar's Fury", 0, 0, false})
}
