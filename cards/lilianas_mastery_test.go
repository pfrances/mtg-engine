package cards_test

import "testing"

// TestLilianasMasteryCreatesTwoZombiesAndGivesZombiesYouControlPlusOne checks "Zombies you control get +1/+1." and "When this enchantment enters, create two
// 2/2 black Zombie creature tokens.".
func TestLilianasMasteryCreatesTwoZombiesAndGivesZombiesYouControlPlusOne(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Liliana's Mastery"}, with(theirs("Severed Legion"), "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Grizzly Bears")...)
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Liliana's Mastery")

	if got := countNamed(g, 0, "Zombie Token"); got != 2 {
		t.Errorf("player 0 has %d Zombie tokens, want 2", got)
	}
	if got := ptOf(t, g, 0, "Zombie Token"); got != [2]int{3, 3} {
		t.Errorf("a Zombie token is %v, want [3 3]", got)
	}
	if got := ptOf(t, g, 0, "Grizzly Bears"); got != [2]int{2, 2} {
		t.Errorf("Grizzly Bears is %v, want [2 2]", got)
	}
	if got := ptOf(t, g, 1, "Severed Legion"); got != [2]int{2, 2} {
		t.Errorf("the opponent's Severed Legion is %v, want [2 2]", got)
	}
}
