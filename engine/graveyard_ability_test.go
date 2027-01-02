package engine_test

// Relentless Drednok: "Lifelink / {2}{B}, Exile this card from your graveyard: You draw a card and lose 1 life."

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const drednok = "Relentless Drednok"

// TestRule113_6m_AnAbilityWhoseCostExilesItsCardFromTheGraveyardFunctionsThereOnly checks 113.6j, 113.6m: it can't be activated, and isn't listed, from a hand or the battlefield.
func TestRule113_6m_AnAbilityWhoseCostExilesItsCardFromTheGraveyardFunctionsThereOnly(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		start func() (engine.Start, func(g *engine.Game) model.ObjectID)
	}{
		{name: "hand", start: func() (engine.Start, func(g *engine.Game) model.ObjectID) {
			s := drednokStart()
			s.Players[0].Hand, s.Players[0].Graveyard = []string{drednok}, nil
			return s, func(g *engine.Game) model.ObjectID { return g.Hand(0)[0] }
		}},
		{name: "battlefield", start: func() (engine.Start, func(g *engine.Game) model.ObjectID) {
			s := drednokStart()
			s.Players[0].Graveyard = nil
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: drednok})
			return s, func(g *engine.Game) model.ObjectID { return g.Permanents(0)[3] }
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start, find := tc.start()
			g := mustStartAt(t, engine.Config{}, start)
			card := find(g)

			if got := offered(g, 0, card); len(got) != 0 {
				t.Errorf("Actions(0) offers %v, want nothing", got)
			}
			if err := g.ActivateAbility(0, card, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrNotFunctioning) {
				t.Errorf("ActivateAbility error = %v, want %v", err, engine.ErrNotFunctioning)
			}
		})
	}
}

// TestRule602_2_OnlyTheOwnerOfACardInAGraveyardActivatesItsAbility checks 602.2, 108.4a: a card in a graveyard has no controller, so its owner alone is listed its ability and activates it.
func TestRule602_2_OnlyTheOwnerOfACardInAGraveyardActivatesItsAbility(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, drednokStart())
	card := g.Graveyard(0)[0]

	if a, ok := offered(g, 0, card)[0]; !ok || !a.Payable || !a.Cost.ExileFromGraveyard {
		t.Errorf("Actions(0) offers %+v, %t for the Drednok, want its ability payable", a, ok)
	}
	mustPass(t, g, 0)
	if got := offered(g, 1, card); len(got) != 0 {
		t.Errorf("Actions(1) offers %v of player 0's card, want nothing", got)
	}
	if err := g.ActivateAbility(1, card, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrNoSuchPermanent) {
		t.Errorf("ActivateAbility(1, card of player 0) error = %v, want %v", err, engine.ErrNoSuchPermanent)
	}
}

// TestRule602_2_AnUnpayableAbilityLeavesTheCardInTheGraveyard checks 602.2, 601.2g-h: with no {B}, the card isn't exiled.
func TestRule602_2_AnUnpayableAbilityLeavesTheCardInTheGraveyard(t *testing.T) {
	t.Parallel()

	s := drednokStart()
	s.Battlefield = s.Battlefield[:2]
	g := mustStartAt(t, engine.Config{}, s)

	if err := g.ActivateAbility(0, g.Graveyard(0)[0], 0, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("ActivateAbility error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if got := names(g, g.Graveyard(0)); len(got) != 1 || len(g.Exile()) != 0 {
		t.Errorf("graveyard = %v, exile = %v, want the card in the graveyard", got, names(g, g.Exile()))
	}
}

// drednokStart is a game in player 0's main phase, where player 0 has three Swamps, a Drednok in their graveyard and a card to draw, and player 1 nothing.
func drednokStart() engine.Start {
	swamp := engine.Permanent{Card: "Swamp"}
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Graveyard: []string{drednok}, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: []engine.Permanent{swamp, swamp, swamp},
	}
}
