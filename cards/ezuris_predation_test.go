package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestEzurisPredationFightsEachTokenWithADifferentCreatureAtOnce checks "For each creature your opponents control, create a 4/4 green Phyrexian Beast creature token.
// Each of those tokens fights a different one of those creatures": your own Grizzly Bears counts for none, and every fight is at once (608.2f), so the life
// Vampire Nighthawk's lifelink gains doesn't make Angel of Vitality bigger before it deals its damage.
func TestEzurisPredationFightsEachTokenWithADifferentCreatureAtOnce(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Ezuri's Predation"}, append(with(forests(8), "Grizzly Bears"), opponents("Vampire Nighthawk", "Angel of Vitality")...)...)
	s.Players[1].Life = 22
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	var beasts []model.ObjectID
	for i, name := range names(g, g.Permanents(0)) {
		if name == "Phyrexian Beast Token" {
			beasts = append(beasts, g.Permanents(0)[i])
		}
	}
	// The Beast that fought Vampire Nighthawk died to its deathtouch; a 4/4 Angel of Vitality would have killed the other too.
	if len(beasts) != 1 || mustObject(t, g, beasts[0]).Damage != 2 {
		t.Fatalf("Phyrexian Beast tokens left = %v, want one with 2 damage", beasts)
	}
	if got := countNamed(g, 1, "Vampire Nighthawk") + countNamed(g, 1, "Angel of Vitality"); got != 0 {
		t.Errorf("creatures the opponent keeps = %d, want 0", got)
	}
	if got := mustObject(t, g, mustPermanentNamed(t, g, 0, "Grizzly Bears").ID).Damage; got != 0 {
		t.Errorf("damage on your Grizzly Bears = %d, want 0", got)
	}
}
