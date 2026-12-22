package engine_test

import (
	"slices"
	"strings"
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
// which loses three of its five loyalty counters: no damage is marked on it and it gets no -1/-1 counter, as a creature would, such as the Hill Giant blocked in the same combat.
func TestRule120_3c_DamageDealtToAPlaneswalkerThatIsntACreatureOnlyRemovesLoyaltyCounters(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, jaceBeleren())
	walker := putWalker(g, 1, jace, 5)
	giant, blocker := engine.PutOntoBattlefield(g, 0, "Hill Giant"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	bears, agent := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Blighted Agent")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 1}, engine.Attack{Attacker: bears, Defender: 1, Planeswalker: walker}, engine.Attack{Attacker: agent, Defender: 1, Planeswalker: walker})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blocker, Attacker: giant})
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

// TestRule120_3c_DamageDealtToAPermanentThatIsntAPlaneswalkerRemovesNoLoyaltyCounter checks 120.3c, 120.3e: Lightning Strike deals 3 damage to a Hill Giant that has a loyalty counter,
// which it still has as it last was.
func TestRule120_3c_DamageDealtToAPermanentThatIsntAPlaneswalkerRemovesNoLoyaltyCounter(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, lightningStrikeCard())
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	engine.PutCounters(g, giant, engine.CounterKindLoyalty, 1)

	mustCastWith(t, g, 0, lightningStrike, engine.CastChoices{Targets: oneEach(engine.TargetObject(giant))}, engine.ColorColorless, engine.ColorRed)
	resolveStack(t, g)

	if got := g.Counters(giant, engine.CounterKindLoyalty); got != 1 {
		t.Errorf("loyalty counters on Hill Giant as it last was = %d, want 1", got)
	}
}

const kaito = "Kaito, Bane of Nightmares"

// kaitoCard is Kaito, Bane of Nightmares, a planeswalker that is a 3/4 creature during its controller's turn while it has a loyalty counter.
//
// Left out: ninjutsu, hexproof, the Ninja subtype and its three loyalty abilities.
func kaitoCard() *model.OracleCard {
	return kaitoCardThatIsACreatureWhile(func(o model.Object) bool { return o.Counters.Of(model.CounterKindLoyalty) > 0 })
}

// kaitoCardThatIsACreatureWhile is [kaitoCard] with the condition, besides its controller's turn, under which it is a creature.
func kaitoCardThatIsACreatureWhile(creature func(o model.Object) bool) *model.OracleCard {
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
				Objects: model.Matching{Filter: model.ObjectFilter{This: true, Where: func(v model.View, o model.Object) bool {
					return o.Controller == v.Players()[0] && creature(o)
				}}},
				Mods: []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)}, model.SetPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 4})}},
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

const vizier = "Vizier of Remedies"

// vizierCard is Vizier of Remedies, which a test puts in the catalog.
//
// If one or more -1/-1 counters would be put on a creature you control, that many -1/-1 counters minus one are put on it instead.
func vizierCard() *model.OracleCard {
	const text = "If one or more -1/-1 counters would be put on a creature you control, that many -1/-1 counters minus one are put on it instead."
	return model.Permanent(model.CopiableValues{
		Name: vizier, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}}, Oracle: text,
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Cleric"), Power: 2, Toughness: 1,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedCounters]{
				Text: text,
				Applies: func(v model.View, e model.ProposedCounters) bool {
					if e.Object == 0 || e.Counters.Of(model.CounterKindMinusOneMinusOne) == 0 {
						return false
					}
					o := v.Object(e.Object)
					return o.Controller == v.You() && o.Types.Has(model.CardTypeCreature)
				},
				Modify: func(_ model.Replacing, e model.ProposedCounters) model.ProposedCounters {
					e.Counters = e.Counters.With(model.CounterKindMinusOneMinusOne, e.Counters.Of(model.CounterKindMinusOneMinusOne)-1)
					return e
				},
			}}}}},
		},
	})
}

