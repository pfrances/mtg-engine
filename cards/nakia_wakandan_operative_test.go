package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestNakiaCrownsYouAsYourCommanderEnters checks "Whenever your commander enters, you become the monarch.", and not as another creature does.
func TestNakiaCrownsYouAsYourCommanderEnters(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		card    string
		crowned bool
	}{
		{card: "Tobias Andrion", crowned: true},
		{card: "Grizzly Bears"},
	} {
		t.Run(tt.card, func(t *testing.T) {
			t.Parallel()

			s := monarchStart([]string{"Grizzly Bears"}, permanentsNamed("Nakia, Wakandan Operative", "Plains", "Island", "Forest", "Forest", "Forest")...)
			s.Players[0].Commanders = []engine.Commander{{Card: "Tobias Andrion"}}
			s.Players[1].Commanders = []engine.Commander{{Card: "Tobias Andrion"}}
			for i := range s.Players {
				s.Players[i].Life = 40
			}
			g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)
			card := mustInHandOrCommandZone(t, g, tt.card)

			if err := g.CastSpell(0, card, engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(%s) returned unexpected error: %v", tt.card, err)
			}
			mustResolveStack(t, g)

			if _, got := g.Monarch(); got != tt.crowned {
				t.Errorf("there is a monarch = %t, want %t", got, tt.crowned)
			}
		})
	}
}

// mustInHandOrCommandZone returns player 0's card of that name, in their hand or their commander.
func mustInHandOrCommandZone(t *testing.T, g *engine.Game, name string) model.ObjectID {
	t.Helper()

	for _, id := range g.CommandZone(0) {
		if mustObject(t, g, id).Name == name {
			return id
		}
	}
	return mustInHand(t, g, name)
}

// TestNakiaPutsTwoCountersOnACreatureOrAVehicle checks "{2}, {T}: Put two +1/+1 counters on target creature or Vehicle.".
func TestNakiaPutsTwoCountersOnACreatureOrAVehicle(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("Nakia, Wakandan Operative", "Grizzly Bears", "Forest", "Forest")...))
	nakia, bears := mustPermanentNamed(t, g, 0, "Nakia, Wakandan Operative").ID, mustPermanentNamed(t, g, 0, "Grizzly Bears").ID

	if err := g.ActivateAbility(0, nakia, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("ActivateAbility(Nakia) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if o := mustPermanentNamed(t, g, 0, "Grizzly Bears"); o.Power != 4 || o.Toughness != 4 {
		t.Errorf("Grizzly Bears is %d/%d, want 4/4", o.Power, o.Toughness)
	}
}
