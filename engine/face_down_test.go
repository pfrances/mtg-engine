package engine_test

import (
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
	passAll(t, g)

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
	passAll(t, g)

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
	passAll(t, g)

	if err := g.CastSpell(0, hidden[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(0, the hidden card) returned no error, want one")
	}
}
