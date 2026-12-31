package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestJeanLucPicardDrawsForAnotherHistoricPermanentOfManaValueThreeOrMore checks "Whenever another historic permanent you control with mana value 3 or greater
// enters, draw a card.".
func TestJeanLucPicardDrawsForAnotherHistoricPermanentOfManaValueThreeOrMore(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name, card string
		picardOf   model.PlayerID // who controls Picard; player 0 casts the card
		draws      int
	}{
		{name: "saga", card: "History of Benalia", draws: 1},           // a Saga
		{name: "artifact", card: "Trinisphere", draws: 1},              // an artifact
		{name: "legendary", card: "Atraxa, Praetors' Voice", draws: 1}, // legendary
		{name: "not_historic", card: "Hill Giant"},                     // none of them
		{name: "mana_value_2", card: "Gaddock Teeg"},                   // legendary, of mana value 2
		{name: "not_under_your_control", card: "Trinisphere", picardOf: 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			s := picardStart(c.card)
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Jean-Luc Picard, Luminary", Owner: c.picardOf, EnteredUnder: c.picardOf})
			g := mustGameAt(t, s)

			mustCastFromHandAndResolve(t, g)

			if got := len(g.Hand(0)) + len(g.Hand(1)); got != c.draws {
				t.Errorf("%d cards in the hands after %s entered, want %d", got, c.card, c.draws)
			}
		})
	}
}

// TestJeanLucPicardDrawsNoCardAsItEnters checks "another": Jean-Luc Picard entering triggers nothing.
func TestJeanLucPicardDrawsNoCardAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, picardStart("Jean-Luc Picard, Luminary"))

	mustCastFromHandAndResolve(t, g)

	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("%d cards in Hand(0) after Jean-Luc Picard entered, want none", got)
	}
}

// TestJeanLucPicardPutsCountersOnACreatureAndASpacecraft checks "Whenever you draw your second card each turn, put a +1/+1 counter on up to one other target
// creature and two charge counters on up to one target Spacecraft.".
func TestJeanLucPicardPutsCountersOnACreatureAndASpacecraft(t *testing.T) {
	t.Parallel()

	s := carefulStudyStart("Jean-Luc Picard, Luminary", "Grizzly Bears", "Fell Gravship")
	g := mustGameChoosingAt(t, allTargets{}, s)

	mustCastFromHandAndResolve(t, g)

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := bears.Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("%d +1/+1 counters on Grizzly Bears, want 1", got)
	}
	ship := mustPermanentNamed(t, g, 0, "Fell Gravship")
	if got := ship.Counters.Of(model.CounterKindCharge); got != 2 {
		t.Errorf("%d charge counters on Fell Gravship, want 2", got)
	}
	picard := mustPermanentNamed(t, g, 0, "Jean-Luc Picard, Luminary")
	if got := picard.Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("%d +1/+1 counters on Picard, want none", got)
	}
}

// picardStart is a start of player 0's main phase in which they hold the card, with the lands to cast it, and each player has cards to draw.
func picardStart(card string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{card}, Library: engine.NewLibrary("Forest", "Forest")},
			{Life: 20, Library: engine.NewLibrary("Forest", "Forest")},
		},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Island"}, {Card: "Mountain"}, {Card: "Swamp"},
		},
	}
}
