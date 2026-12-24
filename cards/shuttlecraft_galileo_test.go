package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestShuttlecraftGalileoGivesUpToSevenAttackingCreaturesFlying checks "6+ | Flying; Whenever Shuttlecraft Galileo attacks, up to seven target attacking creatures gain
// flying until end of turn": the Colossal Dreadmaw that stays home can't be targeted (508.1k).
func TestShuttlecraftGalileoGivesUpToSevenAttackingCreaturesFlying(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, allTargets{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Shuttlecraft Galileo", Counters: model.CountersOf(model.CounterKindCharge, 6)}, {Card: "Grizzly Bears"}, {Card: "Hill Giant"}, {Card: "Colossal Dreadmaw"},
		},
	})
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	creatures := g.Permanents(0)
	attacks := []engine.Attack{{Attacker: creatures[0], Defender: 1}, {Attacker: creatures[1], Defender: 1}, {Attacker: creatures[2], Defender: 1}}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
	}
	mustResolveStack(t, g)

	for i, want := range []bool{true, true, true, false} {
		card, _ := g.Object(creatures[i])
		if got := card.Keywords.Has(model.KeywordFlying); got != want {
			t.Errorf("%s has flying = %t, want %t", card.Name, got, want)
		}
	}
}

// TestShuttlecraftGalileoCreatesAnOfficerForALandEntering checks "Landfall — Whenever a land you control enters, create a 1/1 red Officer creature token.".
func TestShuttlecraftGalileoCreatesAnOfficerForALandEntering(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Plains"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Shuttlecraft Galileo"}},
	})
	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, Plains) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Permanents(0)), []string{"Shuttlecraft Galileo", "Plains", "Officer Token"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
}

func TestShuttlecraftGalileoIgnoresAnOpponentsLand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 4, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Plains"}}},
		Battlefield: []engine.Permanent{{Card: "Shuttlecraft Galileo"}},
	})
	if _, err := g.PlayLand(1, g.Hand(1)[0]); err != nil {
		t.Fatalf("PlayLand(1, Plains) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Permanents(0)), []string{"Shuttlecraft Galileo"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
}
