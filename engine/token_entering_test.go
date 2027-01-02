package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule111_2_CreatedTokensEnterWithWhatIsSaidOfThem checks 111.2: the tokens an instruction creates enter with the counters it gives them, and are what it says they are.
func TestRule111_2_CreatedTokensEnterWithWhatIsSaidOfThem(t *testing.T) {
	t.Parallel()

	soldier := model.CreatureToken(1, 1, 0).Named("Test Soldier Token")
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

// TestRule614_15_CreatedTokensOfTheKindSaidEnterWithTheAdditionalCounters checks 614.15: the counters an instruction gives what enters of a kind are a
// self-replacement effect of its moves, those of the tokens it creates too.
func TestRule614_15_CreatedTokensOfTheKindSaidEnterWithTheAdditionalCounters(t *testing.T) {
	t.Parallel()

	soldier := model.CreatureToken(1, 1, 0).Named("Test Soldier Token")
	how := model.Entering{AlsoIf: model.CountersIf{
		Is:       model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)},
		Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1),
	}}
	levy := instant("Test Levy", model.Do(func(ctx model.Ctx) { ctx.CreateTokensAs(how, soldier, 1) }))
	g := newPlayerGame(t, 0, picker{}, levy)
	mustCastWith(t, g, 0, "Test Levy", engine.CastChoices{})
	passAll(g)

	o, _ := g.Object(mustPermanentNamed(t, g, "Test Soldier Token"))
	if got := o.Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on the token = %d, want 1", got)
	}
}
