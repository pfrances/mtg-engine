package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule111_2_CreatedTokensEnterWithWhatIsSaidOfThem checks 111.2: the tokens an instruction creates enter with the counters it gives them, and are what it says they are.
func TestRule111_2_CreatedTokensEnterWithWhatIsSaidOfThem(t *testing.T) {
	t.Parallel()

	soldier := model.Permanent(model.CopiableValues{Name: "Test Soldier Token", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1})
	how := model.Entering{
		Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 2),
		ThatIs:   []model.Mod{model.AddSubtypes{Subtypes: model.ListOf("Zombie")}},
	}
	levy := instant("Test Levy", model.Do(func(ctx model.Ctx) { ctx.CreateTokensAs(how, soldier, 1) }))
	g := newPlayerGame(t, 0, picker{}, levy)
	mustCastWith(t, g, 0, "Test Levy", engine.CastChoices{})
	passAll(g)

	o, _ := g.Object(mustPermanentNamed(t, g, "Test Soldier Token"))
	if o.Power != 3 || o.Toughness != 3 {
		t.Errorf("power and toughness of the token = %d/%d, want 3/3", o.Power, o.Toughness)
	}
	if !o.Subtypes.Has("Zombie") {
		t.Errorf("subtypes of the token = %v, want Zombie among them", o.Subtypes)
	}
}
