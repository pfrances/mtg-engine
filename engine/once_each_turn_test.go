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
		Chooser: picker{pick: func(_ *engine.Game, c choices.Choice) []int {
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
