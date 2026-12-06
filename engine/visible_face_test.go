package engine_test

// The face that is up is the object the layers start from (613.1, 712.6): what reads an object reads that face, never its card's front face.

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	plainFront = "Test Plain Front"
	pulseBack  = "Test Pulse Back"
)

// testPulseDFC is a modal double-faced card whose front face has no ability and whose back face is a creature
// reading "Whenever another creature you control leaves the battlefield, you gain 1 life."
func testPulseDFC() *model.OracleCard {
	front := model.Permanent(model.CopiableValues{
		Name: plainFront, ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
	})
	another := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.ControllerYou, Another: true}
	back := model.Permanent(model.CopiableValues{
		Name: pulseBack, ManaCost: model.ManaCost{Generic: 2}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Triggered: []model.TriggeredAbility{model.Whenever(model.LeavesTheBattlefield(another), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
	})
	return model.ModalDFC(front, back)
}

// TestRule712_6e_ATriggeredAbilityOfTheBackFaceTriggersOnceItIsUp checks 712.6e, 603.2: a modal double-faced permanent with its back face up has that face's
// triggered abilities, though its front face has none.
func TestRule712_6e_ATriggeredAbilityOfTheBackFaceTriggersOnceItIsUp(t *testing.T) {
	t.Parallel()

	g := mustNewMDFCGame(t, testPulseDFC())
	id := engine.PutInHand(g, 0, plainFront)[0]
	engine.AddMana(g, 0, engine.ColorRed)
	engine.AddMana(g, 0, engine.ColorRed)
	if err := g.CastSpell(0, id, engine.CastChoices{Way: engine.CastWay{As: pulseBack}}); err != nil {
		t.Fatalf("CastSpell(as the back face) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	life := g.Life(0)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.ExilePermanent(g, bears)
	g.PassPriority() // the trigger goes on the stack
	mustResolveStack(t, g)
	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}
