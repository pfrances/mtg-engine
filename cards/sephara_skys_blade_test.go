package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// byFliers is the way of casting Sephara for {W} and tapping the creatures, "rather than pay this spell's mana cost".
func byFliers(fliers ...model.ObjectID) engine.CastChoices {
	return engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindRatherThanPayingManaCost}, Paid: fliers}
}

// sepharaGame has player 0, in their main phase, hold Sephara and control the permanents; it returns Sephara and those of them player 0 controls.
func sepharaGame(t *testing.T, permanents ...engine.Permanent) (*engine.Game, model.ObjectID, []model.ObjectID) {
	t.Helper()

	g := mustGameAt(t, mainPhase([]string{"Sephara, Sky's Blade"}, permanents...))
	return g, mustInHand(t, g, "Sephara, Sky's Blade"), g.Permanents(0)
}

// TestSepharaIsCastByPayingWAndTappingFourFliers checks "You may pay {W} and tap four untapped creatures you control with flying rather than pay this spell's mana cost.":
// creatures that just came under their controller's control may be tapped for it (302.6).
func TestSepharaIsCastByPayingWAndTappingFourFliers(t *testing.T) {
	t.Parallel()

	angels := permanentsNamed("Serra Angel", "Serra Angel", "Serra Angel", "Serra Angel")
	for i := range angels {
		angels[i].SummoningSick = true
	}
	g, sephara, ids := sepharaGame(t, append(angels, permanentsNamed("Plains")...)...)
	fliers := ids[:4]

	if got := g.CastOptions(0, sephara, byFliers()).Paid; !slices.Equal(got, fliers) {
		t.Fatalf("CastOptions(Sephara).Paid = %v, want the four Serra Angels %v", got, fliers)
	}
	if err := g.CastSpell(0, sephara, byFliers(fliers...)); err != nil {
		t.Fatalf("CastSpell(0, Sephara) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := tappedPermanents(g); got != 5 {
		t.Errorf("player 0 has %d tapped permanents, want the four Angels and the Plains", got)
	}
	if got := len(g.Permanents(0)); got != 6 {
		t.Errorf("Permanents(0) = %q, want Sephara among them", names(g, g.Permanents(0)))
	}
}

// TestSepharaNeedsFourUntappedFliersYouControl checks "four untapped creatures you control with flying": three of them don't pay, whatever the fourth permanent is.
func TestSepharaNeedsFourUntappedFliersYouControl(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		fourth []engine.Permanent
	}{
		{name: "none"},
		{name: "a tapped flier", fourth: []engine.Permanent{{Card: "Serra Angel", Tapped: true}}},
		{name: "a creature without flying", fourth: []engine.Permanent{{Card: "Grizzly Bears"}}},
		{name: "an opponent's flier", fourth: []engine.Permanent{{Card: "Serra Angel", Owner: 1, EnteredUnder: 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, sephara, _ := sepharaGame(t, append(permanentsNamed("Plains", "Serra Angel", "Serra Angel", "Serra Angel"), tc.fourth...)...)
			paid := slices.Concat(g.Permanents(0), g.Permanents(1))[1:] // every permanent but the Plains

			if got := payableCasts(g, sephara); len(got) != 0 {
				t.Errorf("Actions(0) lists %d ways to pay for Sephara, want none", len(got))
			}
			if got := g.CastOptions(0, sephara, byFliers()).Paid; len(got) != 0 {
				t.Errorf("CastOptions(Sephara).Paid = %v, want none, as no four are there", got)
			}
			if err := g.CastSpell(0, sephara, byFliers(paid...)); !errors.Is(err, engine.ErrIllegalPaid) {
				t.Errorf("CastSpell(0, Sephara) error = %v, want %v", err, engine.ErrIllegalPaid)
			}
		})
	}
}

// TestSepharasFliersTappedForTheCostArentTappedForMana checks that a flying creature tapped for the cost can't also be tapped for the {W} (601.2g-h): Birds of Paradise,
// the only source of white mana, is one of four fliers or the fifth.
func TestSepharasFliersTappedForTheCostArentTappedForMana(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		others      []string
		payable     bool
		offersBirds bool
		first       int // of the four permanents tapped, the Birds being the permanent 0
	}{
		{name: "the fourth flier", others: []string{"Serra Angel", "Serra Angel", "Serra Angel"}},
		{name: "a fifth flier", others: []string{"Serra Angel", "Serra Angel", "Serra Angel", "Serra Angel"}, payable: true, first: 1},
		{name: "a fourth flier and a Plains", others: []string{"Serra Angel", "Serra Angel", "Serra Angel", "Plains"}, payable: true, offersBirds: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, sephara, ids := sepharaGame(t, permanentsNamed(append([]string{"Birds of Paradise"}, tc.others...)...)...)
			birds := ids[0]

			if got := len(payableCasts(g, sephara)) > 0; got != tc.payable {
				t.Errorf("Actions(0) lists Sephara payable for fliers = %t, want %t", got, tc.payable)
			}
			offered := g.CastOptions(0, sephara, byFliers()).Paid
			if slices.Contains(offered, birds) != tc.offersBirds {
				t.Errorf("CastOptions(Sephara).Paid = %q, want the Birds among them = %t", names(g, offered), tc.offersBirds)
			}
			paid := ids[tc.first : tc.first+4]
			err := g.CastSpell(0, sephara, byFliers(paid...))
			if (err == nil) != tc.payable {
				t.Errorf("CastSpell(0, Sephara, tapping %q) error = %v, want it cast = %t", names(g, paid), err, tc.payable)
			}
		})
	}
}

