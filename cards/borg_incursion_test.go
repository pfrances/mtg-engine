package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestBorgIncursionCreatesTwoBorgsWhichGainProtectionWithTheOtherArtifactCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Borg Incursion", "Swords to Plowshares"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Command Subadjunct"}, {Card: "Grizzly Bears"}},
	})
	mustCastFromHandAndResolve(t, g)

	if got, want := len(g.Permanents(0)), 8; got != want {
		t.Fatalf("Permanents(0) = %q, want two Borg tokens more", names(g, g.Permanents(0)))
	}
	if got, want := targetNames(g, g.Hand(0)[0]), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("targets of Swords to Plowshares = %q, want %q: every artifact creature has protection from white", got, want)
	}
}
