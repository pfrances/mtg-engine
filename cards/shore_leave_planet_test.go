package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestShoreLeavePlanetBecomesACreatureUntilEndOfTurn checks "{4}{U}: This land becomes a copy of target creature you control until end of turn, except it isn't legendary and
// it's a Robot artifact in addition to its other types.": it stays the same permanent, and the copy effect ends with the turn (707.4, 514.2).
func TestShoreLeavePlanetBecomesACreatureUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Island", "Island")}},
		Battlefield: []engine.Permanent{
			{Card: "Shore Leave Planet"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"},
			{Card: "Kurn, Son of Mogh"},
		},
	})
	planet := g.Permanents(0)[0]
	kurn := g.Permanents(0)[6]
	if err := g.ActivateAbility(0, planet, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(kurn)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Shore Leave Planet, 2) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	copied, _ := g.Object(planet)
	if copied.Name != "Kurn, Son of Mogh" || copied.Supertypes.Has(model.SupertypeLegendary) || copied.Types.Has(model.CardTypeLand) ||
		!copied.Types.Has(model.CardTypeArtifact) || !copied.Types.Has(model.CardTypeCreature) || !copied.Subtypes.Has("Robot") || !copied.Subtypes.Has("Klingon") {
		t.Errorf("the Planet is %q %v %v %v, want a nonlegendary Robot artifact creature copy of Kurn", copied.Name, copied.Supertypes, copied.Types, copied.Subtypes)
	}

	mustPassTo(t, g, 4, model.StepUpkeep)
	reverted, _ := g.Object(planet)
	if reverted.Name != "Shore Leave Planet" || !reverted.Types.Has(model.CardTypeLand) || reverted.Types.Has(model.CardTypeCreature) {
		t.Errorf("the Planet is %q %v the next turn, want the land again", reverted.Name, reverted.Types)
	}
}

// TestShoreLeavePlanetCopyingKudoSetsPowerAfterTurnToFrog checks 613.7a: the Planet's static ability of Kudo is created by the copy effect, after Turn to Frog made
// Hill Giant 1/1, so its 2/2 applies last.
func TestShoreLeavePlanetCopyingKudoSetsPowerAfterTurnToFrog(t *testing.T) {
	t.Parallel()

	island := engine.Permanent{Card: "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Turn to Frog"}, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{
			{Card: "Shore Leave Planet"}, {Card: "Kudo, King Among Bears"}, {Card: "Hill Giant"},
			island, island, island, island, island, island, island,
		},
	})
	permanents := g.Permanents(0)
	planet, kudo, giant := permanents[0], permanents[1], permanents[2]
	mustCastAt(t, g, giant)
	if err := g.ActivateAbility(0, planet, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(kudo)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Shore Leave Planet, 2) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustObject(t, g, giant).Power; got != 2 {
		t.Errorf("Power of Hill Giant = %d, want 2: the Planet's ability is the latest", got)
	}
}

// TestShoreLeavePlanetsActionsNameTheCopyTheyWereListedFor checks 613.7a, 707.2: the Planet, a copy of a Chameleon that copies Llanowar Elves and, two turns later, of one that copies Silver Myr,
// has abilities of the same name at the same place, and the action listed for the first copy's mana ability is refused for the second's.
func TestShoreLeavePlanetsActionsNameTheCopyTheyWereListedFor(t *testing.T) {
	t.Parallel()

	var chosen model.ObjectID
	battlefield := permanentsNamed("Shore Leave Planet", "Llanowar Elves", "Silver Myr", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island")
	library := []string{"Island", "Island", "Island", "Island"}
	g := mustGameChoosingAt(t, choosingObject{&chosen}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Battlefield: battlefield,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Chameleon, Master of Disguise", "Chameleon, Master of Disguise"}, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
	})
	planet, elves, myr := g.Permanents(0)[0], g.Permanents(0)[1], g.Permanents(0)[2]
	chameleonAs := func(creature model.ObjectID) model.ObjectID {
		chosen = creature
		mustCast(t, g, "Chameleon, Master of Disguise")
		mustResolveStack(t, g)
		permanents := g.Permanents(0)
		return permanents[len(permanents)-1]
	}
	asElves := chameleonAs(elves)
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	asMyr := chameleonAs(myr)
	planetBecomes := func(creature model.ObjectID) {
		chosen = creature
		mustActivate(t, g, "Shore Leave Planet", 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(creature)}}})
		mustResolveStack(t, g)
	}
	mana := func() engine.Action {
		i := slices.IndexFunc(g.Actions(0), func(a engine.Action) bool { return a.Kind == engine.ActionKindMana && a.Object == planet })
		if i < 0 {
			t.Fatal("Actions(0) lists no mana ability of the Planet")
		}
		return g.Actions(0)[i]
	}
	mustPassTo(t, g, 7, model.StepPrecombatMain)
	planetBecomes(asElves)
	green := mana()
	mustPassTo(t, g, 9, model.StepPrecombatMain)
	planetBecomes(asMyr)

	if blue := mana(); blue.Ability == green.Ability {
		t.Errorf("the Silver Myr copy's ability is named %+v as the Llanowar Elves copy's", blue.Ability)
	}
	if err := g.Perform(0, green); !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("Perform() of the ability of the copy of Llanowar Elves, ended, error = %v, want %v", err, engine.ErrNoManaAbility)
	}
}

// choosingObject chooses the object where it is an option, and as the default chooser otherwise.
type choosingObject struct{ want *model.ObjectID }

func (c choosingObject) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if i := slices.IndexFunc(choice.Options, func(o choices.Option) bool { return o.Object == *c.want && *c.want != 0 }); i >= 0 {
		return []int{i}, true
	}
	return engine.DefaultChooser{}.Choose(v, choice)
}
