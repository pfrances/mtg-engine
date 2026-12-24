package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestGnarlingTargPumpsKlingonsAndWarriorsAsYouAttack checks "Whenever you attack, Klingons and Warriors you control get +2/+0 and gain trample until end of turn.",
// whether or not the Targ or they attack.
func TestGnarlingTargPumpsKlingonsAndWarriorsAsYouAttack(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Grizzly Bears", "Gnarling Targ", "Ferocious Colonist", "Professional Face-Breaker")...)
	s.Battlefield = append(s.Battlefield, opponents("Ferocious Colonist")...)
	g := mustGameAt(t, s)

	mustAttackPlayerOne(t, g, g.Permanents(0)[0])

	for _, tc := range []struct {
		name    string
		want    [2]int
		trample bool
	}{
		{name: "Grizzly Bears", want: [2]int{2, 2}},
		{name: "Gnarling Targ", want: [2]int{4, 5}, trample: true},
		{name: "Ferocious Colonist", want: [2]int{2, 1}, trample: true},
		{name: "Professional Face-Breaker", want: [2]int{4, 3}, trample: true},
	} {
		if got := powerToughness(t, g, tc.name); got != tc.want {
			t.Errorf("%s is %v, want %v", tc.name, got, tc.want)
		}
		if got := mustPermanentNamed(t, g, 0, tc.name).Keywords.Has(model.KeywordTrample); got != tc.trample {
			t.Errorf("%s has trample = %t, want %t", tc.name, got, tc.trample)
		}
	}
	if o := mustPermanentNamed(t, g, 1, "Ferocious Colonist"); o.Power != 0 || o.Keywords.Has(model.KeywordTrample) {
		t.Errorf("opponent's Ferocious Colonist has power %d, want 0 and no trample", o.Power)
	}
}
