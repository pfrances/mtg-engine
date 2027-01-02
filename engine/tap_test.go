package engine_test

// Fallowsage: "Whenever Fallowsage becomes tapped, you may draw a card."
// Oreskos Sun Guide: "Inspired — Whenever Oreskos Sun Guide becomes untapped, you gain 2 life."
// Manabarbs: "Whenever a player taps a land for mana, Manabarbs deals 1 damage to that player."

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule603_2e_APermanentBecomesTappedOnce checks 603.2e: tapping the tapped Fallowsage has nothing become tapped.
func TestRule603_2e_APermanentBecomesTappedOnce(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, fallowsage())}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Fallowsage"}))

	engine.Tap(g, 1)
	passAll(t, g)
	mustResolveStack(t, g)
	engine.Tap(g, 1)
	passAll(t, g)
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("len(Hand(0)) = %d, want the 1 card drawn", got)
	}
}

// TestRule508_1f_AttackingTapsSoTheAttackerBecomesTapped checks 508.1f, 603.2e.
func TestRule508_1f_AttackingTapsSoTheAttackerBecomesTapped(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, fallowsage())}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Fallowsage"}))
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1})

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want Fallowsage's ability", got)
	}
}

// TestRule734_1_AReversedDeclarationOfAttackersTriggersNothingFromTappingOrUntapping checks 508.1, 734.1: player 0 can't pay for Propaganda,
// so their attackers never became tapped for Fallowsage, nor untapped again for Oreskos Sun Guide.
func TestRule734_1_AReversedDeclarationOfAttackersTriggersNothingFromTappingOrUntapping(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, fallowsage(), oreskosSunGuide())},
		startAt(model.StepPrecombatMain, engine.Permanent{Card: "Fallowsage"}, engine.Permanent{Card: "Oreskos Sun Guide"}, permanentOfPlayer(1, "Propaganda")))
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}, {Attacker: 2, Defender: 1}})
	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("DeclareAttackers error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	mustDeclareAttackers(t, g)
	mustResolveStack(t, g)

	if hand, life := len(g.Hand(0)), g.Life(0); hand != 0 || life != 20 {
		t.Errorf("len(Hand(0)) = %d, Life(0) = %d, want 0 and 20", hand, life)
	}
}

// TestRule734_1_AReversedDeclarationOfAttackersLeavesNoTraceOfWhatItsManaAbilitiesTriggered checks 508.1i, 734.1: player 0 taps a Forest for mana and stops paying,
// which reverses the Forest too, so Manabarbs doesn't trigger.
func TestRule734_1_AReversedDeclarationOfAttackersLeavesNoTraceOfWhatItsManaAbilitiesTriggered(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, fallowsage(), manabarbs()), Chooser: stopsPayingAfterOne()}, startAt(model.StepPrecombatMain,
		append([]engine.Permanent{{Card: "Fallowsage"}, permanentOfPlayer(1, "Propaganda"), permanentOfPlayer(1, "Manabarbs")}, forests(2)...)...))
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}})
	if !errors.Is(err, engine.ErrNotEnoughMana) || errors.Is(err, engine.ErrNotReversed) {
		t.Fatalf("DeclareAttackers error = %v, want %v alone", err, engine.ErrNotEnoughMana)
	}
	mustDeclareAttackers(t, g)
	mustResolveStack(t, g)

	if tapped, life := tappedPermanents(g, 4, 5), g.Life(0); tapped != 0 || life != 20 {
		t.Errorf("tapped Forests = %d, Life(0) = %d, want 0 and 20", tapped, life)
	}
}

// TestRule734_1_TheAbilitiesAnIrreversibleManaAbilityTriggeredStayThroughAReversedDeclaration checks 508.1i, 734.1: Ancient Tomb's mana ability can't be undone,
// so Manabarbs still triggers on the land tapped for mana, though Fallowsage, which never became tapped, doesn't.
func TestRule734_1_TheAbilitiesAnIrreversibleManaAbilityTriggeredStayThroughAReversedDeclaration(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, fallowsage(), manabarbs()), Chooser: stopsPayingAfterOne()}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Fallowsage"}, permanentOfPlayer(1, "Propaganda"), permanentOfPlayer(1, "Ghostly Prison"), permanentOfPlayer(1, "Manabarbs"),
		engine.Permanent{Card: "Ancient Tomb"}, engine.Permanent{Card: "Ancient Tomb"}))
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}})
	if !errors.Is(err, engine.ErrNotReversed) {
		t.Fatalf("DeclareAttackers error = %v, want %v", err, engine.ErrNotReversed)
	}
	mustDeclareAttackers(t, g)
	mustResolveStack(t, g)

	if hand, life := len(g.Hand(0)), g.Life(0); hand != 0 || life != 17 {
		t.Errorf("len(Hand(0)) = %d, Life(0) = %d, want 0, and 17 after Ancient Tomb's 2 damage and Manabarbs' 1", hand, life)
	}
}

