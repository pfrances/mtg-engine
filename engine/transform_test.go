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

// transformThis is "Transform this permanent.".
func transformThis() model.Effect {
	return model.Do(func(ctx model.Ctx) { ctx.Transform(ctx.Source()) })
}

// testTransformingDFC is a nonmodal double-faced card: a 1/1 creature with "{0}: Transform this permanent" whose back face, a 2/2 creature
// of the same ability, also has "Creatures you control get +1/+1.".
func testTransformingDFC() *model.OracleCard {
	front := model.Permanent(model.CopiableValues{
		Name: moonlitScout, ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Activated: []model.ActivatedAbility{{Effect: transformThis()}},
	})
	back := model.Permanent(model.CopiableValues{
		Name: moonlitHunter, Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 2, ColorIndicator: model.NewColors(model.ColorGreen),
		Activated: []model.ActivatedAbility{{Effect: transformThis()}},
		Triggered: []model.TriggeredAbility{model.Whenever(model.TransformsInto(model.ObjectFilter{This: true}), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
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

// TestRule701_27c_OnlyTheFaceThatIsUpHasItsStaticAbilities checks 701.27c, 613.1, 604.2: the back face's "creatures you control get +1/+1" applies to the other creatures
// once it is up, and stops as it turns back to its front face, which has none.
func TestRule701_27c_OnlyTheFaceThatIsUpHasItsStaticAbilities(t *testing.T) {
	t.Parallel()

	g := mustNewMDFCGame(t, testTransformingDFC())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	id := engine.PutOntoBattlefield(g, 0, moonlitScout)
	if got := g.Power(bears); got != 2 {
		t.Fatalf("Power(Bears) = %d, want 2 while the front face is up", got)
	}
	mustActivateTransform(t, g, id)
	if got := g.Power(bears); got != 3 {
		t.Errorf("Power(Bears) = %d, want 3 with the back face up", got)
	}
	mustActivateTransform(t, g, id)
	if got := g.Power(bears); got != 2 {
		t.Errorf("Power(Bears) = %d, want 2 again with the front face up", got)
	}
}

// TestRule701_27d_ANonDoubleFacedPermanentDoesNotTransform checks 701.27d: an instruction to transform a permanent that isn't double-faced does nothing.
func TestRule701_27d_ANonDoubleFacedPermanentDoesNotTransform(t *testing.T) {
	t.Parallel()

	g := mustNewMDFCGame(t, testTransformingDFC())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	if got := engine.TransformPermanent(g, bears); len(got) != 0 {
		t.Errorf("Transform(Bears) = %v, want nothing transformed", got)
	}
	if got := g.Name(bears); got != "Grizzly Bears" {
		t.Errorf("Name = %q, want Grizzly Bears", got)
	}
}

// TestRule701_27e_AnInstantOrSorceryFaceIsNotTransformedInto checks 701.27e, 712.3: a modal double-faced permanent whose back face is a sorcery face doesn't transform.
func TestRule701_27e_AnInstantOrSorceryFaceIsNotTransformedInto(t *testing.T) {
	t.Parallel()

	g := mustNewMDFCGame(t, model.ModalDFC(
		model.Permanent(model.CopiableValues{Name: "Test Sorcery Back Front", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1}),
		model.Sorcery(model.CopiableValues{Name: "Test Sorcery Back"}, model.Do(func(model.Ctx) {})),
	))
	id := engine.PutOntoBattlefield(g, 0, "Test Sorcery Back Front")
	if got := engine.TransformPermanent(g, id); len(got) != 0 {
		t.Errorf("Transform = %v, want nothing transformed", got)
	}
	if got := g.Name(id); got != "Test Sorcery Back Front" {
		t.Errorf("Name = %q, want the front face still up", got)
	}
}

// TestRule701_27g_AnAbilityDoesNotTransformAPermanentThatTransformedSinceItWasPutOnTheStack checks 701.27g: two activations of "transform this permanent":
// the second, resolving first, turns it over, and the first is ignored, as it has transformed since.
func TestRule701_27g_AnAbilityDoesNotTransformAPermanentThatTransformedSinceItWasPutOnTheStack(t *testing.T) {
	t.Parallel()

	g := mustNewMDFCGame(t, testTransformingDFC())
	id := engine.PutOntoBattlefield(g, 0, moonlitScout)
	for range 2 {
		if err := g.ActivateAbility(0, id, 0, engine.CastChoices{}); err != nil {
			t.Fatalf("ActivateAbility returned unexpected error: %v", err)
		}
	}
	mustResolveStack(t, g)
	if got := g.Name(id); got != moonlitHunter {
		t.Errorf("Name = %q, want %q: the first ability did nothing (701.27g)", got, moonlitHunter)
	}
}

// TestRule701_27f_ATransformsIntoAbilityTriggersOnTheFaceItHasAfterwards checks 701.27f, 603.2: the back face's "whenever this permanent transforms" triggers as it turns over to it,
// and not as it turns back to the front face, which has no such ability.
func TestRule701_27f_ATransformsIntoAbilityTriggersOnTheFaceItHasAfterwards(t *testing.T) {
	t.Parallel()

	g := mustNewMDFCGame(t, testTransformingDFC())
	id := engine.PutOntoBattlefield(g, 0, moonlitScout)
	life := g.Life(0)
	mustActivateTransform(t, g, id)
	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) after transforming into the back face = %d, want %d", got, want)
	}
	mustActivateTransform(t, g, id)
	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) after transforming back = %d, want %d", got, want)
	}
}

// TestRule712_15_APermanentThatEnteredTransformedTurnsOverToItsFrontFace checks 712.15, 712.10, 701.27c, 202.3b: Luminous Phantom, which entered with its back face up,
// transforms to Lunarch Veteran, the same object, whose mana value is 1 either way.
func TestRule712_15_APermanentThatEnteredTransformedTurnsOverToItsFrontFace(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)
	id := lastIn(g.Permanents(0))
	if got := engine.TransformPermanent(g, id); len(got) != 1 {
		t.Fatalf("Transform(%s) = %v, want it transformed", g.Name(id), got)
	}
	if got := g.Name(id); got != lunarchVeteran {
		t.Errorf("Name = %q, want %q", got, lunarchVeteran)
	}
	if got := engine.ManaValue(g, id); got != 1 {
		t.Errorf("ManaValue = %d, want 1", got)
	}
}
