package cards_test

import (
	"slices"
	"testing"
)

// TestVengefulDeadHasEachOpponentLoseOneLifeForItselfAndEachZombieThatDies checks "Whenever this creature or another Zombie dies, each opponent loses 1 life.",
// whoever controls the Zombie: not for a creature that is no Zombie.
func TestVengefulDeadHasEachOpponentLoseOneLifeForItselfAndEachZombieThatDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, routStart(with(theirs("Severed Legion"), "Vengeful Dead", "Khenra Eternal", "Grizzly Bears")...))

	mustCastAndResolve(t, g, "Rout")

	if got, want := lifeOfEach(g), []int{20, 17}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}

// TestVengefulDeadThatIsNoZombieDrainsAsItDies checks "this creature": the Dead assimilated are a Borg and no Zombie.
func TestVengefulDeadThatIsNoZombieDrainsAsItDies(t *testing.T) {
	t.Parallel()

	g := assimilated(t, "Vengeful Dead")

	mustCastAndResolve(t, g, "Rout")

	if got, want := lifeOfEach(g), []int{20, 19}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}

// TestVengefulDeadHasEachOfTwoOpponentsLoseLife checks "each opponent", of two.
func TestVengefulDeadHasEachOfTwoOpponentsLoseLife(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Vengeful Dead", "Plains", "Plains", "Plains", "Plains", "Plains")...)
	s.Players[0].Hand = []string{"Rout"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Rout")

	if got, want := lifeOfEach(g), []int{20, 19, 19}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}
