package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMutavaultBecomesACreatureOfEveryTypeUntilEndOfTurn checks "{1}: This land becomes a 2/2 creature with all creature types until end of turn. It's still a land.".
func TestMutavaultBecomesACreatureOfEveryTypeUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: permanentsNamed("Mutavault", "Island"),
	})
	vault := mustPermanentNamed(t, g, 0, "Mutavault").ID

	if err := g.ActivateAbility(0, vault, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Mutavault, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	o, _ := g.Object(vault)
	if !o.Types.Has(model.CardTypeCreature) || !o.Types.Has(model.CardTypeLand) {
		t.Errorf("Mutavault's types are %v, want a creature that is still a land", o.Types)
	}
	if o.Power != 2 || o.Toughness != 2 {
		t.Errorf("Mutavault is %d/%d, want 2/2", o.Power, o.Toughness)
	}
	for _, subtype := range []string{"Advisor", "Elf", "Human", "Time Lord", "C'tan", "Zubera"} { // creature types (205.3m), two words and apostrophe included
		if !o.Subtypes.Has(subtype) {
			t.Errorf("Mutavault isn't a %s, want every creature type", subtype)
		}
	}
	for _, subtype := range []string{"Island", "Equipment", "Aura"} { // no creature type
		if o.Subtypes.Has(subtype) {
			t.Errorf("Mutavault is a %s, want creature types alone", subtype)
		}
	}

	mustPassTo(t, g, 4, model.StepUpkeep)
	if o, _ := g.Object(vault); o.Types.Has(model.CardTypeCreature) || o.Subtypes.Len() != 0 {
		t.Errorf("Mutavault is a %v of subtypes %d on the next turn, want a land again", o.Types, o.Subtypes.Len())
	}
}

// TestMutavaultTapsForColorless checks "{T}: Add {C}.".
func TestMutavaultTapsForColorless(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Howling Mine"}}, {Life: 20}},
		Battlefield: permanentsNamed("Mutavault", "Island"),
	})

	mustCast(t, g, "Howling Mine") // {2}, of which Mutavault gives one

	if o, _ := g.Object(mustPermanentNamed(t, g, 0, "Mutavault").ID); !o.Tapped {
		t.Error("Mutavault is untapped, want it tapped for mana")
	}
}
