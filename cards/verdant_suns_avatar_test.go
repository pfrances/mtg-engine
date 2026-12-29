package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestVerdantSunsAvatarGainsLifeEqualToTheToughnessOfTheCreatureEntering checks "Whenever this creature or another creature you control enters".
func TestVerdantSunsAvatarGainsLifeEqualToTheToughnessOfTheCreatureEntering(t *testing.T) {
	t.Parallel()

	for card, c := range map[string]struct {
		permanents []engine.Permanent
		want       int
	}{
		"Verdant Sun's Avatar": {forests(7), 25},
		"Hill Giant":           {with(append(forests(4), permanentsNamed("Mountain")...), "Verdant Sun's Avatar"), 23},
	} {
		g := mustGameAt(t, mainPhase([]string{card}, c.permanents...))

		mustCastFromHandAndResolve(t, g)

		if got := mustPlayer(t, g, 0).Life; got != c.want {
			t.Errorf("Player(0).Life after %s entered = %d, want %d", card, got, c.want)
		}
	}
}

// TestVerdantSunsAvatarSeesNoCreatureOfAnOpponents checks "you control": the Beast token Beast Within creates for an opponent is theirs.
func TestVerdantSunsAvatarSeesNoCreatureOfAnOpponents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Beast Within"}, with(append(forests(3), opponents("Sol Ring")...), "Verdant Sun's Avatar")...))

	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Sol Ring").ID)

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d, want 20", got)
	}
}
