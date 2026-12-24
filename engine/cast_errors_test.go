package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// A refusal to cast a spell says the stage of casting it failed at (601.2, 601.3): the permission to cast it from where it is, the timing,
// what prohibits it, its cost, then its payment.
func TestRule601_3_RefusalSaysTheStageOfCasting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setup     func(t *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices)
		wantStage spellcast.Stage
		wantErr   error
	}{
		{
			// No rule lets a player cast a card from their graveyard (601.3).
			name: "from_the_graveyard",
			setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				engine.PutInGraveyard(g, 0, "Grizzly Bears")
				return g.Graveyard(0)[0], engine.CastChoices{}
			},
			wantStage: spellcast.StagePermission, wantErr: engine.ErrNoPermission,
		},
		{
			// Grizzly Bears has no warp cost, and no permission gives it one (601.2b, 118.9).
			name: "for_a_cost_it_has_not",
			setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}
			},
			wantStage: spellcast.StagePermission, wantErr: engine.ErrNoSuchWay,
		},
		{
			// A creature spell while Opt is on the stack: not at sorcery speed, and it has no flash (117.1a, 307.1).
			name: "a_creature_on_a_spell",
			setup: func(t *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				t.Helper()
				mustCastWithManaInPool(t, g, 0, "Opt", model.ColorBlue)
				return engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}
			},
			wantStage: spellcast.StageTiming, wantErr: engine.ErrCantCastNow,
		},
		{
			// Lurrus allows a permanent spell from the graveyard with mana value 2 or less, and Bonecrusher Giant's is 3: no permission allows it,
			// which is the first stage, before the timing that Opt on the stack fails too (601.3, 117.1a).
			name: "over_the_permission_mana_value_on_a_spell",
			setup: func(t *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				t.Helper()
				engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
				mustCastWithManaInPool(t, g, 0, "Opt", model.ColorBlue)
				engine.PutInGraveyard(g, 0, "Bonecrusher Giant")
				return g.Graveyard(0)[0], engine.CastChoices{}
			},
			wantStage: spellcast.StagePermission, wantErr: engine.ErrNoPermission,
		},
		{
			// Void Winnower's controller is player 1, and Grizzly Bears's mana value is 2, which is even.
			name: "an_even_mana_value_against_void_winnower",
			setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				engine.PutOntoBattlefield(g, 1, "Void Winnower")
				return engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}
			},
			wantStage: spellcast.StageProhibition, wantErr: spellcast.ErrProhibited,
		},
		{
			// A land can't be cast: a rule of the game prohibits it (305.9).
			name: "a_land",
			setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Island")[0], engine.CastChoices{}
			},
			wantStage: spellcast.StageProhibition, wantErr: engine.ErrCantCastLand,
		},
		{
			// Grizzly Bears's cost {1}{G} has no X, so X is 0 (107.3).
			name: "x_for_a_cost_without_x",
			setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{X: 2}
			},
			wantStage: spellcast.StageCost, wantErr: engine.ErrIllegalX,
		},
		{
			// A value of X for a cost without X is refused at the first stage the cast fails: here the timing, for a sorcery with X
			// cast without paying its mana cost, so with X = 0 (107.3b, 117.1a).
			name: "x_for_a_cost_without_x_on_a_spell",
			setup: func(t *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				t.Helper()
				mustCastWithManaInPool(t, g, 0, "Opt", model.ColorBlue)
				engine.PutOntoBattlefield(g, 0, "Omniscience")
				return engine.PutCardInHand(g, 0, xSorcery()), engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}, X: 2}
			},
			wantStage: spellcast.StageTiming, wantErr: engine.ErrCantCastNow,
		},
		{
			// Or the permission, for Grizzly Bears from the graveyard (107.3, 601.3).
			name: "x_for_a_cost_without_x_from_the_graveyard",
			setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				engine.PutInGraveyard(g, 0, "Grizzly Bears")
				return g.Graveyard(0)[0], engine.CastChoices{X: 2}
			},
			wantStage: spellcast.StagePermission, wantErr: engine.ErrNoPermission,
		},
		{
			// X is a natural number: a cost with X = -1 can't be paid (107.1b, 107.3a).
			name: "a_negative_x",
			setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Stroke of Genius")[0], engine.CastChoices{X: -1, Targets: oneEach(model.TargetPlayer(0))}
			},
			wantStage: spellcast.StageCost, wantErr: engine.ErrIllegalX,
		},
		{
			// Player 0 has no mana in their pool and no land to pay {1}{G} with (601.2g-h).
			name: "without_the_mana",
			setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}
			},
			wantStage: spellcast.StagePayment, wantErr: engine.ErrNotEnoughMana,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			id, choices := tc.setup(t, g)

			err := g.CastSpell(0, id, choices)
			ce, ok := errors.AsType[*spellcast.Error](err)
			if !ok {
				t.Fatalf("CastSpell(%s) = %v, want a *spellcast.Error", g.Name(id), err)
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

	err := g.CastSpell(0, id, engine.CastChoices{X: 3, Targets: oneEach(model.TargetPlayer(0))})
	if !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(Stroke of Genius from the graveyard, X=3) = %v, want %v", err, engine.ErrNoPermission)
	}
	if errors.Is(err, engine.ErrNoPermissionToPlay) {
		t.Errorf("CastSpell(Stroke of Genius from the graveyard, X=3) = %v, want not %v, which is for playing a land", err, engine.ErrNoPermissionToPlay)
	}
}

