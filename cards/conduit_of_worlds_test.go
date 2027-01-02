package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const conduit = "Conduit of Worlds"

// TestConduitOfWorldsPlaysLandsFromYourGraveyard checks "You may play lands from your graveyard.".
func TestConduitOfWorldsPlaysLandsFromYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed(conduit)...)
	s.Players[0].Graveyard = []string{"Forest"}
	g := mustGameAt(t, s)

	if _, err := g.PlayLand(0, g.Graveyard(0)[0]); err != nil {
		t.Errorf("PlayLand(0, Forest in the graveyard) returned unexpected error: %v", err)
	}
}

// TestConduitOfWorldsCastsAPermanentCardFromYourGraveyardAsYourOnlySpell checks "{T}: Choose target nonland permanent card in your graveyard. If you haven't cast a
// spell this turn, you may cast that card. If you do, you can't cast additional spells this turn. Activate only as a sorcery.": the card is cast as the ability
// resolves, its cost paid (608.2g).
func TestConduitOfWorldsCastsAPermanentCardFromYourGraveyardAsYourOnlySpell(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Night's Whisper"}, slices.Concat(permanentsNamed(conduit), lands("Forest", 2), lands("Swamp", 2))...)
	s.Players[0].Graveyard = []string{"Grizzly Bears"}
	g := mustGameAt(t, s)
	mustActivateAndResolve(t, g, conduit, 1, model.TargetObject(g.Graveyard(0)[0]))
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if tapped := slices.DeleteFunc(g.Permanents(0), func(id model.ObjectID) bool { return !mustObject(t, g, id).Tapped }); len(tapped) != 3 {
		t.Errorf("tapped permanents = %q, want the Conduit and two lands, which paid for Grizzly Bears", names(g, tapped))
	}
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Errorf("CastSpell(0, Night's Whisper) succeeded, want no additional spell this turn")
	}
}

// TestConduitOfWorldsCastsNothingAfterASpell checks "If you haven't cast a spell this turn".
func TestConduitOfWorldsCastsNothingAfterASpell(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Night's Whisper"}, slices.Concat(permanentsNamed(conduit), lands("Forest", 2), lands("Swamp", 2))...)
	s.Players[0].Graveyard = []string{"Grizzly Bears"}
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)
	mustActivateAndResolve(t, g, conduit, 1, model.TargetObject(g.Graveyard(0)[0]))

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Graveyard(0) = %q, want Grizzly Bears still there", got)
	}
}

// TestConduitOfWorldsLeavesYouYourSpellsIfYouDontCastTheCard checks "If you do": a card you can't pay for isn't cast, so you may still cast spells.
func TestConduitOfWorldsLeavesYouYourSpellsIfYouDontCastTheCard(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Night's Whisper"}, slices.Concat(permanentsNamed(conduit), lands("Swamp", 2))...)
	s.Players[0].Graveyard = []string{"Grizzly Bears"}
	g := mustGameAt(t, s)
	mustActivateAndResolve(t, g, conduit, 1, model.TargetObject(g.Graveyard(0)[0]))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Errorf("CastSpell(0, Night's Whisper) returned unexpected error: %v", err)
	}
}

// TestConduitOfWorldsTargetsOnlyANonlandPermanentCardOfYourGraveyard checks "target nonland permanent card in your graveyard" and "Activate only as a sorcery".
func TestConduitOfWorldsTargetsOnlyANonlandPermanentCardOfYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, slices.Concat(permanentsNamed(conduit), lands("Forest", 2))...)
	s.Players[0].Graveyard = []string{"Forest", "Night's Whisper", "Grizzly Bears"}
	s.Players[1].Graveyard = []string{"Grizzly Bears"}
	g := mustGameAt(t, s)

	for _, id := range []model.ObjectID{g.Graveyard(0)[0], g.Graveyard(0)[1], g.Graveyard(1)[0]} {
		assertCantActivate(t, g, conduit, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(id)}}})
	}
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	assertCantActivate(t, g, conduit, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Graveyard(0)[2])}}})
}