// TestRule603_7b_AReversedDeclarationOfAttackersUsesUpNoDelayedAbility checks 603.7b, 734.1: what would have triggered three delayed triggered abilities is reversed, the Forest
// tapped for mana and the attacker's tapping and untapping, so each still triggers the next time its trigger event happens. They wait again in the order they were
// created, between the delayed abilities created before and after them: the replay of the accepted acts comes to the same state.
func TestRule603_7b_AReversedDeclarationOfAttackersUsesUpNoDelayedAbility(t *testing.T) {
	t.Parallel()

	creature, land := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}
	watch := instant("Watch", model.Do(func(ctx model.Ctx) {
		ctx.CreateDelayedTrigger(model.Whenever(model.BecomesTapped(model.A(creature)), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })))
		ctx.CreateDelayedTrigger(model.Whenever(model.BecomesUntapped(model.A(creature)), model.Do(func(ctx model.Ctx) { ctx.GainLife(2, ctx.You()) })))
		ctx.CreateDelayedTrigger(model.Whenever(model.BecomesTapped(model.A(land)), model.Do(func(ctx model.Ctx) { ctx.GainLife(5, ctx.You()) })))
	}))
	mourn := instant("Mourn", model.Do(func(ctx model.Ctx) {
		ctx.CreateDelayedTrigger(model.Whenever(model.Dies(model.A(creature)), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })))
	}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, watch, mourn), Chooser: stopsPayingAfterOne()}, startAt(model.StepPrecombatMain,
		append([]engine.Permanent{{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Propaganda")}, forests(2)...)...))
	bears, forest := g.Permanents(0)[0], g.Permanents(0)[1]
	for _, name := range []string{"Mourn", "Watch", "Mourn"} {
		mustCastWith(t, g, 0, name, engine.CastChoices{})
		mustResolveStack(t, g)
	}
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}})
	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("DeclareAttackers error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	mustDeclareAttackers(t, g)
	for _, happens := range []func(){
		func() { engine.Tap(g, bears) },
		func() { engine.Untap(g, bears) },
		func() { engine.Tap(g, forest) },
	} {
		happens()
		passAll(t, g)
		mustResolveStack(t, g)
	}

	if hand, life := len(g.Hand(0)), g.Life(0); hand != 1 || life != 27 {
		t.Errorf("len(Hand(0)) = %d, Life(0) = %d, want the card drawn, and 27 after gaining 2 and 5", hand, life)
	}
}

func fallowsage() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Fallowsage",
		ManaCost:  model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorBlue: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Merfolk", "Wizard"),
		Power:     2,
		Toughness: 2,
		Oracle:    "Whenever Fallowsage becomes tapped, you may draw a card.",
		Abilities: []model.Ability{
			model.Whenever(model.BecomesTapped(model.This()), model.Do(func(ctx model.Ctx) {
				if ctx.May(ctx.You(), model.Purpose{}) {
					ctx.Draw(1, ctx.You())
				}
			})).Paragraph(1),
		},
	})
}

func oreskosSunGuide() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Oreskos Sun Guide",
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Cat", "Monk"),
		Power:     2,
		Toughness: 2,
		Oracle:    "Inspired — Whenever Oreskos Sun Guide becomes untapped, you gain 2 life.",
		Abilities: []model.Ability{
			model.Whenever(model.BecomesUntapped(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(2, ctx.You()) })).Paragraph(1),
		},
	})
}

func manabarbs() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Manabarbs",
		ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "Whenever a player taps a land for mana, Manabarbs deals 1 damage to that player.",
		Abilities: []model.Ability{
			model.WheneverThat(model.TapsForMana(model.APlayer(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)})), model.DoThat(func(ctx model.Ctx, taps model.List[model.TappedForMana]) {
				for tap := range taps.All {
					ctx.Damage(ctx.Source(), 1, model.RecipientPlayer(tap.Player))
				}
			})).Paragraph(1),
		},
	})
}

// stopsPayingAfterOne has the player activate the first mana ability offered to them, then stop paying.
func stopsPayingAfterOne() engine.Chooser {
	asked := 0
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana {
			return nil
		}
		asked++
		return [][]int{{0}, {}}[asked-1]
	}}
}
