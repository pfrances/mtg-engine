package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAyaraDrainsAsItOrAnotherBlackCreatureYouControlEnters checks "Whenever Ayara or another black creature you control enters, each opponent loses 1 life and
// you gain 1 life.".
func TestAyaraDrainsAsItOrAnotherBlackCreatureYouControlEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Ayara, First of Locthwain", "Typhoid Rats", "Grizzly Bears"}, with(swamps(4), "Forest", "Forest")...))

	mustCastAndResolve(t, g, "Ayara, First of Locthwain")
	if got, want := lifeOfEach(g), []int{21, 19}; !slices.Equal(got, want) {
		t.Fatalf("life = %v as Ayara enters, want %v", got, want)
	}
	mustCastAndResolve(t, g, "Typhoid Rats")
	mustCastAndResolve(t, g, "Grizzly Bears")

	if got, want := lifeOfEach(g), []int{22, 18}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v: a green creature drains nothing", got, want)
	}
}

// TestAyaraDrainsEachOpponent checks "each opponent", of two.
func TestAyaraDrainsEachOpponent(t *testing.T) {
	t.Parallel()

	s := threePlayers(swamps(3)...)
	s.Players[0].Hand = []string{"Ayara, First of Locthwain"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Ayara, First of Locthwain")

	if got, want := lifeOfEach(g), []int{21, 19, 19}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}

// TestAyaraSeesNoBlackCreatureOfAnOpponentEnter checks "you control".
func TestAyaraSeesNoBlackCreatureOfAnOpponentEnter(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(theirs("Swamp"), "Ayara, First of Locthwain")...)
	s.Active = 1
	s.Players[1].Hand = []string{"Typhoid Rats"}
	g := mustGameAt(t, s)

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Typhoid Rats) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := lifeOfEach(g), []int{20, 20}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}

// TestAyaraSacrificesAnotherBlackCreatureYouControlToDraw checks "{T}, Sacrifice another black creature: Draw a card.".
func TestAyaraSacrificesAnotherBlackCreatureYouControlToDraw(t *testing.T) {
	t.Parallel()

	start := mainPhase(nil, with(theirs("Typhoid Rats"), "Ayara, First of Locthwain", "Typhoid Rats", "Grizzly Bears")...)
	g := mustGameAt(t, start)

	mustActivate(t, g, "Ayara, First of Locthwain", 1, sacrificing(mustPermanentNamed(t, g, 0, "Typhoid Rats").ID))
	mustResolveStack(t, g)

	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want 1", got)
	}

	for _, tc := range []struct {
		player model.PlayerID
		name   string
	}{
		{0, "Ayara, First of Locthwain"},
		{0, "Grizzly Bears"},
		{1, "Typhoid Rats"},
	} {
		g := mustGameAt(t, start)
		ayara := mustPermanentNamed(t, g, 0, "Ayara, First of Locthwain").ID

		if err := g.ActivateAbility(0, ayara, 1, sacrificing(mustPermanentNamed(t, g, tc.player, tc.name).ID)); err == nil {
			t.Errorf("ActivateAbility(sacrificing player %d's %s) returned no error, want one", tc.player, tc.name)
		}
	}
}
