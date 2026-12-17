package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const lightningStrike = "Lightning Strike"

// lightningStrikeCard is Lightning Strike, which a test puts in the catalog.
//
// Lightning Strike deals 3 damage to any target.
func lightningStrikeCard() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: lightningStrike, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}},
		Oracle: "Lightning Strike deals 3 damage to any target.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 3, targets...) })},
		},
	})
}

// TestRule120_3c_DamageDealtToAPlaneswalkerRemovesThatManyLoyaltyCounters checks 120.3c, 120.3a: player 0's Lightning Strike deals 3 damage to the Jace Beleren player 1 controls,
// which has five loyalty counters and so keeps two; it doesn't make player 1 lose life, as damage dealt to a planeswalker isn't dealt to its controller.
func TestRule120_3c_DamageDealtToAPlaneswalkerRemovesThatManyLoyaltyCounters(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, jaceBeleren(), lightningStrikeCard())
	walker := putWalker(g, 1, jace, 5)

	mustCastWith(t, g, 0, lightningStrike, engine.CastChoices{Targets: oneEach(engine.TargetObject(walker))}, engine.ColorColorless, engine.ColorRed)
	resolveStack(t, g)

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 2 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 2", got)
	}
	for p, want := range []int{40, 40, 40, 40} {
		if got := g.Life(engine.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule120_3c_DamageDealtToAPlaneswalkerThatIsntACreatureOnlyRemovesLoyaltyCounters checks 120.3c-e: Grizzly Bears and Blighted Agent, which has infect, deal 2 and 1 combat damage to Jace Beleren,
// which loses three of its five loyalty counters: no damage is marked on it and it gets no -1/-1 counter, as a creature would.
func TestRule120_3c_DamageDealtToAPlaneswalkerThatIsntACreatureOnlyRemovesLoyaltyCounters(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, jaceBeleren())
	walker := putWalker(g, 1, jace, 5)
	bears, agent := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Blighted Agent")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1, Planeswalker: walker}, engine.Attack{Attacker: agent, Defender: 1, Planeswalker: walker})
	mustPassUntil(t, g, 1, engine.StepEndOfCombat)

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 2 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 2", got)
	}
	if got := g.Counters(walker, engine.CounterKindMinusOneMinusOne); got != 0 {
		t.Errorf("-1/-1 counters on Jace Beleren = %d, want 0", got)
	}
	if got := g.Damage(walker); got != 0 {
		t.Errorf("damage on Jace Beleren = %d, want 0", got)
	}
}

const kaito = "Kaito, Bane of Nightmares"

// kaitoCard is Kaito, Bane of Nightmares, a planeswalker that is a 3/4 creature during its controller's turn.
//
// Left out: ninjutsu, hexproof, the Ninja subtype, the condition that it has a loyalty counter, and its three loyalty abilities.
func kaitoCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: kaito, ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 1, model.ColorBlack: 1}},
		Oracle: "Ninjutsu {1}{U}{B} ({1}{U}{B}, Return an unblocked attacker you control to hand: Put this card onto the battlefield from your hand tapped and attacking.)\n" +
			"During your turn, as long as Kaito has one or more loyalty counters on him, he's a 3/4 Ninja creature and has hexproof.\n" +
			"+1: You get an emblem with \"Ninjas you control get +1/+1.\"\n" +
			"0: Surveil 2. Then draw a card for each opponent who lost life this turn.\n" +
			"−2: Tap target creature. Put two stun counters on it.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker), Subtypes: model.ListOf("Kaito"), Loyalty: 4,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{This: true, Where: func(v model.View, o model.Object) bool { return o.Controller == v.Players()[0] }}},
				Mods:    []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)}, model.SetPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 4})}},
			}},
		},
	})
}

// TestRule120_3c_DamageDealtToACreaturePlaneswalkerRemovesLoyaltyCountersAndIsMarkedOnIt checks 120.3c, 120.3e: player 1's Lightning Strike deals 3 damage to the Kaito player 0 controls
// during their turn, a 3/4 creature with four loyalty counters: it loses three of them, and 3 damage is marked on it, which doesn't destroy it.
func TestRule120_3c_DamageDealtToACreaturePlaneswalkerRemovesLoyaltyCountersAndIsMarkedOnIt(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, kaitoCard(), lightningStrikeCard())
	walker := putWalker(g, 0, kaito, 4)

	g.PassPriority() // player 0, whose turn it is, passes priority to player 1
	mustCastWith(t, g, 1, lightningStrike, engine.CastChoices{Targets: oneEach(engine.TargetObject(walker))}, engine.ColorColorless, engine.ColorRed)
	resolveStack(t, g)

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 1 {
		t.Errorf("loyalty counters on Kaito = %d, want 1", got)
	}
	if got := g.Damage(walker); got != 3 {
		t.Errorf("damage on Kaito = %d, want 3", got)
	}
	if got := permanentNames(g, 0); !slices.Contains(got, kaito) {
		t.Errorf("Permanents(0) = %q, want Kaito, which has 3 damage and 1 loyalty counter left", got)
	}
}
