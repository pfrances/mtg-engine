package engine_test

// Abilities granted by a static ability (613.1f): the object that has one is its source (113.7), and an effect that removes abilities with a later timestamp
// removes it (613.7).

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
)

// mustEnchantWithFireWhip puts Grizzly Bears and Fire Whip onto the battlefield under player 0's control, Fire Whip attached to the Bears, and returns both.
func mustEnchantWithFireWhip(t *testing.T, g *engine.Game) (bears, whip engine.ObjectID) {
	t.Helper()

	bears = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	whip = engine.PutOntoBattlefield(g, 0, "Fire Whip")
	if !engine.Attach(g, whip, bears) {
		t.Fatalf("Attach(Fire Whip, Grizzly Bears) = false, want it attached")
	}
	return bears, whip
}

// activations returns the indexes of the abilities of the permanent that the player may activate, as [engine.Game.Actions] lists them.
func activations(g *engine.Game, p engine.PlayerID, id engine.ObjectID) []int {
	var abilities []int
	for _, a := range g.Actions(p) {
		if a.Kind == engine.ActionKindActivate && a.Object == id {
			abilities = append(abilities, a.Ability)
		}
	}
	return abilities
}

// TestRule613_1f_FireWhipGivesItsCreatureATapAbility checks 613.1f, 113.7, 602.2: Fire Whip gives the creature it enchants
// "{T}: This creature deals 1 damage to any target", which the creature's controller activates: the creature taps, and is the ability's source.
func TestRule613_1f_FireWhipGivesItsCreatureATapAbility(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears, whip := mustEnchantWithFireWhip(t, g)
	if got, want := activations(g, 0, bears), []int{0}; !slices.Equal(got, want) {
		t.Fatalf("abilities of Grizzly Bears to activate = %v, want %v", got, want)
	}
	if err := g.ActivateAbility(0, bears, 0, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(1))}); err != nil {
		t.Fatalf("ActivateAbility(0, Grizzly Bears, 0) returned unexpected error: %v", err)
	}
	stack := g.Stack()
	if got := g.Source(stack[len(stack)-1]); got != bears {
		t.Errorf("Source of the ability = %d, want Grizzly Bears (%d): \"this creature\"", got, bears)
	}
	if tapped, _ := g.IsTapped(bears); !tapped {
		t.Error("IsTapped(Grizzly Bears) = false, want its {T} paid")
	}
	if tapped, _ := g.IsTapped(whip); tapped {
		t.Error("IsTapped(Fire Whip) = true, want it untapped")
	}
	passAll(g)
	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
}

// TestRule613_7_DressDownRemovesTheAbilityFireWhipGives checks 613.7, 613.1f: Dress Down, with a later timestamp than Fire Whip, has the enchanted creature
// lose the ability Fire Whip gives it, while Fire Whip, which isn't a creature, keeps its own.
func TestRule613_7_DressDownRemovesTheAbilityFireWhipGives(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears, whip := mustEnchantWithFireWhip(t, g)
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	if got := activations(g, 0, bears); len(got) != 0 {
		t.Errorf("abilities of Grizzly Bears to activate = %v, want none", got)
	}
	if err := g.ActivateAbility(0, bears, 0, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(1))}); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("ActivateAbility(0, Grizzly Bears, 0) error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
	if got, want := activations(g, 0, whip), []int{1}; !slices.Equal(got, want) {
		t.Errorf("abilities of Fire Whip to activate = %v, want %v: its own sacrifice ability", got, want)
	}
}

// TestRule607_5_TwoChromaticLanternsGiveALandTwoManaAbilitiesOfTheirOwn checks 113.2c, 607.5: each Chromatic Lantern grants "{T}: Add one mana of any color" to a Forest,
// which has its own mana ability too, so the Forest has three mana abilities, each a distinct instance.
func TestRule607_5_TwoChromaticLanternsGiveALandTwoManaAbilitiesOfTheirOwn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	forest := engine.PutOntoBattlefield(g, 0, "Forest")

	if total, distinct := engine.ManaAbilityKeys(g, forest); total != 3 || distinct != 3 {
		t.Errorf("the Forest has %d mana abilities of %d distinct instances, want 3 of 3", total, distinct)
	}
}