// Whether a permission allows a card's mana value is part of whether it allows the card (601.3), the first stage of casting it:
// a card over its limit can't be begun at a time the player couldn't cast it either, and the refusal says the permission, not the timing.
func TestRule601_3_PermissionManaValueBeforeTiming(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
	engine.PutInGraveyard(g, 0, "Bonecrusher Giant") // mana value 3; Stomp, its Adventure, is an instant, which Lurrus doesn't allow
	mustPassUntil(t, g, 1, model.StepBeginningOfCombat)
	priorityToPlayer0(t, g)

	err := engine.CanBegin(g, 0, g.Graveyard(0)[0])
	ce, ok := errors.AsType[*spellcast.Error](err)
	if !ok {
		t.Fatalf("CanBegin(Bonecrusher Giant) = %v, want a *spellcast.Error", err)
	}
	if ce.Stage != spellcast.StagePermission || !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CanBegin(Bonecrusher Giant) = %v at stage %v, want %v at stage %v", err, ce.Stage, engine.ErrNoPermission, spellcast.StagePermission)
	}
}

// A player may begin to cast a spell with X only if some value of X gets around every prohibition (601.3a). When none does, the refusal names
// each rule that alone leaves no value of X, if there is one; otherwise the rules that together leave none, without one the others already cover.
func TestRule601_3a_RefusalToBeginNamesTheProhibitionsThatLeaveNoX(t *testing.T) {
	t.Parallel()

	const (
		lavinia  = "Each opponent can't cast noncreature spells with mana value greater than the number of lands that player controls."
		winnower = "Your opponents can't cast spells with even mana values."
		teegX    = "Noncreature spells with {X} in their mana costs can't be cast."
		ban      = "Spells with mana value 4 or greater can't be cast."
	)
	// Each puts a permanent onto the battlefield under player 1's control. Test Ban, which the catalog doesn't hold, forbids what
	// Gaddock Teeg's first ability does, without his second.
	put := func(name string) func(g *engine.Game) {
		return func(g *engine.Game) { engine.PutOntoBattlefield(g, 1, name) }
	}
	putTestBan := func(g *engine.Game) {
		engine.PutCardOntoBattlefield(g, 1, model.Permanent(model.CopiableValues{
			Name: "Test Ban", Types: model.NewTypeSet(model.CardTypeArtifact),
			Abilities: []model.Ability{
				model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
					Spells:    model.AnySpell,
					ManaValue: model.Always(model.AtLeast(4)),
					Text:      ban,
				}}}}},
			},
		}))
	}
	lav, win, teeg := put("Lavinia, Azorius Renegade"), put("Void Winnower"), put("Gaddock Teeg")
	tests := []struct {
		name    string
		rules   []func(g *engine.Game) // the permanents player 1 controls, in the order they enter
		islands int                    // the lands player 0 controls
		want    []string               // source, text, source, text...
	}{
		{
			// X Sorcery's mana value is 2 + X. With 1 land, Lavinia forbids mana value 2 or more: every X.
			// Void Winnower forbids even mana values, X = 0, 2, 4...: Lavinia already forbids those.
			name: "one_rule_leaves_no_x", rules: []func(*engine.Game){lav, win}, islands: 1,
			want: []string{"Lavinia, Azorius Renegade", lavinia},
		},
		{
			// With 2 lands, Lavinia forbids mana value 3 or more, X >= 1, and leaves X = 0: mana value 2, which Void Winnower forbids.
			// Void Winnower leaves X = 1, 3...: neither leaves no X alone.
			name: "two_rules_leave_no_x_together", rules: []func(*engine.Game){lav, win}, islands: 2,
			want: []string{"Lavinia, Azorius Renegade", lavinia, "Void Winnower", winnower},
		},
		{
			// As above; Test Ban forbids mana value 4 or more, X >= 2, which Lavinia already forbids: Lavinia and Void Winnower leave no X without it.
			name: "a_third_rule_the_others_cover", rules: []func(*engine.Game){lav, win, putTestBan}, islands: 2,
			want: []string{"Lavinia, Azorius Renegade", lavinia, "Void Winnower", winnower},
		},
		{
			// With 1 land, Lavinia forbids every X, and so does Gaddock Teeg's {X} ability; his mana value 4 ability forbids X >= 2 only.
			name: "two_rules_each_leave_no_x", rules: []func(*engine.Game){lav, teeg}, islands: 1,
			want: []string{"Lavinia, Azorius Renegade", lavinia, "Gaddock Teeg", teegX},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			for _, put := range tc.rules {
				put(g)
			}
			for range tc.islands {
				engine.PutOntoBattlefield(g, 0, "Island")
			}
			id := engine.PutCardInHand(g, 0, xSorcery())

			err := engine.CanBegin(g, 0, id)
			ce, ok := errors.AsType[*spellcast.Error](err)
			if !ok {
				t.Fatalf("CanBegin(X Sorcery) = %v, want a *spellcast.Error", err)
			}
			if ce.Stage != spellcast.StageProhibition {
				t.Errorf("CanBegin(X Sorcery) stage = %v, want %v", ce.Stage, spellcast.StageProhibition)
			}
			var got []string
			if pe, ok := errors.AsType[*spellcast.ProhibitedError](err); ok {
				for _, r := range pe.By {
					got = append(got, g.Name(r.Source), r.Text)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("CanBegin(X Sorcery) prohibited by %q, want %q", got, tc.want)
			}
		})
	}
}

