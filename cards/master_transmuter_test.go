package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestMasterTransmuterReturnsAnArtifactItsControllerControls checks "{U}, {T}, Return an artifact you control to its owner's hand" (400.3, 601.2h): the one named goes to the hand of its owner,
// tapped or not, as the ability is activated, and Master Transmuter itself may be the one.
func TestMasterTransmuterReturnsAnArtifactItsControllerControls(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		others   []engine.Permanent
		returned string
		hands    [2][]string
	}{
		{name: "an artifact", others: permanentsNamed("Darksteel Plate"), returned: "Darksteel Plate", hands: [2][]string{{"Darksteel Plate"}}},
		{name: "a tapped artifact", others: []engine.Permanent{{Card: "Sol Ring", Tapped: true}}, returned: "Sol Ring", hands: [2][]string{{"Sol Ring"}}},
		{name: "itself", returned: "Master Transmuter", hands: [2][]string{{"Master Transmuter"}}},
		{name: "a token", others: []engine.Permanent{{Card: "Sol Ring", Token: true}}, returned: "Sol Ring"}, // which ceases to exist (111.7)
		{name: "an opponent's artifact they control", others: []engine.Permanent{{Card: "Darksteel Plate", Owner: 1}}, returned: "Darksteel Plate", hands: [2][]string{1: {"Darksteel Plate"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Master Transmuter", "Island"), tc.others...)...))
			transmuter := mustPermanentNamed(t, g, 0, "Master Transmuter").ID
			returned := mustPermanentNamed(t, g, 0, tc.returned).ID

			if got := g.ActivationOptions(0, transmuter, listedAbility(t, g, transmuter, 0), engine.CastChoices{}).Paid; !slices.Contains(got, returned) {
				t.Errorf("ActivationOptions(0, Master Transmuter).Paid = %v, want %s among them", got, tc.returned)
			}
			if err := g.ActivateAbility(0, transmuter, 0, engine.CastChoices{Paid: []model.ObjectID{returned}}); err != nil {
				t.Fatalf("ActivateAbility(0, Master Transmuter) returned unexpected error: %v", err)
			}

			for p, want := range tc.hands {
				if got := names(g, g.Hand(model.PlayerID(p))); !slices.Equal(got, want) {
					t.Errorf("Hand(%d) = %q as the ability is activated, want %q", p, got, want)
				}
			}
			if !mustObject(t, g, transmuter).Tapped {
				t.Error("Master Transmuter, as it last existed if it was returned, is untapped, want it tapped for the {T} of its cost")
			}
			if got := permanentsCount(g, tc.returned); got != 0 {
				t.Errorf("%d %s on the battlefield, want it returned", got, tc.returned)
			}
		})
	}
}

// TestMasterTransmuterReturnsNothingButAnArtifactItsControllerControls checks the "artifact" and the "you control" of its cost (118.3, 601.2h).
func TestMasterTransmuterReturnsNothingButAnArtifactItsControllerControls(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		other engine.Permanent
	}{
		{name: "their artifact an opponent controls", other: engine.Permanent{Card: "Darksteel Plate", EnteredUnder: 1}},
		{name: "a creature", other: engine.Permanent{Card: "Grizzly Bears"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Master Transmuter", "Island"), tc.other)...))
			transmuter := mustPermanentNamed(t, g, 0, "Master Transmuter").ID
			other := mustPermanentNamed(t, g, tc.other.EnteredUnder, tc.other.Card).ID

			if got := g.ActivationOptions(0, transmuter, listedAbility(t, g, transmuter, 0), engine.CastChoices{}).Paid; slices.Contains(got, other) {
				t.Errorf("ActivationOptions(0, Master Transmuter).Paid = %v, want %s left out", got, tc.other.Card)
			}
			if err := g.ActivateAbility(0, transmuter, 0, engine.CastChoices{Paid: []model.ObjectID{other}}); !errors.Is(err, engine.ErrIllegalPaid) {
				t.Errorf("ActivateAbility(0, Master Transmuter) error = %v, want %v", err, engine.ErrIllegalPaid)
			}
		})
	}
}

// TestMasterTransmuterReturnsTheArtifactThatPaysItsMana checks 601.2g, 601.2h: the artifact returned may first be tapped for the {U} of the same activation.
func TestMasterTransmuterReturnsTheArtifactThatPaysItsMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Master Transmuter", "Seat of the Synod")...))
	transmuter := mustPermanentNamed(t, g, 0, "Master Transmuter").ID
	seat := mustPermanentNamed(t, g, 0, "Seat of the Synod").ID

	if !mustListedActivation(t, g, transmuter).Payable {
		t.Error("Actions(0) lists the ability as not payable")
	}
	if err := g.ActivateAbility(0, transmuter, 0, engine.CastChoices{Paid: []model.ObjectID{seat}}); err != nil {
		t.Fatalf("ActivateAbility(0, Master Transmuter) returned unexpected error: %v", err)
	}
	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Seat of the Synod"}) {
		t.Errorf("Hand(0) = %q, want Seat of the Synod", got)
	}
}

// TestMasterTransmuterMayPutAnArtifactCardOntoTheBattlefield checks "You may put an artifact card from your hand onto the battlefield.": an artifact card alone, the one returned too, or none.
func TestMasterTransmuterMayPutAnArtifactCardOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name           string
		puts           bool
		returned, card string
		want           []string // left in hand
	}{
		{name: "an artifact card", puts: true, returned: "Sol Ring", card: "Darksteel Plate"},
		{name: "the card returned", puts: true, returned: "Master Transmuter", card: "Grizzly Bears", want: []string{"Grizzly Bears"}},
		{name: "none", returned: "Sol Ring", card: "Darksteel Plate", want: []string{"Darksteel Plate"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, puttingFirst(tc.puts), mainPhase([]string{tc.card}, append(permanentsNamed("Master Transmuter", "Island"), engine.Permanent{Card: "Sol Ring", Token: true})...))

			mustActivate(t, g, "Master Transmuter", 0, engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, tc.returned).ID}})
			mustResolveStack(t, g)

			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.want) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.want)
			}
		})
	}
}

// puttingFirst puts the first card offered onto the battlefield if it is true and none if not, and chooses as [engine.DefaultChooser] does otherwise.
type puttingFirst bool

func (puts puttingFirst) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionPutOntoBattlefield {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	if puts {
		return []int{0}, true
	}
	return nil, true
}
