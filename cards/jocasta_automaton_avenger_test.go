package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const jocasta = "Jocasta, Automaton Avenger"

// TestJocastaGrowsWhenYourCommanderDealsCombatDamage checks "Flying" and "Whenever your commander deals combat damage to a player, put a +1/+1 counter on
// Jocasta.": not for a creature that is no commander of yours.
func TestJocastaGrowsWhenYourCommanderDealsCombatDamage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		attacker engine.Permanent
		yours    string
		theirs   string
		want     int
	}{
		{"your commander", engine.Permanent{Card: "Tobias Andrion"}, "Tobias Andrion", "Lyra Dawnbringer", 1},
		{"another creature", engine.Permanent{Card: "Hill Giant"}, "Tobias Andrion", "Lyra Dawnbringer", 0},
		{"an opponent's commander", engine.Permanent{Card: "Tobias Andrion", Owner: 1}, "Lyra Dawnbringer", "Tobias Andrion", 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := marshalStart(test.yours, test.theirs, permanentsNamed(jocasta)[0], test.attacker)
			g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)
			if !mustPermanentNamed(t, g, 0, jocasta).Keywords.Has(model.KeywordFlying) {
				t.Errorf("%s doesn't have flying", jocasta)
			}

			mustAttackWith(t, g, []string{test.attacker.Card}, []model.PlayerID{1})

			if got := countersOnNamed(g, 0, jocasta, model.CounterKindPlusOnePlusOne); got != test.want {
				t.Errorf("%s +1/+1 counters = %d, want %d", jocasta, got, test.want)
			}
		})
	}
}

// TestJocastaReturnsAttackingWhenYouAttackWithYourCommander checks "Whenever you attack with your commander, if this card is in your graveyard, you may return
// it to the battlefield tapped and attacking.".
func TestJocastaReturnsAttackingWhenYouAttackWithYourCommander(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		attacker string
		chooser  engine.Chooser
		returned int
		life     int
	}{
		{"with your commander", "Tobias Andrion", engine.DefaultChooser{}, 1, 14},
		{"declined", "Tobias Andrion", decliner{declined: []model.Action{model.ActionPutOntoBattlefield}}, 0, 16},
		{"without your commander", "Hill Giant", engine.DefaultChooser{}, 0, 17},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := marshalStart("Tobias Andrion", "Lyra Dawnbringer", permanentsNamed("Tobias Andrion", "Hill Giant")...)
			s.Players[0].Graveyard = []string{jocasta}
			g := mustGameOfFormatAt(t, model.FormatCommander, test.chooser, s)

			mustAttackWith(t, g, []string{test.attacker}, []model.PlayerID{1})

			if got := countNamed(g, 0, jocasta); got != test.returned {
				t.Fatalf("%s permanents = %d, want %d", jocasta, got, test.returned)
			}
			if test.returned == 1 && !mustPermanentNamed(t, g, 0, jocasta).Tapped {
				t.Errorf("%s isn't tapped", jocasta)
			}
			if got := mustPlayer(t, g, 1).Life; got != test.life {
				t.Errorf("Player(1).Life = %d, want %d", got, test.life)
			}
		})
	}
}

// TestJocastaStaysWhenItIsNotYouAttackingWithYourCommander checks "you attack with your commander": neither an opponent attacking with your commander, which
// they control, nor you attacking with theirs.
func TestJocastaStaysWhenItIsNotYouAttackingWithYourCommander(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		attacker engine.Permanent
		active   model.PlayerID
	}{
		{"an opponent attacking with your commander", engine.Permanent{Card: "Tobias Andrion", Owner: 0, EnteredUnder: 1}, 1},
		{"attacking with an opponent's commander", engine.Permanent{Card: "Lyra Dawnbringer", Owner: 1, EnteredUnder: 0}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := marshalStart("Tobias Andrion", "Lyra Dawnbringer", test.attacker)
			s.Players[0].Graveyard = []string{jocasta}
			s.Active = test.active
			g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)
			mustPassTo(t, g, 3, model.StepDeclareAttackers)
			attacker := mustPermanentNamed(t, g, test.active, test.attacker.Card).ID

			mustDeclareAttackersOf(t, g, test.active, model.Attack{Attacker: attacker, Defender: 1 - test.active})

			if got := names(g, g.Stack()); len(got) != 0 {
				t.Errorf("Stack() = %q, want %s to stay in the graveyard", got, jocasta)
			}
		})
	}
}
