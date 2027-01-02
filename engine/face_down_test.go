package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule305_1_APermanentIsNotPlayedAsALand checks that an instruction to play a card plays no land that is on the battlefield already: only a card is played (305.1).
func TestRule305_1_APermanentIsNotPlayedAsALand(t *testing.T) {
	t.Parallel()

	replay := instant("Test Replay", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) { ctx.MayPlayWithoutPaying(ids[0]) }))
	g := newPlayerGame(t, 0, nil, replay)
	forest := engine.PutOntoBattlefield(g, 0, "Forest")

	mustCastWith(t, g, 0, "Test Replay", engine.CastChoices{Targets: oneEach(model.TargetObject(forest))})
	passAll(g)

	if got := g.Permanents(0); !slices.Equal(got, []model.ObjectID{forest}) {
		t.Errorf("Permanents(0) = %v, want the same Forest, %d", got, forest)
	}
	if _, err := g.PlayLand(0, engine.PutInHand(g, 0, "Island")[0]); err != nil {
		t.Errorf("PlayLand(0, Island) returned unexpected error: %v", err)
	}
}

// TestRule406_3_ACardPutElsewhereThanExileIsNotFaceDown checks that a card an instruction exiles face down has its characteristics if an effect puts it
// into another zone instead: only a card in exile is face down (406.3).
func TestRule406_3_ACardPutElsewhereThanExileIsNotFaceDown(t *testing.T) {
	t.Parallel()

	detour := model.Permanent(model.CopiableValues{
		Name: "Test Detour", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text:    "If a card would be exiled, put it into its owner's hand instead.",
				Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneExile },
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneHand
					return m
				},
			}}}}},
		},
	})
	hide := instant("Test Hide", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) { ctx.ExileFaceDown(ids...) }))
	g := newPlayerGame(t, 0, nil, hide)
	engine.PutCardOntoBattlefield(g, 0, detour)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	mustCastWith(t, g, 0, "Test Hide", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})
	passAll(g)

	if got := names(g, g.Hand(0)); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Hand(0) = %q, want the Grizzly Bears", got)
	}
}

// TestRule406_3a_AFaceDownCardIsNotCastByAnotherPermission checks 406.3a: a card exiled face down has no characteristics, so a permission to cast spells
// from exile, which the effect that hid it didn't give as an instruction to play it, casts no face of it.
func TestRule406_3a_AFaceDownCardIsNotCastByAnotherPermission(t *testing.T) {
	t.Parallel()

	var hidden []model.ObjectID
	stow := instant("Test Stow", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) {
		hidden = model.Became(ctx.ExileFaceDown(ids...))
		ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{
			{Scope: model.TheseObjects(hidden), Mod: model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell}},
		}})
	}))
	g := newPlayerGame(t, 0, nil, stow)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Test Stow", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})
	passAll(g)

	if err := g.CastSpell(0, hidden[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(0, the hidden card) returned no error, want one")
	}
}

// TestRule406_3b_AFaceDownCardIsPlayedOnlyByWhoMayLookAtIt checks 406.3b and 601.3f: a player permitted to cast spells and play lands from among cards in exile
// face down does neither with one they may not look at, even one they saw revealed before it was exiled.
func TestRule406_3b_AFaceDownCardIsPlayedOnlyByWhoMayLookAtIt(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		see   func(model.Ctx, ...model.ObjectID)
		looks bool
	}{
		"looked_at":       {see: model.Ctx.Look, looks: true},
		"never_seen":      {see: func(model.Ctx, ...model.ObjectID) {}},
		"revealed_before": {see: model.Ctx.Reveal},
	} {
		for _, top := range []string{"Hill Giant", "Mountain"} {
			t.Run(top+"_"+name, func(t *testing.T) {
				t.Parallel()

				g, card := mustStartHidden(t, top, tc.see)

				actions := g.Actions(0)
				offered := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Object == card })
				if tc.looks {
					if offered < 0 {
						t.Fatalf("Actions(0) offers no way to play the %s player 0 looked at", top)
					}
					if err := g.Perform(0, actions[offered]); err != nil {
						t.Errorf("playing the %s player 0 looked at returned unexpected error: %v", top, err)
					}
					return
				}
				if offered >= 0 {
					t.Errorf("Actions(0) offers %+v, want nothing with a card they may not look at", actions[offered])
				}
				if err := g.CastSpell(0, card, engine.CastChoices{}); !errors.Is(err, engine.ErrNoPermission) {
					t.Errorf("CastSpell(0, the %s) = %v, want %v", top, err, engine.ErrNoPermission)
				}
				if _, err := g.PlayLand(0, card); !errors.Is(err, engine.ErrNoPermissionToPlay) {
					t.Errorf("PlayLand(0, the %s) = %v, want %v", top, err, engine.ErrNoPermissionToPlay)
				}
			})
		}
	}
}

// TestRule406_3a_ACardCastFromFaceDownIsCastWithItsOwnText checks 406.3a: turned face up to be cast, Thrill of Possibility still asks for the card it has its
// caster discard, which a player with an empty hand has not.
func TestRule406_3a_ACardCastFromFaceDownIsCastWithItsOwnText(t *testing.T) {
	t.Parallel()

	g, card := mustStartHidden(t, "Thrill of Possibility", model.Ctx.Look)

	if err := g.CastSpell(0, card, engine.CastChoices{}); err == nil {
		t.Error("CastSpell(0, the exiled Thrill of Possibility) returned no error, want the discard to be unpayable")
	}
}

// mustStartHidden has player 0 cast an instant that has them see the top card of their library as given, exiles it face down and permits them to play it
// without paying its mana cost, with the permanents on their battlefield. It returns the game and the exiled card.
func mustStartHidden(t *testing.T, top string, see func(model.Ctx, ...model.ObjectID), permanents ...*model.OracleCard) (*engine.Game, model.ObjectID) {
	t.Helper()

	var hidden []model.ObjectID
	hide := instant("Test Hide Top", model.Do(func(ctx model.Ctx) {
		tops := ctx.UnseenTopCards(ctx.You(), 1)
		see(ctx, tops...)
		hidden = model.Became(ctx.ExileFaceDown(tops...))
		ctx.Create(model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{
			{Scope: model.TheseObjects(hidden), Mod: model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost()}},
			{Scope: model.TheseObjects(hidden), Mod: model.LandPermission{From: model.ZoneExile, Lands: model.AnyCard}},
		}})
	}))
	var battlefield []engine.Permanent
	for _, card := range permanents {
		battlefield = append(battlefield, engine.Permanent{Card: card.Front().Name})
	}
	catalog := mustCatalog(t, append(permanents, hide)...)
	g := mustStartAt(t, engine.Config{Catalog: catalog}, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Battlefield: battlefield, Players: []engine.PlayerStart{
		{Life: 20, Hand: []string{"Test Hide Top"}, Library: engine.NewLibrary("Island", top)},
		{Life: 20},
	}})
	mustCast(t, g, 0, "Test Hide Top")
	passAll(g)
	return g, hidden[0]
}
