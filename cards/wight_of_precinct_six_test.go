package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWightOfPrecinctSixGrowsWithTheCreatureCardsInOpponentsGraveyards checks "This creature gets +1/+1 for each creature card in your opponents' graveyards.": the creature
// cards of both opponents, not its controller's own, nor another card. Stonespeaker Crystal then exiles one opponent's graveyard.
func TestWightOfPrecinctSixGrowsWithTheCreatureCardsInOpponentsGraveyards(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Swamp"), Graveyard: []string{"Hill Giant"}},
			{Life: 20, Graveyard: []string{"Grizzly Bears", "Island", "Soulless One"}},
			{Life: 20, Graveyard: []string{"Nightmare"}},
		},
		Battlefield: []engine.Permanent{{Card: "Wight of Precinct Six"}, {Card: "Stonespeaker Crystal"}, {Card: "Forest"}, {Card: "Forest"}},
	})
	wight := mustPermanentNamed(t, g, 0, "Wight of Precinct Six")
	if wight.Power != 4 || wight.Toughness != 4 {
		t.Errorf("Wight of Precinct Six is %d/%d, want 4/4: three creature cards in the opponents' graveyards", wight.Power, wight.Toughness)
	}

	crystal := mustPermanentNamed(t, g, 0, "Stonespeaker Crystal")
	if err := g.ActivateAbility(0, crystal.ID, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Stonespeaker Crystal, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustObject(t, g, wight.ID).Power; got != 2 {
		t.Errorf("Wight of Precinct Six's power = %d once an opponent's graveyard is exiled, want 2", got)
	}
}

// TestWightOfPrecinctSixCountsNoTokenInAGraveyard checks 111.7, 704.5d: an opponent's creature token that has died is in their graveyard until state-based actions remove it,
// and is no card: a probe that destroys it and reads Wight of Precinct Six before then finds its power 1, its printed one, which its controller gains as life.
func TestWightOfPrecinctSixCountsNoTokenInAGraveyard(t *testing.T) {
	t.Parallel()

	probe := model.Sorcery(model.CopiableValues{
		Name: "Probe", Types: model.NewTypeSet(model.CardTypeSorcery),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			wight := ctx.Permanents(model.ObjectFilter{Nontoken: true})
			ctx.Destroy(ctx.Permanents(model.ObjectFilter{Token: true})...)
			for _, id := range wight {
				ctx.GainLife(ctx.Object(id).Power, ctx.You())
			}
		})}},
		Oracle: "Destroy all tokens. You gain life equal to Wight of Precinct Six's power.",
	})
	g := mustGameWith(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Swamp"), Hand: []string{"Probe"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Wight of Precinct Six"}, {Card: "Severed Legion", Owner: 1, EnteredUnder: 1, Token: true}},
	}, probe)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Probe) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 21 {
		t.Errorf("player 0's life = %d, want 21", got)
	}
}
