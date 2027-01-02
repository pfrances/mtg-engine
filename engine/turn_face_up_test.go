package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// hillGiantMana is the mana that pays Hill Giant's {3}{R}.
func hillGiantMana() []model.Color {
	return []model.Color{model.ColorRed, model.ColorColorless, model.ColorColorless, model.ColorColorless}
}

// TestRule701_40b_AManifestedCreatureCardIsTurnedFaceUpByPayingItsManaCost checks that its controller may turn a manifested creature card face up any time they have
// priority, a special action that uses no stack, by paying its mana cost: the same permanent regains its characteristics, and they keep priority (701.40b, 116.2b, 708.8).
func TestRule701_40b_AManifestedCreatureCardIsTurnedFaceUpByPayingItsManaCost(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, manifestSpell())
	id := manifest(t, g, "Hill Giant")
	for _, c := range hillGiantMana() {
		engine.AddMana(g, 0, c)
	}

	if err := turnFaceUp(g, 0, id); err != nil {
		t.Fatalf("turnFaceUp(0, %d) returned unexpected error: %v", id, err)
	}

	got := mustObject(t, g, id)
	if got.FaceDown || got.Name != "Hill Giant" || got.Power != 3 || got.Toughness != 3 || len(g.Stack()) != 0 {
		t.Errorf("Object(%d) = %+v, Stack() = %v, want a face-up Hill Giant and an empty stack", id, got, g.Stack())
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", p, ok)
	}
}

// TestRule708_8_TurningAPermanentFaceUpTriggersNoEntersAbility checks that a permanent turned face up doesn't enter the battlefield (708.8).
func TestRule708_8_TurningAPermanentFaceUpTriggersNoEntersAbility(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, manifestSpell())
	id := manifest(t, g, "Wall of Omens")
	engine.AddMana(g, 0, model.ColorWhite)
	engine.AddMana(g, 0, model.ColorColorless)
	hand := len(g.Hand(0))

	if err := turnFaceUp(g, 0, id); err != nil {
		t.Fatalf("turnFaceUp(0, %d) returned unexpected error: %v", id, err)
	}
	passAll(t, g)

	if got := len(g.Hand(0)); got != hand || len(g.Stack()) != 0 {
		t.Errorf("len(Hand(0)) = %d, Stack() = %v, want %d and nothing triggered", got, g.Stack(), hand)
	}
}

// TestRule613_7f_APermanentTurnedFaceUpReceivesANewTimestamp checks that the static abilities of a permanent turned face up apply after those of the permanents
// that entered while it was face down (613.7f, 613.7a).
func TestRule613_7f_APermanentTurnedFaceUpReceivesANewTimestamp(t *testing.T) {
	t.Parallel()

	sizing := func(n int) []model.Ability {
		return []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
			Mods:    []model.Mod{model.SetPT{PT: model.Fixed(model.PT{Power: n, Toughness: n})}},
		}}}
	}
	early := model.Permanent(model.CopiableValues{Name: "Test Early Sizer", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Abilities: sizing(5)})
	late := model.Permanent(model.CopiableValues{Name: "Test Late Sizer", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: sizing(7)})
	g := newPlayerGame(t, 0, nil, manifestSpell(), early)
	id := manifest(t, g, "Test Early Sizer")
	engine.PutCardOntoBattlefield(g, 0, late)

	if err := turnFaceUp(g, 0, id); err != nil {
		t.Fatalf("turnFaceUp(0, %d) returned unexpected error: %v", id, err)
	}

	if got := mustObject(t, g, id); got.Power != 5 {
		t.Errorf("Object(%d).Power = %d, want 5, that of its own static ability", id, got.Power)
	}
}

// TestRule701_40b_WhatCantBeTurnedFaceUp checks that nothing but a manifested creature card with a mana cost is turned face up this way, by its controller,
// with priority and the mana (701.40b, 116.2b).
func TestRule701_40b_WhatCantBeTurnedFaceUp(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		card   string
		player model.PlayerID
		mana   []model.Color
		want   error
	}{
		"noncreature_card":                {card: "Rest in Peace", mana: []model.Color{model.ColorWhite, model.ColorColorless}, want: engine.ErrNoTurnFaceUp},
		"creature_card_without_mana_cost": {card: "Test Arbor", want: engine.ErrNoTurnFaceUp},
		"another_players_permanent":       {card: "Hill Giant", player: 1, want: engine.ErrNoPriority},
		"without_the_mana":                {card: "Hill Giant", want: engine.ErrNotEnoughMana},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			arbor := model.Permanent(model.CopiableValues{Name: "Test Arbor", Types: model.NewTypeSet(model.CardTypeLand, model.CardTypeCreature), Power: 1, Toughness: 1})
			g := newPlayerGame(t, 0, nil, manifestSpell(), arbor)
			id := manifest(t, g, test.card)
			for _, c := range test.mana {
				engine.AddMana(g, test.player, c)
			}

			err := turnFaceUp(g, test.player, id)

			if !errors.Is(err, test.want) || !mustObject(t, g, id).FaceDown {
				t.Errorf("turnFaceUp(%d, %d) error = %v, want %v and a permanent still face down", test.player, id, err, test.want)
			}
		})
	}
}