// TestSepharaGivesTheOtherFliersYouControlIndestructible checks "Other creatures you control with flying have indestructible.": Wrath of God destroys the rest, Sephara herself included.
func TestSepharaGivesTheOtherFliersYouControlIndestructible(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Wrath of God"}, append(permanentsNamed("Sephara, Sky's Blade", "Serra Angel", "Grizzly Bears", "Plains", "Plains", "Plains", "Plains"), opponents("Serra Angel")...)...))

	mustCastAndResolve(t, g, "Wrath of God")

	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{"Serra Angel", "Plains", "Plains", "Plains", "Plains"}) {
		t.Errorf("Permanents(0) = %q, want the other flier and the lands", got)
	}
	if got := g.Permanents(1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want their Serra Angel destroyed", names(g, got))
	}
}

// TestSepharasCommanderTaxIsPaidWithTheAlternativeCost checks 118.9d, 903.8: cast from the command zone a second time, {2} more is paid with {W} and the fliers.
func TestSepharasCommanderTaxIsPaidWithTheAlternativeCost(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Serra Angel", "Serra Angel", "Serra Angel", "Serra Angel", "Plains", "Plains", "Plains")...)
	s.Players[0].Commanders = []engine.Commander{{Card: "Sephara, Sky's Blade", Casts: 1}}
	s.Players[1].Commanders = []engine.Commander{{Card: "Ghalta, Primal Hunger"}}
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)
	sephara := g.CommandZone(0)[0]

	total, err := g.CastCost(0, sephara, byFliers())
	if err != nil {
		t.Fatalf("CastCost(Sephara) returned unexpected error: %v", err)
	}
	if want := (model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 1}}); total.Cost.Mana != want || total.Cost.TapUntapped.N != 4 || !total.Payable {
		t.Errorf("CastCost(Sephara) = %+v, payable %t, want {2}{W} and four creatures to tap, payable", total.Cost, total.Payable)
	}
}

// payableCasts returns the ways of casting the card that player 0's actions list as payable.
func payableCasts(g *engine.Game, id model.ObjectID) []engine.Action {
	return slices.DeleteFunc(g.Actions(0), func(a engine.Action) bool { return a.Kind != engine.ActionKindCast || a.Object != id || !a.Payable })
}
