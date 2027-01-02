package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestALanderTokenPutsOneBasicLandOntoTheBattlefield checks the Lander token's "{2}, {T}, Sacrifice this token: Search your library for a basic land card,
// put it onto the battlefield tapped, then shuffle." (111.10u): of the two basic lands of the library, the one of Galactic Wayfarer's finds one.
func TestALanderTokenPutsOneBasicLandOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	forest := engine.Permanent{Card: "Forest"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Galactic Wayfarer"}, Library: engine.NewLibrary("Swamp", "Swamp")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{forest, forest, forest, forest, forest},
	})
	mustCastFromHandAndResolve(t, g)
	lander := g.Permanents(0)[len(g.Permanents(0))-1]

	if err := g.ActivateAbility(0, lander, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, %s, 0) returned unexpected error: %v", mustObject(t, g, lander).Name, err)
	}
	mustPass(t, g, 0)
	mustPass(t, g, 1)

	if got, want := names(g, g.Library(0)), []string{"Swamp"}; !slices.Equal(got, want) {
		t.Errorf("Library(0) = %q, want %q", got, want)
	}
	want := []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Galactic Wayfarer", "Swamp"}
	if got := names(g, g.Permanents(0)); !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
}
