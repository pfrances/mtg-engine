package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// A refusal to cast a spell says the stage of casting it failed at (601.2, 601.3): the permission to cast it from where it is, the timing,
// what prohibits it, its cost, then its payment.
func TestRule601_3_RefusalSaysTheStageOfCasting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setup     func(t *testing.T, g *engine.Game) (engine.ObjectID, engine.CastChoices)
		wantStage engine.CastStage
		wantErr   error
	}{
		{
			// No rule lets a player cast a card from their graveyard (601.3).
			name: "from_the_graveyard",
			setup: func(_ *testing.T, g *engine.Game) (engine.ObjectID, engine.CastChoices) {
				engine.PutInGraveyard(g, 0, "Grizzly Bears")
				return g.Graveyard(0)[0], engine.CastChoices{}
			},
			wantStage: engine.CastStagePermission, wantErr: engine.ErrNoPermission,
		},
		{
			// Grizzly Bears has no warp cost, and no permission gives it one (601.2b, 118.9).
			name: "for_a_cost_it_has_not",
			setup: func(_ *testing.T, g *engine.Game) (engine.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{Cost: model.WarpCost}
			},
			wantStage: engine.CastStagePermission, wantErr: engine.ErrNoSuchWay,
		},
		{
			// A creature spell while Opt is on the stack: not at sorcery speed, and it has no flash (117.1a, 307.1).
			name: "a_creature_on_a_spell",
			setup: func(t *testing.T, g *engine.Game) (engine.ObjectID, engine.CastChoices) {
				t.Helper()
				mustCastWithFloatingMana(t, g, 0, "Opt", engine.ColorBlue)
				return engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}
			},
			wantStage: engine.CastStageTiming, wantErr: engine.ErrCantCastNow,
		},
		{
			// Void Winnower's controller is player 1, and Grizzly Bears's mana value is 2, which is even.
			name: "an_even_mana_value_against_void_winnower",
			setup: func(_ *testing.T, g *engine.Game) (engine.ObjectID, engine.CastChoices) {
				engine.PutOntoBattlefield(g, 1, "Void Winnower")
				return engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}
			},
			wantStage: engine.CastStageProhibition, wantErr: engine.ErrProhibited,
		},
		{
			// A land can't be cast: a rule of the game prohibits it (305.9).
			name: "a_land",
			setup: func(_ *testing.T, g *engine.Game) (engine.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Island")[0], engine.CastChoices{}
			},
			wantStage: engine.CastStageProhibition, wantErr: engine.ErrCantCastLand,
		},
		{
			// Grizzly Bears's cost {1}{G} has no X, so X is 0 (107.3).
			name: "x_for_a_cost_without_x",
			setup: func(_ *testing.T, g *engine.Game) (engine.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{X: 2}
			},
			wantStage: engine.CastStageCost, wantErr: engine.ErrIllegalX,
		},
		{
			// X is a natural number: a cost with X = -1 can't be paid (107.1b, 107.3a).
			name: "a_negative_x",
			setup: func(_ *testing.T, g *engine.Game) (engine.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Stroke of Genius")[0], engine.CastChoices{X: -1, Targets: oneEach(engine.TargetPlayer(0))}
			},
			wantStage: engine.CastStageCost, wantErr: engine.ErrIllegalX,
		},
		{
			// Player 0 has no mana in their pool and no land to pay {1}{G} with (601.2g-h).
			name: "without_the_mana",
			setup: func(_ *testing.T, g *engine.Game) (engine.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}
			},
			wantStage: engine.CastStagePayment, wantErr: engine.ErrNotEnoughMana,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			id, choices := tc.setup(t, g)

			err := g.CastSpell(0, id, choices)
			ce, ok := errors.AsType[*engine.CastError](err)
			if !ok {
				t.Fatalf("CastSpell(%s) = %v, want a *CastError", g.Name(id), err)
			}
			if ce.Stage != tc.wantStage {
				t.Errorf("CastSpell(%s) stage = %v, want %v", g.Name(id), ce.Stage, tc.wantStage)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("CastSpell(%s) = %v, want %v", g.Name(id), err, tc.wantErr)
			}
		})
	}
}

// A card no permission lets a player cast from where it is is refused for that, whatever value of X they choose (601.3),
// and not as a card not in their hand, which is for playing a land (305.1).
func TestRule601_3_NoPermissionWhateverX(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInGraveyard(g, 0, "Stroke of Genius")
	id := g.Graveyard(0)[0]

	err := g.CastSpell(0, id, engine.CastChoices{X: 3, Targets: oneEach(engine.TargetPlayer(0))})
	if !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(Stroke of Genius from the graveyard, X=3) = %v, want %v", err, engine.ErrNoPermission)
	}
	if errors.Is(err, engine.ErrNotInHand) {
		t.Errorf("CastSpell(Stroke of Genius from the graveyard, X=3) = %v, want not %v, which is for playing a land", err, engine.ErrNotInHand)
	}
}
