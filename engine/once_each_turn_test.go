package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// nanoformSentinel is Nanoform Sentinel: "Whenever this creature becomes tapped, untap another target permanent. This ability triggers only once each turn.".
func nanoformSentinel() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Nanoform Sentinel", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Power: 3, Toughness: 2,
		Abilities: []model.Ability{
			model.Whenever(model.BecomesTapped(model.This()), model.On(model.TargetPermanent(model.ObjectFilter{Another: true}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Untap(targets...)
			})).TriggersOnceEachTurn(),
		},
	})
}

// cryptolithRite is Cryptolith Rite: "Creatures you control have "{T}: Add one mana of any color."".
func cryptolithRite() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Cryptolith Rite", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}},
			Mods:    []model.Mod{model.GrantAbility{Ability: model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor}}},
		}}},
	})
}

// TestRule400_7_ANewObjectHasNotTriggeredThisTurn checks "This ability triggers only once each turn" (Nanoform Sentinel): the permanent the card becomes again is a new
// object, which has not (400.7).
func TestRule400_7_ANewObjectHasNotTriggeredThisTurn(t *testing.T) {
	t.Parallel()

	cfg := engine.Config{Catalog: mustCatalog(t, nanoformSentinel())}
	g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Nanoform Sentinel"}, engine.Permanent{Card: "Grizzly Bears"}))
	sentinel := g.Permanents(0)[0]
	engine.Tap(g, sentinel)
	engine.Untap(g, sentinel)
	engine.Tap(g, sentinel)
	if got := len(g.Triggered()); got != 1 {
		t.Fatalf("abilities triggered as it was tapped twice = %d, want 1", got)
	}

	engine.ExilePermanent(g, sentinel)
	returned := engine.ReturnFromExile(g, g.Exile()[0])
	engine.Tap(g, returned)

	if got := len(g.Triggered()); got != 2 {
		t.Errorf("abilities triggered as the new object was tapped = %d, want the old one's and its own", got)
	}
}

// TestRule734_1_AReversedTriggeringHasNotHappened checks "This ability triggers only once each turn" as a cast is reversed: the mana ability that tapped Nanoform
// Sentinel is undone with what it triggered, which it can then trigger the same turn.
func TestRule734_1_AReversedTriggeringHasNotHappened(t *testing.T) {
	t.Parallel()

	var sentinel model.ObjectID
	asked := 0
	cfg := engine.Config{
		Catalog: mustCatalog(t, nanoformSentinel(), cryptolithRite()),
		Chooser: picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
			if c.Purpose.Action != model.ActionActivateMana {
				return nil
			}
			asked++
			for i, o := range c.Options {
				if asked == 1 && o.Object == sentinel {
					return []int{i}
				}
			}
			return []int{}
		}},
	}
	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Nanoform Sentinel"}, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Cryptolith Rite"})
	s.Players[0].Hand = []string{"Grizzly Bears"}
	g := mustStartAt(t, cfg, s)
	sentinel = g.Permanents(0)[0]
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("CastSpell(0, Grizzly Bears) error = %v, want %v", err, engine.ErrNotEnoughMana)
	}

	if err := g.TapForMana(0, sentinel, engine.ManaChoice{Ability: 1, Color: G}); err != nil {
		t.Fatalf("TapForMana(0, Nanoform Sentinel) returned unexpected error: %v", err)
	}

	if got := len(g.Stack()); got != 1 {
		t.Errorf("abilities on the stack = %d, want the Sentinel's", got)
	}
}

// irreverentGremlin is Irreverent Gremlin: "Whenever another creature you control with power 2 or less enters, you may discard a card. If you do, draw a card. Do
// this only once each turn.", without its menace.
func irreverentGremlin() *model.OracleCard {
	small := model.ObjectFilter{
		Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You(), Another: true,
		Where: func(_ model.View, o model.Object) bool { return o.Power <= 2 },
	}
	discard := model.Do(func(ctx model.Ctx) {
		ctx.Discard(model.Discarding{N: 1}, ctx.You())
		ctx.Draw(1, ctx.You())
	}).MayOnceEachTurn(model.Purpose{Action: model.ActionDiscard}, func(v model.View) bool { return len(v.Hand(v.You(), model.ObjectFilter{})) > 0 })
	return model.Permanent(model.CopiableValues{
		Name: "Irreverent Gremlin", Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 2,
		Abilities: []model.Ability{model.Whenever(model.Enters(model.A(small)), discard)},
	})
}

// TestRule603_2h_AnActionThatCantBeTakenIsNotTaken checks "Do this only once each turn" (Irreverent Gremlin): resolving with an empty hand, the ability asks
// nothing and its controller has not taken the action, so it triggers again and offers it once they can; once they have, it triggers no more that turn.
func TestRule603_2h_AnActionThatCantBeTakenIsNotTaken(t *testing.T) {
	t.Parallel()

	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Irreverent Gremlin"}, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"},
		engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, irreverentGremlin())}, s)
	castBears := func() {
		t.Helper()
		bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		if err := g.CastSpell(0, bears, engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
		}
		passAll(t, g)
	}
	castBears()
	mustResolveStack(t, g)
	engine.PutInHand(g, 0, "Island", "Island")

	castBears()
	mustResolveStack(t, g)
	castBears()

	if got := len(g.Stack()); got != 0 {
		t.Errorf("abilities on the stack once the action was taken = %d, want none: it doesn't trigger (603.2h)", got)
	}
	if got := len(g.Graveyard(0)); got != 1 {
		t.Errorf("cards discarded = %d, want 1", got)
	}
}
