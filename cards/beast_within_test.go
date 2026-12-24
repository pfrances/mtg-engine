package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBeastWithinDestroysAPermanentWhoseControllerCreatesABeast checks "Destroy target permanent. Its controller creates a 3/3 green Beast creature token.": the controller
// creates it and owns it (111.2), even as the permanent is indestructible, whoever cast the spell.
func TestBeastWithinDestroysAPermanentWhoseControllerCreatesABeast(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		target     string
		controller model.PlayerID
		left       []string
	}{
		{target: "Sol Ring", controller: 1, left: []string{"Beast Token"}},
		{target: "Darksteel Myr", controller: 1, left: []string{"Darksteel Myr", "Beast Token"}},
		{target: "Sol Ring", controller: 0, left: []string{"Forest", "Forest", "Forest", "Beast Token"}},
	} {
		s := searchStart("Beast Within")
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: test.target, Owner: test.controller, EnteredUnder: test.controller})
		g := mustGameAt(t, s)
		target := g.Permanents(test.controller)[len(g.Permanents(test.controller))-1]

		if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(target)}}}); err != nil {
			t.Fatalf("CastSpell(0, Beast Within) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		permanents := g.Permanents(test.controller)
		if got := names(g, permanents); !slices.Equal(got, test.left) {
			t.Fatalf("%s of player %d: Permanents = %q, want %q", test.target, test.controller, got, test.left)
		}
		beast, _ := g.Object(permanents[len(permanents)-1])
		if beast.Owner != test.controller || beast.Power != 3 || beast.Toughness != 3 || !beast.Colors.Has(model.ColorGreen) || !beast.Subtypes.Has("Beast") {
			t.Errorf("%s of player %d: the token = owner %d, %d/%d, colors %v, subtypes %v, want owner %[2]d, a 3/3 green Beast",
				test.target, test.controller, beast.Owner, beast.Power, beast.Toughness, beast.Colors, beast.Subtypes)
		}
	}
}