// When X must be 0, as for a spell cast for an alternative cost without X (107.3b), a permission with a mana-value limit reads the spell's
// mana value with X = 0, whatever value the player names: over the limit, no permission allows the spell, which is the first stage (601.3),
// before the timing and the illegal value of X; within it, the value named is refused at the cost stage.
func TestRule107_3b_XIsZeroForAPermissionManaValueLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		green     int  // the {G} in the card's mana cost, besides its {X}
		onASpell  bool // Opt is on the stack: a creature spell can't be cast then (117.1a)
		wantStage spellcast.Stage
		wantErr   error
	}{
		{
			// {X}{G}{G}{G} with X = 0 has mana value 3, over Lurrus's 2 or less: refused at the permission, before the timing Opt fails.
			name: "over_the_limit", green: 3, onASpell: true,
			wantStage: spellcast.StagePermission, wantErr: engine.ErrNoPermission,
		},
		{
			// {X}{G}{G} with X = 0 has mana value 2: Lurrus allows it, in a main phase on an empty stack, and X = 2 is then illegal.
			name: "within_the_limit", green: 2,
			wantStage: spellcast.StageCost, wantErr: engine.ErrIllegalX,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
			engine.PutIntoGraveyard(g, engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
				Name: "X Bear", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: tc.green}, X: 1},
				Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 2,
				AlternativeCosts: []model.AlternativeCost{model.WithoutPayingManaCost()},
			})))
			if tc.onASpell {
				mustCastWithManaInPool(t, g, 0, "Opt", model.ColorBlue)
			}
			id := g.Graveyard(0)[0]

			err := g.CastSpell(0, id, engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}, X: 2})
			ce, ok := errors.AsType[*spellcast.Error](err)
			if !ok {
				t.Fatalf("CastSpell(X Bear without paying its mana cost, X=2) = %v, want a *spellcast.Error", err)
			}
			if ce.Stage != tc.wantStage || !errors.Is(err, tc.wantErr) {
				t.Errorf("CastSpell(X Bear without paying its mana cost, X=2) = %v at stage %v, want %v at stage %v", err, ce.Stage, tc.wantErr, tc.wantStage)
			}
		})
	}
}

