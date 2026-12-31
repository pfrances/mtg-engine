package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestEndlessRanksCreatesAVillainForEachOpponent checks "For each opponent, you create a 2/1 black Villain creature token with menace.".
func TestEndlessRanksCreatesAVillainForEachOpponent(t *testing.T) {
	t.Parallel()

	s := threePlayers(lands("Swamp", 4)...)
	s.Players[0].Hand = []string{"Endless Ranks of HYDRA"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Endless Ranks of HYDRA")

	if got := [2]int{countNamed(g, 0, "Villain Token"), countNamed(g, 1, "Villain Token")}; got != [2]int{2, 0} {
		t.Fatalf("Villain tokens of player 0 and 1 = %v, want [2 0]", got)
	}
	token := mustPermanentNamed(t, g, 0, "Villain Token")
	if token.Power != 2 || token.Toughness != 1 || !token.Keywords.Has(model.KeywordMenace) {
		t.Errorf("the token is %d/%d with keywords %v, want 2/1 with menace", token.Power, token.Toughness, token.Keywords)
	}
}

// TestEndlessRanksReturnsAsYourCommanderEntersOrAttacks checks "Whenever your commander enters or attacks, you may pay {1}{B}. If you do, return this card from your
// graveyard to your hand.".
func TestEndlessRanksReturnsAsYourCommanderEntersOrAttacks(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		cast     bool
		attacker string
		returns  bool
	}{
		"your commander enters":    {cast: true, returns: true},
		"your commander attacks":   {attacker: "Tobias Andrion", returns: true},
		"another creature attacks": {attacker: "Grizzly Bears"},
	} {
		permanents := with(append(lands("Swamp", 4), append(lands("Plains", 2), lands("Island", 2)...)...), "Grizzly Bears")
		if !c.cast {
			permanents = with(permanents, "Tobias Andrion")
		}
		s := marshalStart("Tobias Andrion", "Lyra Dawnbringer", permanents...)
		s.Players[0].Graveyard = []string{"Endless Ranks of HYDRA"}
		g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)

		if c.cast {
			mustCastNamed(t, g, mustInHandOrCommandZone(t, g, "Tobias Andrion"))
		} else {
			mustAttackWith(t, g, []string{c.attacker}, []model.PlayerID{1})
		}

		var want []string
		if c.returns {
			want = []string{"Endless Ranks of HYDRA"}
		}
		if got := names(g, g.Hand(0)); !slices.Equal(got, want) {
			t.Errorf("%s: Hand(0) = %q, want %q", name, got, want)
		}
	}
}

// TestEndlessRanksStaysInTheGraveyardWithoutTheMana checks "If you do": with no mana to pay {1}{B}, the card stays.
func TestEndlessRanksStaysInTheGraveyardWithoutTheMana(t *testing.T) {
	t.Parallel()

	s := marshalStart("Tobias Andrion", "Lyra Dawnbringer", engine.Permanent{Card: "Tobias Andrion"})
	s.Players[0].Graveyard = []string{"Endless Ranks of HYDRA"}
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)

	mustAttackWith(t, g, []string{"Tobias Andrion"}, []model.PlayerID{1})

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Endless Ranks of HYDRA"}) {
		t.Errorf("Graveyard(0) = %q, want Endless Ranks", got)
	}
}

// TestEndlessRanksIgnoresAnOpponentsCommander checks "your commander".
func TestEndlessRanksIgnoresAnOpponentsCommander(t *testing.T) {
	t.Parallel()

	permanents := append(theirs("Lyra Dawnbringer"), lands("Swamp", 2)...)
	s := marshalStart("Tobias Andrion", "Lyra Dawnbringer", permanents...)
	s.Players[0].Graveyard = []string{"Endless Ranks of HYDRA"}
	s.Active = 1
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)

	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: mustPermanentNamed(t, g, 1, "Lyra Dawnbringer").ID, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); len(got) != 0 {
		t.Errorf("Hand(0) = %q, want Endless Ranks still in the graveyard", got)
	}
}
