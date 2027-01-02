package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const nyami = "N'Yami-Class Mother Ship"

// TestNYamiClassMotherShipPutsTheTopPermanentCardOntoTheBattlefieldOrIntoYourHand checks "Whenever this Vehicle deals combat damage to a player, look at the
// top card of your library. If it's a permanent card, you may put it onto the battlefield. If you don't put it onto the battlefield, put it into your hand.",
// with "Flying, vigilance, haste" and "Crew 3".
func TestNYamiClassMotherShipPutsTheTopPermanentCardOntoTheBattlefieldOrIntoYourHand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		top       string
		chooser   engine.Chooser
		permanent int
		hand      int
	}{
		{"a permanent", "Grizzly Bears", engine.DefaultChooser{}, 1, 0},
		{"a land", "Forest", engine.DefaultChooser{}, 1, 0},
		{"declined", "Grizzly Bears", decliner{declined: []model.Action{model.ActionPutOntoBattlefield}}, 0, 1},
		{"an instant", "Lightning Bolt", engine.DefaultChooser{}, 0, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, permanentsNamed(nyami, "Hill Giant")...)
			s.Players[0].Library = engine.NewLibrary("Island", test.top)
			g := mustGameChoosingAt(t, test.chooser, s)
			ship := mustPermanentNamed(t, g, 0, nyami)
			for _, k := range []model.Keyword{model.KeywordFlying, model.KeywordVigilance, model.KeywordHaste} {
				if !ship.Keywords.Has(k) {
					t.Errorf("%s keywords lack %v", nyami, k)
				}
			}
			mustActivate(t, g, nyami, 1, engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Hill Giant").ID}})
			mustResolveStack(t, g)
			before := len(g.Permanents(0))

			mustAttackWith(t, g, []string{nyami}, []model.PlayerID{1})

			if got := len(g.Permanents(0)) - before; got != test.permanent {
				t.Errorf("new permanents = %d, want %d", got, test.permanent)
			}
			if got := len(g.Hand(0)); got != test.hand {
				t.Errorf("len(Hand(0)) = %d, want %d", got, test.hand)
			}
		})
	}
}

// TestNYamiClassMotherShipPutsAnAuraWithNothingToEnchantIntoYourHand checks "If you don't put it onto the battlefield, put it into your hand." for an Aura that
// can't enter the battlefield (303.4g): with the trigger waiting, the only creature and the Vehicle are destroyed.
func TestNYamiClassMotherShipPutsAnAuraWithNothingToEnchantIntoYourHand(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Bedevil", "Lightning Bolt"}, append(append(lands("Swamp", 2), lands("Mountain", 2)...), permanentsNamed(nyami, "Hill Giant")...)...)
	s.Players[0].Library = engine.NewLibrary("Island", "Holy Mantle")
	g := mustGameAt(t, s)
	ship := mustPermanentNamed(t, g, 0, nyami).ID
	giant := mustPermanentNamed(t, g, 0, "Hill Giant").ID
	mustActivate(t, g, nyami, 1, engine.CastChoices{Paid: []model.ObjectID{giant}})
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 0, model.Attack{Attacker: ship, Defender: 1})
	for range 20 {
		if len(g.Stack()) > 0 {
			break
		}
		mustPass(t, g, g.WaitsOn().Player)
	}
	mustCast(t, g, "Lightning Bolt", model.TargetObject(giant))
	mustPass(t, g, 0)
	mustPass(t, g, 1)
	mustCast(t, g, "Bedevil", model.TargetObject(ship))

	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Holy Mantle"}) {
		t.Errorf("Hand(0) = %q, want Holy Mantle", got)
	}
}
