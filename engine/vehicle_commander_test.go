package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule903_3_AVehicleCommanderIsCastFromTheCommandZoneAndDealsCommanderDamage checks 903.3, 903.8 and 903.10a: Skysovereign, Consul Flagship, a legendary Vehicle card,
// is cast from the command zone for its mana cost and the commander tax, and the combat damage it deals once crewed is that of a commander.
// The test defines it with its flying and crew 3 alone.
func TestRule903_3_AVehicleCommanderIsCastFromTheCommandZoneAndDealsCommanderDamage(t *testing.T) {
	t.Parallel()

	const name = "Skysovereign, Consul Flagship"
	flagship := model.Permanent(model.CopiableValues{
		Name: name, ManaCost: model.ManaCost{Generic: 5}, Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeArtifact),
		Subtypes: model.ListOf("Vehicle"), Keywords: model.NewKeywordSet(model.KeywordFlying), Power: 6, Toughness: 5, Abilities: []model.Ability{model.Crew(3)},
	})
	library := []string{"Forest", "Forest"}
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander, Catalog: mustCatalog(t, flagship)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 40, Library: engine.NewLibrary(library...), Commanders: []engine.Commander{{Card: name, Casts: 1}}},
			{Life: 40, Library: engine.NewLibrary(library...), Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
		},
		Battlefield: []engine.Permanent{{Card: "Hill Giant"}},
	})
	giant := g.Permanents(0)[0]

	for range 6 {
		engine.AddMana(g, 0, model.ColorWhite)
	}
	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); err == nil {
		t.Fatal("CastSpell(Skysovereign) with 6 mana succeeded, want the commander tax of {2} unpaid")
	}
	engine.AddMana(g, 0, model.ColorWhite)
	ship := mustCastCommander(t, g)

	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	if err := g.ActivateAbility(0, ship, 0, crewing(giant)); err != nil {
		t.Fatalf("ActivateAbility(crew) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	mustPassUntil(t, g, 5, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: ship, Defender: 1})
	mustPassUntil(t, g, 5, model.StepCombatDamage)

	if got := g.CommanderDamage(1, commanderOf(g, 0)); got != 6 {
		t.Errorf("CommanderDamage(1, Skysovereign) = %d, want 6", got)
	}
}
