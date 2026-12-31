package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSoullessOneCountsTheZombiesOfTheBattlefieldAndOfAllGraveyards checks "Soulless One's power and toughness are each equal to the number of Zombies on the battlefield plus
// the number of Zombie cards in all graveyards." (604.3): itself, the opponent's Severed Legion on the battlefield, and the Zombie cards of both graveyards, a Soulless One among
// them, which has that power there too. Stonespeaker Crystal then exiles the opponent's graveyard.
func TestSoullessOneCountsTheZombiesOfTheBattlefieldAndOfAllGraveyards(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Swamp"), Graveyard: []string{"Severed Legion", "Island"}},
			{Life: 20, Graveyard: []string{"Soulless One", "Severed Legion"}},
		},
		Battlefield: []engine.Permanent{
			{Card: "Soulless One"}, {Card: "Stonespeaker Crystal"}, {Card: "Forest"}, {Card: "Forest"},
			{Card: "Severed Legion", Owner: 1, EnteredUnder: 1},
		},
	})
	one := mustPermanentNamed(t, g, 0, "Soulless One")
	if one.Power != 5 || one.Toughness != 5 {
		t.Errorf("Soulless One is %d/%d, want 5/5: two Zombies on the battlefield and three Zombie cards", one.Power, one.Toughness)
	}
	if got := mustObject(t, g, g.Graveyard(1)[0]); got.Power != 5 {
		t.Errorf("the %s in the graveyard has power %d, want 5", got.Name, got.Power)
	}

	crystal := mustPermanentNamed(t, g, 0, "Stonespeaker Crystal")
	if err := g.ActivateAbility(0, crystal.ID, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Stonespeaker Crystal, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustObject(t, g, one.ID).Power; got != 3 {
		t.Errorf("Soulless One's power = %d once the opponent's graveyard is exiled, want 3", got)
	}
}

// TestSoullessOneCountsNoTokenInAGraveyard checks 111.7, 704.5d: a Zombie token that has died is in a graveyard until state-based actions remove it, and is no card: a
// probe that destroys it and reads Soulless One before then finds its power 1, its own, which its controller gains as life.
func TestSoullessOneCountsNoTokenInAGraveyard(t *testing.T) {
	t.Parallel()

	probe := model.Sorcery(model.CopiableValues{
		Name: "Probe", Types: model.NewTypeSet(model.CardTypeSorcery),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			tokens := ctx.Permanents(model.ObjectFilter{Token: true})
			one := ctx.Permanents(model.ObjectFilter{Nontoken: true, Subtypes: model.ListOf("Zombie")})
			ctx.Destroy(tokens...)
			for _, id := range one {
				ctx.GainLife(ctx.Object(id).Power, ctx.You())
			}
		})}},
		Oracle: "Destroy all tokens. You gain life equal to Soulless One's power.",
	})
	g := mustGameWith(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Swamp"), Hand: []string{"Probe"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Soulless One"}, {Card: "Severed Legion", Token: true}},
	}, probe)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Probe) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 21 {
		t.Errorf("player 0's life = %d, want 21", got)
	}
}
