package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRestlessAnchorageIsAWhiteAndBlueBirdUntilEndOfTurn checks "Until end of turn, this land becomes a 2/3 white and blue Bird creature with flying. It's still a land.".
func TestRestlessAnchorageIsAWhiteAndBlueBirdUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Island", "Island", "Plains", "Restless Anchorage")...))
	anchorage := mustPermanentNamed(t, g, 0, "Restless Anchorage").ID

	mustActivateAndResolve(t, g, "Restless Anchorage", restlessAbility)

	o := mustObject(t, g, anchorage)
	if o.Colors != model.NewColors(model.ColorWhite, model.ColorBlue) || o.Types != model.NewTypeSet(model.CardTypeLand, model.CardTypeCreature) || !o.Subtypes.Has("Bird") ||
		o.Power != 2 || o.Toughness != 3 || !o.Keywords.Has(model.KeywordFlying) {
		t.Errorf("Restless Anchorage activated: colors %v, types %v, subtypes %v, %d/%d, keywords %v; want a white and blue Bird land creature 2/3 with flying",
			o.Colors, o.Types, o.Subtypes, o.Power, o.Toughness, o.Keywords)
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	if o := mustObject(t, g, anchorage); o.Colors != 0 || o.Types != model.NewTypeSet(model.CardTypeLand) {
		t.Errorf("Restless Anchorage once the turn has ended: colors %v, types %v, want a colorless land", o.Colors, o.Types)
	}
}

// TestRestlessAnchoragesMapHasACreatureExploreAsASorcery checks "Whenever this land attacks, create a Map token.", whose "Target creature you control explores.
// Activate only as a sorcery." (111.10s) is refused during combat and on an opponent's creature and, in the main phase after it, puts the land on top of the library into its controller's hand.
func TestRestlessAnchoragesMapHasACreatureExploreAsASorcery(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Island", "Island", "Plains", "Plains", "Restless Anchorage"), opponents("Hill Giant")...)...))
	anchorage := mustPermanentNamed(t, g, 0, "Restless Anchorage").ID

	mustActivateAndResolve(t, g, "Restless Anchorage", restlessAbility)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: anchorage, Defender: 1})
	mustResolveStack(t, g)

	explore := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(anchorage)}}}
	assertCantActivate(t, g, "Map Token", 0, explore)
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID
	assertCantActivate(t, g, "Map Token", 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(giant)}}})
	mustActivate(t, g, "Map Token", 0, explore)
	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Island"}) || permanentsCount(g, "Map Token") != 0 {
		t.Errorf("Hand(0) = %q with %d Map Tokens, want the Island explored and the Map sacrificed", got, permanentsCount(g, "Map Token"))
	}
}
