package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule113_6p_AnEmblemsActivatedAbilityIsActivatedFromTheCommandZone checks 113.6p, 114.4 and 113.7: the ability of Karn's emblem is offered to the player who got it,
// and, activated by tapping their Lightning Greaves, goes on the stack with the emblem as its source and deals the emblem's 1 damage.
func TestRule113_6p_AnEmblemsActivatedAbilityIsActivatedFromTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustEmblemGame(t, karn())
	emblem := mustGetKarnEmblem(t, g)
	greaves := engine.PutOntoBattlefield(g, 0, "Lightning Greaves")

	if got := offered(g, 0, emblem); len(got) != 1 || !got[0].Payable {
		t.Fatalf("Actions(0) offers %v for the emblem, want its ability, payable", got)
	}
	mustActivateEmblem(t, g, emblem, greaves, model.TargetPlayer(1))

	if o, _ := g.Object(greaves); !o.Tapped {
		t.Error("Lightning Greaves is untapped, want it tapped to pay")
	}
	if stack := g.Stack(); len(stack) != 1 || g.Source(stack[0]) != emblem {
		t.Fatalf("Stack() = %v, want the ability of the emblem %d", stack, emblem)
	}
	resolveStack(t, g)
	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
}

// TestRule602_2_OnlyTheEmblemsControllerActivatesItsAbility checks 602.2 and 114.2: player 1, with priority and an artifact of their own, isn't offered the ability
// of player 0's emblem and can't activate it.
func TestRule602_2_OnlyTheEmblemsControllerActivatesItsAbility(t *testing.T) {
	t.Parallel()

	g := mustEmblemGame(t, karn())
	emblem := mustGetKarnEmblem(t, g)
	engine.PutOntoBattlefield(g, 1, "Lightning Greaves")
	mustPass(t, g, 0)

	if got := offered(g, 1, emblem); len(got) != 0 {
		t.Errorf("Actions(1) offers %v for the emblem of player 0, want nothing", got)
	}
	err := g.ActivateAbility(1, emblem, 0, engine.CastChoices{Targets: oneEach(model.TargetPlayer(0))})
	if !errors.Is(err, engine.ErrNoSuchPermanent) {
		t.Errorf("ActivateAbility(1, emblem) error = %v, want %v", err, engine.ErrNoSuchPermanent)
	}
}

// TestRule302_6_AnArtifactCreatureThatCameInThisTurnPaysTheEmblemsCost checks 302.6: "Tap an untapped artifact you control" isn't a cost with {T}, so summoning sickness
// doesn't keep Darksteel Myr from paying it.
func TestRule302_6_AnArtifactCreatureThatCameInThisTurnPaysTheEmblemsCost(t *testing.T) {
	t.Parallel()

	g := mustEmblemGame(t, karn())
	emblem := mustGetKarnEmblem(t, g)
	myr := engine.PutOntoBattlefield(g, 0, "Darksteel Myr")

	mustActivateEmblem(t, g, emblem, myr, model.TargetPlayer(1))

	if o, _ := g.Object(myr); !o.Tapped {
		t.Error("Darksteel Myr is untapped, want it tapped to pay")
	}
}

// TestRule602_2b_SuppressionFieldTaxesAnEmblemsAbility checks 602.2b and 601.2f: Suppression Field, which says nothing of whose abilities cost {2} more, covers the emblem's.
func TestRule602_2b_SuppressionFieldTaxesAnEmblemsAbility(t *testing.T) {
	t.Parallel()

	g := mustEmblemGame(t, karn())
	emblem := mustGetKarnEmblem(t, g)
	engine.PutOntoBattlefield(g, 0, "Lightning Greaves")
	engine.PutOntoBattlefield(g, 1, suppressionField)

	got := offered(g, 0, emblem)[0]
	if got.Cost.Mana.Generic != 2 || got.Payable {
		t.Errorf("Actions(0) offers the ability at %+v, payable %t; want {2} more, unpayable with Lightning Greaves tapped for the cost and no other mana", got.Cost.Mana, got.Payable)
	}
}

// karn is Karn, Living Legacy: "−7: You get an emblem with "Tap an untapped artifact you control: This emblem deals 1 damage to any target."".
func karn() *model.OracleCard {
	artifact := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}
	return emblemWalker("Karn, Living Legacy", "Tap an untapped artifact you control: This emblem deals 1 damage to any target.", 7,
		model.ActivatedAbility{Cost: model.Cost{TapUntapped: model.NamedCost{N: 1, Filter: &artifact}}, Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
			ctx.Damage(ctx.Source(), 1, targets...)
		})})
}

// mustGetKarnEmblem has player 0 activate the −7 of a Karn, Living Legacy with 7 loyalty and returns the emblem it gives them.
func mustGetKarnEmblem(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	mustGetEmblem(t, g, "Karn, Living Legacy", 7)
	emblems := g.CommandZone(0)
	if len(emblems) != 1 {
		t.Fatalf("CommandZone(0) = %v, want the emblem", emblems)
	}
	return emblems[0]
}

// mustActivateEmblem has player 0 activate the ability of the emblem at the target, tapping the artifact.
func mustActivateEmblem(t *testing.T, g *engine.Game, emblem, artifact model.ObjectID, target model.Target) {
	t.Helper()

	if err := g.ActivateAbility(0, emblem, 0, engine.CastChoices{Targets: oneEach(target), Paid: []model.ObjectID{artifact}}); err != nil {
		t.Fatalf("ActivateAbility(0, emblem) returned unexpected error: %v", err)
	}
}
