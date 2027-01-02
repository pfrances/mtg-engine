package engine_test

// The face that is up is the object the layers start from (613.1, 712.6): what reads an object reads that face, never its card's front face.

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const (
	plainFront = "Test Plain Front"
	pulseBack  = "Test Pulse Back"
)

// testPulseDoubleFaced is a modal double-faced card whose front face has no ability and whose back face is a creature
// reading "Whenever another creature you control leaves the battlefield, you gain 1 life" (603.2).
func testPulseDoubleFaced() *model.OracleCard {
	front := model.Permanent(model.CopiableValues{
		Name: plainFront, ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
	})
	another := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You(), Another: true}
	back := model.Permanent(model.CopiableValues{
		Name: pulseBack, ManaCost: model.ManaCost{Generic: 2}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.Whenever(model.LeavesTheBattlefield(model.A(another)), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })),
		},
	})
	return model.ModalDoubleFaced(front, back)
}

// TestRule712_6e_ATriggeredAbilityOfTheBackFaceTriggersOnceItIsUp checks 712.6e, 603.2: a modal double-faced permanent with its back face up has that face's
// triggered abilities, though its front face has none.
func TestRule712_6e_ATriggeredAbilityOfTheBackFaceTriggersOnceItIsUp(t *testing.T) {
	t.Parallel()

	g := mustNewModalDoubleFacedGame(t, testPulseDoubleFaced())
	id := engine.PutInHand(g, 0, plainFront)[0]
	engine.AddMana(g, 0, model.ColorRed)
	engine.AddMana(g, 0, model.ColorRed)
	if err := g.CastSpell(0, id, engine.CastChoices{Way: spellcast.Way{Form: model.FormBackFace}}); err != nil {
		t.Fatalf("CastSpell(as the back face) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	life := g.Life(0)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.ExilePermanent(g, bears)
	mustPass(t, g, 0) // the trigger goes on the stack
	mustResolveStack(t, g)
	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule118_8_TheAdditionalCostIsTheOneOfTheFaceCast checks 118.8, 712.8c: the back face of a modal double-faced card that has an additional cost, to sacrifice a creature,
// is cast with it, and the front face, which has none, is cast without.
func TestRule118_8_TheAdditionalCostIsTheOneOfTheFaceCast(t *testing.T) {
	t.Parallel()

	const front, back = "Test Free Front", "Test Sacrifice Back"
	sacrifice := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	card := model.ModalDoubleFaced(
		model.Permanent(model.CopiableValues{Name: front, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1}),
		model.Permanent(model.CopiableValues{
			Name: back, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
			AdditionalCost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &sacrifice}},
		}),
	)
	g := mustNewModalDoubleFacedGame(t, card)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	id := engine.PutInHand(g, 0, front)[0]
	asBack := engine.CastChoices{Way: spellcast.Way{Form: model.FormBackFace}}

	if got := g.CastOptions(0, id, engine.CastChoices{}).Paid; len(got) != 0 {
		t.Errorf("CastOptions(front face).Paid = %v, want none", got)
	}
	if got := g.CastOptions(0, id, asBack).Paid; len(got) != 1 || got[0] != mine {
		t.Errorf("CastOptions(back face).Paid = %v, want only the creature player 0 controls", got)
	}
	if err := g.CastSpell(0, id, asBack); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Errorf("CastSpell(back face, nothing to sacrifice) = %v, want %v", err, engine.ErrIllegalPaid)
	}
	asBack.Paid = []model.ObjectID{mine}
	if err := g.CastSpell(0, id, asBack); err != nil {
		t.Fatalf("CastSpell(back face, sacrificing a creature) returned unexpected error: %v", err)
	}
	if onBattlefield(g, 0, "Grizzly Bears") {
		t.Errorf("Permanents(0) = %v, want the Bears sacrificed", names(g, g.Permanents(0)))
	}
}