// TestRule701_40b_OnlyItsControllerTurnsAManifestedPermanentFaceUp checks that a player with priority turns no other player's manifested permanent face up,
// and nothing that is face up (701.40b).
func TestRule701_40b_OnlyItsControllerTurnsAManifestedPermanentFaceUp(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, manifestSpell())
	id := manifest(t, g, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	if err := turnFaceUp(g, 0, bears); !errors.Is(err, engine.ErrNoTurnFaceUp) {
		t.Errorf("turnFaceUp(0, %d) error = %v, want %v", bears, err, engine.ErrNoTurnFaceUp)
	}
	mustPassToPlayer(t, g, 1)
	for _, c := range hillGiantMana() {
		engine.AddMana(g, 1, c)
	}
	if err := turnFaceUp(g, 1, id); !errors.Is(err, engine.ErrNoTurnFaceUp) {
		t.Errorf("turnFaceUp(1, %d) error = %v, want %v", id, err, engine.ErrNoTurnFaceUp)
	}
}

// TestRule117_3c_APlayerWhoTurnsAPermanentFaceUpRetainsPriority checks that a player who takes the special action keeps priority, and that the passes made before it count
// no longer (117.3c, 117.4).
func TestRule117_3c_APlayerWhoTurnsAPermanentFaceUpRetainsPriority(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, manifestSpell())
	engine.PutOnTopOfLibrary(g, 1, "Hill Giant")
	mustPassToPlayer(t, g, 1)
	mustCastWith(t, g, 1, "Test Manifest", engine.CastChoices{})
	passAll(t, g)
	id := g.Permanents(1)[0]
	mustPassToPlayer(t, g, 1)
	for _, c := range hillGiantMana() {
		engine.AddMana(g, 1, c)
	}
	step := g.Step()

	if err := turnFaceUp(g, 1, id); err != nil {
		t.Fatalf("turnFaceUp(1, %d) returned unexpected error: %v", id, err)
	}
	for range g.PlayerCount() - 1 {
		mustPass(t, g, g.WaitsOn().Player)
	}

	if who, ok := engine.PriorityPlayer(g); !ok || who != 0 || g.Step() != step {
		t.Errorf("PriorityPlayer() = %d, %t in step %v, want player 0 with priority still in step %v", who, ok, g.Step(), step)
	}
}

// TestRule702_26b_APhasedOutManifestedPermanentIsNotTurnedFaceUp checks that a phased-out permanent, treated as though it doesn't exist, can't be turned face up
// (702.26b, 701.40b).
func TestRule702_26b_APhasedOutManifestedPermanentIsNotTurnedFaceUp(t *testing.T) {
	t.Parallel()

	var id model.ObjectID
	away := instant("Test Away", model.Do(func(ctx model.Ctx) { ctx.PhaseOut(id) }))
	g := newPlayerGame(t, 0, nil, manifestSpell(), away)
	id = manifest(t, g, "Hill Giant")
	mustCastWith(t, g, 0, "Test Away", engine.CastChoices{})
	passAll(t, g)
	for _, c := range hillGiantMana() {
		engine.AddMana(g, 0, c)
	}

	if err := turnFaceUp(g, 0, id); !errors.Is(err, engine.ErrNoTurnFaceUp) {
		t.Errorf("turnFaceUp(0, %d) error = %v, want %v", id, err, engine.ErrNoTurnFaceUp)
	}
}

// TestRule701_40b_TurningFaceUpIsListedAmongTheActions checks that [engine.Game.Actions] lists turning a manifested creature card face up, with its cost, and that
// performing it turns it up (116.2b, 701.40b).
func TestRule701_40b_TurningFaceUpIsListedAmongTheActions(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, manifestSpell())
	id := manifest(t, g, "Hill Giant")
	for _, c := range hillGiantMana() {
		engine.AddMana(g, 0, c)
	}

	actions := g.Actions(0)
	i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Kind == engine.ActionKindTurnFaceUp })
	if i < 0 || actions[i].Object != id || !actions[i].Payable || actions[i].Cost.Mana.Generic != 3 {
		t.Fatalf("Actions(0) = %+v, want turning %d face up for {3}{R}, payable", actions, id)
	}
	if err := g.Perform(0, actions[i]); err != nil {
		t.Fatalf("Perform() returned unexpected error: %v", err)
	}

	if mustObject(t, g, id).FaceDown {
		t.Errorf("Object(%d) is face down, want face up", id)
	}
}

// turnFaceUp has player p turn the permanent face up, as [engine.Game.Perform] does it.
func turnFaceUp(g *engine.Game, p model.PlayerID, id model.ObjectID) error {
	return g.Perform(p, engine.Action{Kind: engine.ActionKindTurnFaceUp, Object: id})
}
