package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestKolothsTribblesAreGoaded checks "At the beginning of your end step, each player creates two 1/1 white Tribble creature tokens ..." and
// "All Tribbles get +1/+0 and are goaded.": each Tribble attacks each combat if able, and a player other than Koloth's controller if able (701.15b), while Koloth is there (611.3a).
func TestKolothsTribblesAreGoaded(t *testing.T) {
	t.Parallel()

	s := searchStart("Beast Within")
	s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island")})
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Koloth, Tribble Hunter"})
	g := mustGameAt(t, s)
	koloth := g.Permanents(0)[len(g.Permanents(0))-1]

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	for p := range model.PlayerID(3) {
		tribbles := g.Permanents(p)[len(g.Permanents(p))-2:]
		for _, id := range tribbles {
			if token, _ := g.Object(id); token.Name != "Tribble Token" || token.Power != 2 || token.Toughness != 1 || !g.IsGoaded(id) {
				t.Errorf("player %d has a %s %d/%d, goaded %t, want a goaded 2/1 Tribble Token", p, mustObject(t, g, id).Name, mustObject(t, g, id).Power, mustObject(t, g, id).Toughness, g.IsGoaded(id))
			}
		}
	}
	if g.IsGoaded(koloth) {
		t.Error("IsGoaded(Koloth) = true, want false: it is no Tribble")
	}

	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	tribbles := g.Permanents(1)[len(g.Permanents(1))-2:]
	if got, want := g.AttackOptions(1), []model.Attack{{Attacker: tribbles[0], Defender: 2}, {Attacker: tribbles[1], Defender: 2}}; !slices.Equal(got, want) {
		t.Errorf("AttackOptions(1) = %+v, want %+v: they attack a player other than player 0", got, want)
	}

	if err := g.DeclareAttackers(1, g.AttackOptions(1)); err != nil {
		t.Fatalf("DeclareAttackers(1, both Tribbles) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	for p := range model.PlayerID(3) {
		n := 0
		for _, id := range g.Permanents(p) {
			if mustObject(t, g, id).Name == "Tribble Token" {
				n++
			}
		}
		if n != 2 {
			t.Errorf("player %d has %d Tribble Tokens after player 1's turn, want 2: player 0's end step alone creates them", p, n)
		}
	}
}
