package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// marshalStart is a start of a Commander game in which each player has the commander given, and the permanents are on the battlefield.
func marshalStart(yours, theirs string, permanents ...engine.Permanent) engine.Start {
	s := mainPhase(nil, permanents...)
	s.Players[0].Commanders = []engine.Commander{{Card: yours}}
	s.Players[1].Commanders = []engine.Commander{{Card: theirs}}
	return s
}

// TestAngelicFieldMarshalWithYourCommanderIsRaisedAndKeepsYourCreaturesVigilant checks "As long as you control your commander, this creature gets +2/+2
// and creatures you control have vigilance.": not an opponent's creatures.
func TestAngelicFieldMarshalWithYourCommanderIsRaisedAndKeepsYourCreaturesVigilant(t *testing.T) {
	t.Parallel()

	g := mustGameOfFormatAt(t, model.FormatCommander, nil, marshalStart("Tobias Andrion", "Lyra Dawnbringer",
		with(theirs("Hill Giant"), "Angelic Field Marshal", "Tobias Andrion", "Grizzly Bears")...))

	wantStats(t, g, model.KeywordVigilance,
		stats{0, "Angelic Field Marshal", 5, 5, true},
		stats{0, "Grizzly Bears", 2, 2, true},
		stats{1, "Hill Giant", 3, 3, false},
	)
}

// TestAngelicFieldMarshalWithoutYourCommanderDoesNothing checks "your commander": neither one of yours that isn't on the battlefield nor an opponent's
// commander you control is it.
func TestAngelicFieldMarshalWithoutYourCommanderDoesNothing(t *testing.T) {
	t.Parallel()

	stolen := engine.Permanent{Card: "Tobias Andrion", Owner: 1}
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, marshalStart("Lyra Dawnbringer", "Tobias Andrion",
		append(permanentsNamed("Angelic Field Marshal", "Grizzly Bears"), stolen)...))

	wantStats(t, g, model.KeywordVigilance,
		stats{0, "Angelic Field Marshal", 3, 3, false},
		stats{0, "Grizzly Bears", 2, 2, false},
	)
}

// TestAngelicFieldMarshalDoesNothingWhileAnOpponentControlsYourCommander checks "you control": owning your commander isn't enough.
func TestAngelicFieldMarshalDoesNothingWhileAnOpponentControlsYourCommander(t *testing.T) {
	t.Parallel()

	taken := engine.Permanent{Card: "Tobias Andrion", EnteredUnder: 1}
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, marshalStart("Tobias Andrion", "Lyra Dawnbringer",
		append(permanentsNamed("Angelic Field Marshal"), taken)...))

	wantStats(t, g, model.KeywordVigilance, stats{0, "Angelic Field Marshal", 3, 3, false})
}