// TestTheRefusalToBeginIsTheOneOfTheStageFurthestAlong checks which refusal a card gets that can be cast neither as itself nor as its Adventure, which no rule says (#61):
// the one of whichever came furthest through the stages of casting it, and the card's own when neither came further.
func TestTheRefusalToBeginIsTheOneOfTheStageFurthestAlong(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		own   []string // the permanents player 0 controls
		rules []string // the permanents player 1 controls
		want  []string // those whose rule prohibits it
	}{
		{
			// With Opt on the stack, Bonecrusher Giant is refused for the timing (117.1a), and Stomp, an instant, for its even mana value: the prohibition comes after the timing.
			name: "the_adventure_came_further", rules: []string{"Void Winnower"}, want: []string{"Void Winnower"},
		},
		{
			// With Vedalken Orrery, both are refused for a prohibition: Rule of Law's, and for Stomp Lavinia's too, as player 0 controls no land.
			name: "neither_came_further", own: []string{"Vedalken Orrery"}, rules: []string{"Rule of Law", "Lavinia, Azorius Renegade"}, want: []string{"Rule of Law"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			mustCastWithManaInPool(t, g, 0, "Opt", model.ColorBlue)
			for _, name := range tc.rules {
				engine.PutOntoBattlefield(g, 1, name)
			}
			for _, name := range tc.own {
				engine.PutOntoBattlefield(g, 0, name)
			}

			err := engine.CanBegin(g, 0, engine.PutInHand(g, 0, "Bonecrusher Giant")[0])
			pe, ok := errors.AsType[*spellcast.ProhibitedError](err)
			if !ok {
				t.Fatalf("CanBegin(Bonecrusher Giant) = %v, want a *spellcast.ProhibitedError", err)
			}
			var got []string
			for _, r := range pe.By {
				got = append(got, g.Name(r.Source))
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("CanBegin(Bonecrusher Giant) prohibited by %q, want %q", got, tc.want)
			}
		})
	}
}

// TestRule305_9_ALandCantBeBegunToBeCast checks 305.9: Dryad Arbor in hand, both a land and a creature, which a permission covers as any card there,
// is refused for being a land: it can be played only as one.
func TestRule305_9_ALandCantBeBegunToBeCast(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	if err := engine.CanBegin(g, 0, engine.PutInHand(g, 0, "Dryad Arbor")[0]); !errors.Is(err, engine.ErrCantCastLand) {
		t.Errorf("CanBegin(Dryad Arbor) = %v, want %v", err, engine.ErrCantCastLand)
	}
}

// TestRule601_2b_AnIllegalXIsRefusedBeforeTheTargets checks 601.2b-c, 107.1b, 107.3b: the value of X is announced before the targets are chosen, so Stroke of Genius
// cast with an illegal one and without its target is refused for X: a negative one, or one above 0 for a cast through Omniscience, without paying its mana cost.
func TestRule601_2b_AnIllegalXIsRefusedBeforeTheTargets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		choices engine.CastChoices
	}{
		{name: "negative", choices: engine.CastChoices{X: -1}},
		{name: "above_0_without_paying_the_mana_cost", choices: engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}, X: 2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Omniscience")
			if err := g.CastSpell(0, engine.PutInHand(g, 0, "Stroke of Genius")[0], tc.choices); !errors.Is(err, engine.ErrIllegalX) {
				t.Errorf("CastSpell(Stroke of Genius, X=%d, no target) = %v, want %v", tc.choices.X, err, engine.ErrIllegalX)
			}
		})
	}
}
