package engine_test

// Transforming a permanent (701.27): a double-faced permanent turns over to its other face and stays the same object (712.15).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	moonlitScout  = "Test Moonlit Scout"
	moonlitHunter = "Test Moonlit Hunter"
)

// transformThis is "Transform this permanent."
var transformThis = model.Do(func(ctx model.Ctx) { ctx.Transform(ctx.Source()) })

// testTransformingDFC is a nonmodal double-faced card: a 1/1 creature with "{0}: Transform this permanent" whose back face, a 2/2 creature
// of the same ability, also has "Creatures you control get +1/+1."
func testTransformingDFC() *model.OracleCard {
	front := model.Permanent(model.CopiableValues{
		Name: moonlitScout, ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Activated: []model.ActivatedAbility{{Effect: transformThis}},
	})
	back := model.Permanent(model.CopiableValues{
		Name: moonlitHunter, Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 2, ColorIndicator: model.NewColors(model.ColorGreen),
		Activated: []model.ActivatedAbility{{Effect: transformThis}},
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(v model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Controller == v.You() && o.Types.Has(model.CardTypeCreature)
			},
			ModifyPT: model.PT{Power: 1, Toughness: 1},
		}}},
	})
	return model.NonmodalDFC(front, back)
}

func mustActivateTransform(t *testing.T, g *engine.Game, id engine.ObjectID) {
	t.Helper()

	if err := g.ActivateAbility(0, id, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(%s) returned unexpected error: %v", g.Name(id), err)
	}
	mustResolveStack(t, g)
}

// TestRule701_27c_ATransformedPermanentIsTheSameObject checks 701.27a, 701.27c, 712.15: the permanent turns over to its back face and stays the one object,
// keeping its counters, its tapped status and the damage marked on it, and it turns back to its front face.
func TestRule701_27c_ATransformedPermanentIsTheSameObject(t *testing.T) {
	t.Parallel()

	g := mustNewMDFCGame(t, testTransformingDFC())
	id := engine.PutOntoBattlefield(g, 0, moonlitScout)
	engine.PutCounters(g, id, engine.CounterKindPlusOnePlusOne, 1)
	engine.Tap(g, id)
	mustActivateTransform(t, g, id)

	if got := g.Name(id); got != moonlitHunter {
		t.Fatalf("Name after transforming = %q, want %q: the same object, with its back face up", got, moonlitHunter)
	}
	if got := g.Power(id); got != 4 { // 2, +1/+1 counter and its own +1/+1
		t.Errorf("Power = %d, want 4", got)
	}
	if got := g.Counters(id, engine.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Counters = %d, want 1: it isn't a new object (701.27c)", got)
	}
	if tapped, _ := g.IsTapped(id); !tapped {
		t.Error("IsTapped = false, want it still tapped")
	}
	if got := g.Permanents(0); len(got) != 1 || got[0] != id {
		t.Errorf("Permanents(0) = %v, want only %d", got, id)
	}

	mustActivateTransform(t, g, id)
	if got := g.Name(id); got != moonlitScout {
		t.Errorf("Name after transforming again = %q, want %q", got, moonlitScout)
	}
}
