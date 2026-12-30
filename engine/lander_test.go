package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const galacticWayfarer = "Galactic Wayfarer"

// landerOf returns the Lander token player p controls.
func landerOf(t *testing.T, g *engine.Game, p model.PlayerID) model.ObjectID {
	t.Helper()

	for _, id := range g.Permanents(p) {
		if g.Name(id) == "Lander Token" {
			return id
		}
	}
	t.Fatalf("Permanents(%d) = %q, want a Lander token", p, permanentNames(g, p))
	return 0
}

// TestRule111_10u_ALanderTokenSearchesForABasicLand checks 111.10u, 111.1, 701.23, 701.24, 110.5b: Galactic Wayfarer creates a colorless Lander artifact token,
// whose ability, for {2}, tapping it and sacrificing it, puts a basic land card from its controller's library onto the battlefield tapped, then shuffles; the token is gone. The search is asked about that ability.
func TestRule111_10u_ALanderTokenSearchesForABasicLand(t *testing.T) {
	t.Parallel()

	var searches []model.ObjectID // the objects the choices of the searches are about
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionSearch {
			searches = append(searches, c.Object)
			return []int{0}
		}
		return nil
	}})
	mustCastWith(t, g, 0, galacticWayfarer, engine.CastChoices{}, model.ColorGreen, model.ColorColorless, model.ColorColorless)
	mustResolveStack(t, g) // the creature, then its enters trigger

	lander := landerOf(t, g, 0)
	if o := engine.ObjectAsSeen(g, lander); !o.Token || o.Types != model.NewTypeSet(model.CardTypeArtifact) || !o.Subtypes.Has("Lander") {
		t.Fatalf("Lander token = %+v, want a token artifact Lander", o)
	}
	library := g.LibrarySize(0)
	engine.AddMana(g, 0, model.ColorColorless)
	engine.AddMana(g, 0, model.ColorColorless)
	if err := g.ActivateAbility(0, lander, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Lander, 0) returned unexpected error: %v", err)
	}
	if got := permanentNames(g, 0); slices.Contains(got, "Lander Token") || len(g.Stack()) != 1 {
		t.Fatalf("Permanents(0) = %q, Stack() = %q, want the Lander sacrificed as the cost is paid, and its ability on the stack", got, names(g, g.Stack()))
	}
	ability := lastIn(g.Stack())
	mustResolveStack(t, g)

	if want := []model.ObjectID{ability}; !slices.Equal(searches, want) {
		t.Errorf("objects of the choices of the searches = %v, want %v: the search is asked about the ability that resolves, not about the token", searches, want)
	}
	if got := permanentNames(g, 0); slices.Contains(got, "Lander Token") || !slices.Contains(got, "Island") {
		t.Fatalf("Permanents(0) = %q, want the Lander sacrificed and an Island on the battlefield", got)
	}
	island := lastIn(g.Permanents(0))
	if tapped, _ := g.IsTapped(island); !tapped {
		t.Errorf("Island tapped = %t, want true", tapped)
	}
	if got := library - g.LibrarySize(0); got != 1 {
		t.Errorf("cards left the library = %d, want 1", got)
	}
}
