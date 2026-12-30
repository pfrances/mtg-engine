package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule702_88a_AReboundingSpellIsExiledAndCastFromExileAtTheNextUpkeep checks 702.88a: the spell cast from hand is exiled as it resolves, and cast again for no mana
// at its controller's next upkeep, the card then going to the graveyard, as it wasn't cast from hand.
func TestRule702_88a_AReboundingSpellIsExiledAndCastFromExileAtTheNextUpkeep(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain))
	mustCastFree(t, g, rebounder())
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Test Rebounder"}) {
		t.Fatalf("Exile() after it resolved = %q, want the Test Rebounder", got)
	}

	mustPassUntil(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Test Rebounder"}) {
		t.Errorf("Graveyard(0) after the cast from exile = %q, want the Test Rebounder", got)
	}
}

// TestRule702_88a_ADeclinedReboundIsNotOfferedAgain checks 702.88a: the card "may" be cast at the next upkeep alone, and stays exiled.
func TestRule702_88a_ADeclinedReboundIsNotOfferedAgain(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: noCastChooser{}}, startAt(model.StepPrecombatMain))
	mustCastFree(t, g, rebounder())

	mustPassUntil(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Test Rebounder"}) {
		t.Fatalf("Exile() after declining = %q, want the Test Rebounder still", got)
	}
	mustPassUntil(t, g, 7, model.StepUpkeep)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() in the upkeep after that one = %q, want it empty", names(g, got))
	}
}

// TestRule702_88a_ACounteredSpellDoesNotRebound checks 702.88a: rebound applies as the spell resolves, which a countered one doesn't.
func TestRule702_88a_ACounteredSpellDoesNotRebound(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain))
	spell := mustCastRebounder(t, g)
	for range 2 {
		engine.AddMana(g, 0, model.ColorBlue)
	}
	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, counterspell()), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(spell)}}}); err != nil {
		t.Fatalf("CastSpell(0, Counterspell) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() = %q, want it empty", names(g, got))
	}
}

// TestRule707_10_ACopyOfAReboundingSpellDoesNotRebound checks 707.10: a copy isn't cast, so wasn't cast from hand; countering the original leaves nothing to rebound.
func TestRule707_10_ACopyOfAReboundingSpellDoesNotRebound(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain))
	spell := mustCastRebounder(t, g)
	copyAndCounter := copyIt(func(ctx model.Ctx, _ model.ObjectID) { ctx.Counter(spell) })
	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, copyAndCounter), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(spell)}}}); err != nil {
		t.Fatalf("CastSpell(0, Copy It) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustPassUntil(t, g, 5, model.StepUpkeep)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() in the next upkeep = %q, want no rebound of the copy", names(g, got))
	}
}

// TestRule702_88a_ASpellGivenReboundOnTheStackRebounds checks 702.88a: the keyword is read of the spell on the stack, where a static ability may give it.
func TestRule702_88a_ASpellGivenReboundOnTheStackRebounds(t *testing.T) {
	t.Parallel()

	giver := model.Permanent(model.CopiableValues{Name: "Test Giver", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: []model.Ability{model.Static{Effect: model.Continuous{
		Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneStack), Filter: model.ObjectFilter{Controller: model.You()}},
		Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordRebound)}},
	}}}})
	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain))
	mustCastFree(t, g, giver)
	mustCastFree(t, g, testInstant("Test Plain", func(model.Ctx) {}))

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Test Plain"}) {
		t.Errorf("Exile() = %q, want the Test Plain", got)
	}
}

// TestRule702_88a_ASpellThatDoesNotResolveDoesNotRebound checks 608.2b: a rebounding spell whose target became illegal goes to the graveyard, as it didn't resolve.
func TestRule702_88a_ASpellThatDoesNotResolveDoesNotRebound(t *testing.T) {
	t.Parallel()

	aimed := model.Instant(model.CopiableValues{
		Name: "Test Aimed", Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {})}},
	})
	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"}))
	bears := g.Permanents(0)[0]
	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, aimed), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("CastSpell(0, Test Aimed) returned unexpected error: %v", err)
	}
	mustCastFree(t, g, testInstant("Test Killer", func(ctx model.Ctx) { ctx.Destroy(bears) }))

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Test Aimed") {
		t.Errorf("Graveyard(0) = %q, want the Test Aimed", got)
	}
}

// TestRule702_88a_ASpellThatCounteredItselfDoesNotRebound checks 702.88a, 608.2n: a spell that left the stack while it resolved isn't exiled by rebound, so no delayed trigger waits for it.
func TestRule702_88a_ASpellThatCounteredItselfDoesNotRebound(t *testing.T) {
	t.Parallel()

	var self model.ObjectID
	card := model.Instant(model.CopiableValues{
		Name: "Test Self-Counter", Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Counter(self) })}},
	})
	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain))
	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, card), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Test Self-Counter) returned unexpected error: %v", err)
	}
	self = g.Stack()[0]
	mustResolveStack(t, g)

	mustPassUntil(t, g, 5, model.StepUpkeep)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() in the next upkeep = %q, want no rebound trigger", names(g, got))
	}
}

// rebounder is an instant with rebound that does nothing.
func rebounder() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Test Rebounder", Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}},
	})
}

// mustCastRebounder has player 0 cast a Test Rebounder, and returns the spell.
func mustCastRebounder(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, rebounder()), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Test Rebounder) returned unexpected error: %v", err)
	}
	return g.Stack()[0]
}

// noCastChooser is [engine.DefaultChooser], which declines to cast anything it is offered.
type noCastChooser struct{ engine.DefaultChooser }

func (c noCastChooser) Choose(v engine.PlayerView, choice choices.Choice) (chosen []int, now bool) {
	if choice.Purpose.Action == model.ActionCast {
		return nil, true
	}
	return c.DefaultChooser.Choose(v, choice)
}
