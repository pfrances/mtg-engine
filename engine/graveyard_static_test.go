package engine_test

// Anger: "As long as this card is in your graveyard and you control a Mountain, creatures you control have haste." (113.6b)

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule113_6b_AStaticAbilityOfAGraveyardCardAffectsOtherObjectsFromThereAlone checks 113.6b: Anger gives no haste while it is on the battlefield,
// gives it as soon as it is put into the graveyard, and no longer once Rest in Peace has exiled it from there.
func TestRule113_6b_AStaticAbilityOfAGraveyardCardAffectsOtherObjectsFromThereAlone(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Mountain")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	anger := engine.PutOntoBattlefield(g, 0, "Anger")
	wantKeyword(t, g, bears, model.KeywordHaste, false, "Grizzly Bears, Anger on the battlefield")

	engine.PutIntoGraveyard(g, anger)
	wantKeyword(t, g, bears, model.KeywordHaste, true, "Grizzly Bears, Anger in the graveyard")

	mustCastWith(t, g, 0, "Rest in Peace", engine.CastChoices{}, model.ColorWhite, model.ColorColorless)
	resolveStack(t, g)
	wantKeyword(t, g, bears, model.KeywordHaste, false, "Grizzly Bears, Anger exiled")
}

// TestRule109_5_YouInAGraveyardCardsAbilityIsItsOwner checks 109.5, 108.4a: player 0 controls player 1's Anger, which, once in player 1's graveyard,
// gives haste to player 1's creatures and none to player 0's.
func TestRule109_5_YouInAGraveyardCardsAbilityIsItsOwner(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Mountain")
	engine.PutOntoBattlefield(g, 1, "Mountain")
	others := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	owners := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	engine.PutIntoGraveyard(g, engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Anger"))

	wantKeyword(t, g, owners, model.KeywordHaste, true, "the owner's Grizzly Bears")
	wantKeyword(t, g, others, model.KeywordHaste, false, "the former controller's Grizzly Bears")
}

// TestRule613_7a_AGraveyardCardsAbilityHasTheTimestampOfItsEntry checks 613.7a, 613.7d: Turn to Frog takes away the haste of an Anger that was in the graveyard
// before it resolved, and not that of one put there after it.
func TestRule613_7a_AGraveyardCardsAbilityHasTheTimestampOfItsEntry(t *testing.T) {
	t.Parallel()

	t.Run("in_graveyard_before_turn_to_frog", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Mountain")
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

		engine.PutInGraveyard(g, 0, "Anger")
		castTurnToFrog(t, g, bears)

		wantKeyword(t, g, bears, model.KeywordHaste, false, "Grizzly Bears, a Frog")
	})
	t.Run("in_graveyard_after_turn_to_frog", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Mountain")
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

		castTurnToFrog(t, g, bears)
		engine.PutInGraveyard(g, 0, "Anger")

		wantKeyword(t, g, bears, model.KeywordHaste, true, "Grizzly Bears, a Frog")
	})
}

// TestRule113_6_AGraveyardCardsBattlefieldTriggerStaysSilent checks 113.6: a card whose static ability functions in the graveyard and whose
// triggered ability functions on the battlefield doesn't trigger from the graveyard, and the check of the possible sources reports nothing.
func TestRule113_6_AGraveyardCardsBattlefieldTriggerStaysSilent(t *testing.T) {
	t.Parallel()

	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	triggered := 0
	card := model.Permanent(model.CopiableValues{
		Name: "Test Incarnation", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.Static{Zones: model.NewZoneSet(model.ZoneGraveyard), Effect: model.Continuous{
				Objects: model.Matching{Filter: creature}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHaste)}},
			}},
			model.Whenever(model.Enters(model.A(creature)), model.Do(func(model.Ctx) { triggered++ })),
		},
	})
	g := newStockedGameFrom(t, engine.Config{Catalog: mustCatalog(t, card)})
	passAll(t, g)
	passAll(t, g)
	engine.PutInGraveyard(g, 0, "Test Incarnation")
	engine.PutOntoBattlefield(g, 0, "Forest")
	engine.PutOntoBattlefield(g, 0, "Forest")

	mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, model.ColorGreen, model.ColorColorless)
	resolveStack(t, g)

	if triggered != 0 {
		t.Errorf("the graveyard card's ability resolved %d times, want 0", triggered)
	}
}