// TestRule120_4c_CounterReplacementsSeeTheCreaturePlaneswalkerThatDamageTakesTheLastLoyaltyCounterOf checks 120.4c, 120.3c-e: Grizzly Bears and Blighted Agent block the Kaito with one loyalty counter
// player 0 controls, with Vizier of Remedies. Vizier takes one off the -1/-1 counters the Agent's damage would put on Kaito, a creature as that damage is processed,
// whichever blocker's damage takes the loyalty counter.
func TestRule120_4c_CounterReplacementsSeeTheCreaturePlaneswalkerThatDamageTakesTheLastLoyaltyCounterOf(t *testing.T) {
	t.Parallel()

	for _, blockers := range [][]string{{"Blighted Agent"}, {"Grizzly Bears", "Blighted Agent"}, {"Blighted Agent", "Grizzly Bears"}} {
		t.Run(strings.Join(blockers, " then "), func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 0, nil, kaitoCard(), vizierCard())
			engine.PutOntoBattlefield(g, 0, vizier)
			walker := attackWithKaitoBlockedBy(t, g, blockers)

			if got := g.Counters(walker, engine.CounterKindMinusOneMinusOne); got != 0 {
				t.Errorf("-1/-1 counters on Kaito as it last was = %d, want 0", got)
			}
		})
	}
}

// TestRule510_2_TheTypesOfARecipientAreThoseItHasBeforeAnyOfTheCombatDamageIsDealt checks 510.2, 120.3e: a Kaito that is a creature only while it has no -1/-1 counter
// is blocked by Blighted Agent then Grizzly Bears. The -1/-1 counter of the Agent's damage, dealt at once with the Bears', doesn't keep the latter from being marked on it.
func TestRule510_2_TheTypesOfARecipientAreThoseItHasBeforeAnyOfTheCombatDamageIsDealt(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, kaitoCardThatIsACreatureWhile(func(o model.Object) bool { return o.Counters.Of(model.CounterKindMinusOneMinusOne) == 0 }))
	walker := attackWithKaitoBlockedBy(t, g, []string{"Blighted Agent", "Grizzly Bears"})

	if got := g.Damage(walker); got != 2 {
		t.Errorf("damage on Kaito as it last was = %d, want 2", got)
	}
}

// attackWithKaitoBlockedBy has player 0, in their precombat main phase, attack player 1 with the Kaito they put onto the battlefield with one loyalty counter,
// which player 1 blocks with the named creatures, and plays on until combat damage has been dealt. It returns Kaito.
func attackWithKaitoBlockedBy(t *testing.T, g *engine.Game, blockers []string) engine.ObjectID {
	t.Helper()

	walker := putWalker(g, 0, kaito, 1)
	blocks := make([]engine.Block, len(blockers))
	for i, name := range blockers {
		blocks[i] = engine.Block{Blocker: engine.PutOntoBattlefield(g, 1, name), Attacker: walker}
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: walker, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, blocks...)
	mustPassUntil(t, g, 1, engine.StepEndOfCombat)
	return walker
}

// TestRule120_3_TheResultsOfDamageFollowFromWhatTheRecipientIsAsItIsDealt checks 120.3c-e, 510.2: the Kaito player 0 controls, a creature only while it has a loyalty counter, has one and attacks,
// and the damage its blockers deal takes it. It was a creature planeswalker as the damage was dealt, all of it at once, so the damage of each blocker is also marked on it, or puts -1/-1 counters on it
// from Blighted Agent, which has infect, whichever removes the counter.
func TestRule120_3_TheResultsOfDamageFollowFromWhatTheRecipientIsAsItIsDealt(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name                  string
		blockers              []string
		wantDamage, wantMinus int
	}{
		{"marked damage", []string{"Grizzly Bears"}, 2, 0},
		{"-1/-1 counters", []string{"Blighted Agent"}, 0, 1},
		{"marked damage before -1/-1 counters", []string{"Grizzly Bears", "Blighted Agent"}, 2, 1},
		{"-1/-1 counters before marked damage", []string{"Blighted Agent", "Grizzly Bears"}, 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 0, nil, kaitoCard())
			walker := attackWithKaitoBlockedBy(t, g, tc.blockers)

			if got := permanentNames(g, 0); slices.Contains(got, kaito) {
				t.Errorf("Permanents(0) = %q, want no Kaito, which has no loyalty counter left (704.5i)", got)
			}
			if got := g.Damage(walker); got != tc.wantDamage {
				t.Errorf("damage on Kaito as it last was = %d, want %d", got, tc.wantDamage)
			}
			if got := g.Counters(walker, engine.CounterKindMinusOneMinusOne); got != tc.wantMinus {
				t.Errorf("-1/-1 counters on Kaito as it last was = %d, want %d", got, tc.wantMinus)
			}
		})
	}
}
