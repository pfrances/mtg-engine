package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule701_15b_AGoadedCreatureAttacksAPlayerOtherThanTheGoader checks 701.15b, 508.1d: player 0 goads player 1's Grizzly Bears, which on player 1's turn must attack player 2:
// not stay back, not attack player 0, and not attack the Liliana, the Last Hope of player 2, a planeswalker being no player.
func TestRule701_15b_AGoadedCreatureAttacksAPlayerOtherThanTheGoader(t *testing.T) {
	t.Parallel()

	liliana := permanentOfPlayer(2, "Liliana, the Last Hope")
	liliana.Counters = model.Counters{}.With(model.CounterKindLoyalty, 3)
	g := mustStartAt(t, engine.Config{}, goadStart(3, permanentOfPlayer(1, "Grizzly Bears"), liliana))
	bears, walker := model.ObjectID(1), model.ObjectID(2)
	mustGoad(t, g)
	mustReachTheNextDeclareAttackers(t, g, 4)

	if !g.MustAttack(bears) {
		t.Error("MustAttack(goaded Grizzly Bears) = false, want true")
	}
	if got, want := g.AttackOptions(1), []model.Attack{{Attacker: bears, Defender: 2}}; !slices.Equal(got, want) {
		t.Errorf("AttackOptions(1) = %+v, want %+v", got, want)
	}
	for _, attacks := range [][]model.Attack{nil, {{Attacker: bears, Defender: 0}}, {{Attacker: bears, Defender: 2, Planeswalker: walker}}} {
		if err := g.DeclareAttackers(1, attacks); !errors.Is(err, engine.ErrUnobeyedRequirement) {
			t.Errorf("DeclareAttackers(1, %+v) = %v, want ErrUnobeyedRequirement", attacks, err)
		}
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 2})
}

// TestRule701_15b_AGoadedCreatureWithOnlyTheGoaderToAttackAttacks checks 701.15b: in a two-player game the goaded Grizzly Bears can attack no player but the goader, so attacks,
// the goader or their planeswalker, each obeying "attacks each combat if able" alone.
func TestRule701_15b_AGoadedCreatureWithOnlyTheGoaderToAttackAttacks(t *testing.T) {
	t.Parallel()

	liliana := permanentOfPlayer(0, "Liliana, the Last Hope")
	liliana.Counters = model.Counters{}.With(model.CounterKindLoyalty, 3)
	g := mustStartAt(t, engine.Config{}, goadStart(2, permanentOfPlayer(1, "Grizzly Bears"), liliana))
	bears, walker := model.ObjectID(1), model.ObjectID(2)
	mustGoad(t, g)
	mustReachTheNextDeclareAttackers(t, g, 4)

	want := []model.Attack{{Attacker: bears, Defender: 0}, {Attacker: bears, Defender: 0, Planeswalker: walker}}
	if got := g.AttackOptions(1); !slices.Equal(got, want) {
		t.Errorf("AttackOptions(1) = %+v, want %+v", got, want)
	}
	if err := g.DeclareAttackers(1, nil); !errors.Is(err, engine.ErrUnobeyedRequirement) {
		t.Errorf("DeclareAttackers(1, nothing) = %v, want ErrUnobeyedRequirement", err)
	}
	mustDeclareAttackers(t, g, want[1])
}

// TestRule701_15c_ACreatureGoadedByTwoPlayersAttacksOneWhoDidNotGoadIt checks 701.15c, 508.1d: in a game of four players, players 2 and 0 each goad player 1's Grizzly Bears,
// which has four requirements: player 3 is the one player it can attack and obey them all.
func TestRule701_15c_ACreatureGoadedByTwoPlayersAttacksOneWhoDidNotGoadIt(t *testing.T) {
	t.Parallel()

	s := goadStart(4, permanentOfPlayer(1, "Grizzly Bears"))
	s.Active = 2
	g := mustStartAt(t, engine.Config{}, s)
	bears := model.ObjectID(1)
	mustGoad(t, g) // player 2, turn 3
	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	mustGoad(t, g) // player 0
	mustReachTheNextDeclareAttackers(t, g, 6)

	for _, attacks := range [][]model.Attack{nil, {{Attacker: bears, Defender: 0}}, {{Attacker: bears, Defender: 2}}} {
		if err := g.DeclareAttackers(1, attacks); !errors.Is(err, engine.ErrUnobeyedRequirement) {
			t.Errorf("DeclareAttackers(1, %+v) = %v, want ErrUnobeyedRequirement", attacks, err)
		}
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 3})
}

// TestRule701_15c_ACreatureGoadedByBothItsOpponentsAttacksEither checks 701.15c, 508.1d: in a game of three players, players 2 and 0 each goad player 1's Grizzly Bears:
// attacking either obeys three of the four requirements, the most it can, so both are legal, and staying back isn't.
func TestRule701_15c_ACreatureGoadedByBothItsOpponentsAttacksEither(t *testing.T) {
	t.Parallel()

	s := goadStart(3, permanentOfPlayer(1, "Grizzly Bears"))
	s.Active = 2
	g := mustStartAt(t, engine.Config{}, s)
	bears := model.ObjectID(1)
	mustGoad(t, g) // player 2, turn 3
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	mustGoad(t, g) // player 0
	mustReachTheNextDeclareAttackers(t, g, 5)

	want := []model.Attack{{Attacker: bears, Defender: 2}, {Attacker: bears, Defender: 0}}
	if got := g.AttackOptions(1); !slices.Equal(got, want) {
		t.Errorf("AttackOptions(1) = %+v, want %+v", got, want)
	}
	if err := g.DeclareAttackers(1, nil); !errors.Is(err, engine.ErrUnobeyedRequirement) {
		t.Errorf("DeclareAttackers(1, nothing) = %v, want ErrUnobeyedRequirement", err)
	}
	mustDeclareAttackers(t, g, want[1])
}

// TestRule701_15d_AGoadAgainByTheSamePlayerAddsNoRequirement checks 701.15d, 508.1d: in a game of three players, player 2 goads player 1's Grizzly Bears once and player 0 goads it twice.
// Attacking either still obeys three requirements, as if each had goaded it once: a second pair for player 0 would have the Bears attack player 2 alone.
func TestRule701_15d_AGoadAgainByTheSamePlayerAddsNoRequirement(t *testing.T) {
	t.Parallel()

	s := goadStart(3, permanentOfPlayer(1, "Grizzly Bears"))
	s.Active = 2
	g := mustStartAt(t, engine.Config{}, s)
	bears := model.ObjectID(1)
	mustGoad(t, g) // player 2, turn 3
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	mustGoad(t, g) // player 0
	mustGoad(t, g)
	mustReachTheNextDeclareAttackers(t, g, 5)

	if got, want := g.AttackOptions(1), []model.Attack{{Attacker: bears, Defender: 2}, {Attacker: bears, Defender: 0}}; !slices.Equal(got, want) {
		t.Errorf("AttackOptions(1) = %+v, want %+v", got, want)
	}
}

// TestRule701_15a_AGoadedCreatureIsAskedNothingOnceTheGoadersNextTurnBegins checks 701.15a: the Grizzly Bears player 0 goads may stay back on player 1's turn after player 0's next one.
func TestRule701_15a_AGoadedCreatureIsAskedNothingOnceTheGoadersNextTurnBegins(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, goadStart(2, permanentOfPlayer(1, "Grizzly Bears")))
	bears := model.ObjectID(1)
	mustGoad(t, g)
	mustReachTheNextDeclareAttackers(t, g, 4)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0})
	mustReachTheNextDeclareAttackers(t, g, 6)

	mustDeclareAttackers(t, g)
}

// TestRule508_1c_AGoadedCreatureThatCantAttackStaysBack checks 508.1c, 508.1d, 702.3b: a goaded Wall of Omens has defender, so it obeys no requirement and is asked none.
func TestRule508_1c_AGoadedCreatureThatCantAttackStaysBack(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, goadStart(2, permanentOfPlayer(1, "Wall of Omens"), permanentOfPlayer(1, "Grizzly Bears")))
	wall, bears := model.ObjectID(1), model.ObjectID(2)
	mustGoad(t, g)
	mustReachTheNextDeclareAttackers(t, g, 4)

	if g.MustAttack(wall) {
		t.Error("MustAttack(goaded Wall of Omens) = true, want false")
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0})
}

// TestRule701_15b_AttackingTheGoadersPlaneswalkerObeysNoMoreThanAttackingThem checks 701.15b: player 1 goads player 0's Grizzly Bears, which may attack player 1
// or their Liliana, the Last Hope alike, as a planeswalker is no player other than the goader.
func TestRule701_15b_AttackingTheGoadersPlaneswalkerObeysNoMoreThanAttackingThem(t *testing.T) {
	t.Parallel()

	liliana := permanentOfPlayer(1, "Liliana, the Last Hope")
	liliana.Counters = model.Counters{}.With(model.CounterKindLoyalty, 3)
	s := goadStart(2, permanentOfPlayer(0, "Grizzly Bears"), liliana)
	s.Active = 1
	g := mustStartAt(t, engine.Config{}, s)
	bears, walker := model.ObjectID(1), model.ObjectID(2)
	mustGoad(t, g)
	mustReachTheNextDeclareAttackers(t, g, 4)

	want := []model.Attack{{Attacker: bears, Defender: 1}, {Attacker: bears, Defender: 1, Planeswalker: walker}}
	if got := g.AttackOptions(0); !slices.Equal(got, want) {
		t.Errorf("AttackOptions(0) = %+v, want %+v", got, want)
	}
}

// TestRule400_7_AGoadedCreatureThatHasLeftIsNotGoaded checks 400.7, 701.15b: Rout destroys the Grizzly Bears Disrupt Decorum goaded along with a Darksteel Myr, which
// is indestructible and keeps the goading going; the Grizzly Bears are no longer goaded.
func TestRule400_7_AGoadedCreatureThatHasLeftIsNotGoaded(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, goadStart(2, permanentOfPlayer(1, "Grizzly Bears"), permanentOfPlayer(1, "Darksteel Myr")))
	bears := g.Permanents(1)[0]
	mustGoad(t, g)
	if !g.IsGoaded(bears) {
		t.Fatal("IsGoaded(Grizzly Bears) = false after Disrupt Decorum, want true")
	}

	mustCastWith(t, g, 0, "Rout", engine.CastChoices{}, model.ColorWhite, model.ColorWhite, model.ColorWhite, model.ColorWhite, model.ColorWhite)
	passAll(t, g)

	if myr := g.Permanents(1)[0]; !g.IsGoaded(myr) {
		t.Errorf("IsGoaded(%s) = false after Rout, want true", g.Name(myr))
	}
	if g.IsGoaded(bears) {
		t.Error("IsGoaded(Grizzly Bears) = true once they are destroyed, want false")
	}
}

// TestRule608_2h_AGoadedCreatureThatLeftTheBattlefieldWasGoaded checks 608.2h, 701.15b: player 0 goads player 1's Grizzly Bears, then a spell of the test's own destroys it
// with player 0's Hill Giant, which isn't goaded. The spell reads of each what it was as it left.
func TestRule608_2h_AGoadedCreatureThatLeftTheBattlefieldWasGoaded(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, goadStart(2, permanentOfPlayer(1, "Grizzly Bears"), permanentOfPlayer(0, "Hill Giant")))
	bears, giant := model.ObjectID(1), model.ObjectID(2)
	mustGoad(t, g)
	var bearsGoaded, giantGoaded bool
	mustCastTestSpell(t, g, model.Do(func(ctx model.Ctx) {
		ctx.Destroy(bears, giant)
		bearsGoaded, giantGoaded = ctx.Goaded(bears), ctx.Goaded(giant)
	}))
	resolveStack(t, g)

	if !bearsGoaded || giantGoaded {
		t.Errorf("Goaded(Grizzly Bears), Goaded(Hill Giant) once destroyed = %t, %t, want true, false", bearsGoaded, giantGoaded)
	}
}

// TestRule608_2h_ACreatureGoadedAsItLeftWithWhatGoadedItWasGoaded checks 608.2h, 603.10a: a permanent of the test's own says every creature is goaded, and a spell destroys it
// before the Grizzly Bears, both at once. The Grizzly Bears were goaded as they left, with the permanent still there.
func TestRule608_2h_ACreatureGoadedAsItLeftWithWhatGoadedItWasGoaded(t *testing.T) {
	t.Parallel()

	goader := model.Permanent(model.CopiableValues{Name: "Goader", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}, Mod: model.Goaded{}}}}}}})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, goader)},
		goadStart(2, permanentOfPlayer(0, "Goader"), permanentOfPlayer(1, "Grizzly Bears")))
	source, bears := model.ObjectID(1), model.ObjectID(2)
	var goaded bool
	mustCastTestSpell(t, g, model.Do(func(ctx model.Ctx) {
		ctx.Destroy(source, bears)
		goaded = ctx.Goaded(bears)
	}))
	resolveStack(t, g)

	if !goaded {
		t.Error("Goaded(Grizzly Bears) once destroyed with what goaded them = false, want true")
	}
}

// TestRule603_10a_AnAbilityThatLooksBackSeesAGoadedCreatureDie checks 603.10a: "Whenever a goaded creature dies this turn, you gain 1 life", of a spell of the test's own,
// triggers once as player 0's goaded Grizzly Bears of player 1 and their own Hill Giant, which isn't goaded, die.
func TestRule603_10a_AnAbilityThatLooksBackSeesAGoadedCreatureDie(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, goadStart(2, permanentOfPlayer(1, "Grizzly Bears"), permanentOfPlayer(0, "Hill Giant")))
	bears, giant := model.ObjectID(1), model.ObjectID(2)
	mustGoad(t, g)
	goaded := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Goaded: true}
	mustCastTestSpell(t, g, model.Do(func(ctx model.Ctx) {
		ctx.CreateDelayedTriggerThisTurn(model.Whenever(model.Dies(model.A(goaded)), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
		ctx.Destroy(bears, giant)
	}))
	resolveStack(t, g)

	if got := g.Life(0); got != 21 {
		t.Errorf("player 0's life = %d, want 21", got)
	}
}

// goadStart is a start of player 0's main phase, among players who each have a library to draw from, with the battlefield.
func goadStart(players int, battlefield ...engine.Permanent) engine.Start {
	s := startInMainPhase(battlefield...)
	for len(s.Players) < players {
		s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island", "Island")})
	}
	return s
}

// TestRule613_11_ACardThatReadsWhatIsGoadedWhereTheGameCantTellIsToldNo checks 613.11: which creatures are goaded is read from the rules in force, which are read after the layers.
// A card that reads it as the layers apply, or as a goading says which creatures it goads, would have the game read it without end: it is told no, and the checks of the cards tell of it.
func TestRule613_11_ACardThatReadsWhatIsGoadedWhereTheGameCantTellIsToldNo(t *testing.T) {
	t.Parallel()

	goaded := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Goaded: true}
	permanent := func(effect model.Continuous) *model.OracleCard {
		return model.Permanent(model.CopiableValues{Name: "Reader", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
			Abilities: []model.Ability{model.Static{Effect: effect}}})
	}
	tests := map[string]struct {
		reader *model.OracleCard
		// cast has player 0 cast the reader rather than start with it on the battlefield.
		cast       bool
		goad       bool
		wantGoaded bool
		wantPower  int // of player 1's Grizzly Bears
	}{
		"a value in the layers": {
			reader: permanent(model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
				Mods: []model.Mod{model.ModifyPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					return model.PT{Power: len(v.Permanents(goaded))}
				})}}}),
			goad: true, wantGoaded: true, wantPower: 2,
		},
		"a goading of the creatures that aren't goaded": {
			reader: permanent(model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.Goaded{}, Scope: model.Matching{Filter: model.ObjectFilter{
				Controller: model.AnOpponent(),
				Where:      func(v model.View, o model.Object) bool { return !v.Goaded(o.ID) },
			}}}}}),
			wantGoaded: true, wantPower: 2,
		},
		"a resolution's goading of the goaded creatures": {
			reader: model.Instant(model.CopiableValues{Name: "Reader", Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.Goaded{}, Scope: model.Matching{Filter: goaded}}}})
			})}}}),
			cast: true, wantPower: 2,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, checked := range []bool{true, false} {
				battlefield := []engine.Permanent{permanentOfPlayer(1, "Grizzly Bears")}
				if !tc.cast {
					battlefield = append(battlefield, permanentOfPlayer(0, "Reader"))
				}
				s := goadStart(2, battlefield...)
				if tc.cast {
					s.Players[0].Hand = []string{"Reader"}
				}
				told := 0
				g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, tc.reader), Checks: engine.Checks{Replay: true, Cards: checked, RecomputeEvery: 1, Report: func(error) { told++ }}}, s)
				bears := model.ObjectID(1)
				if tc.goad {
					mustGoad(t, g)
				}
				if tc.cast {
					mustCastWith(t, g, 0, "Reader", engine.CastChoices{})
					passAll(t, g)
				}

				if got := g.IsGoaded(bears); got != tc.wantGoaded {
					t.Errorf("IsGoaded(Grizzly Bears) = %t, want %t", got, tc.wantGoaded)
				}
				if got := g.Power(bears); got != tc.wantPower {
					t.Errorf("Power(Grizzly Bears) = %d, want %d", got, tc.wantPower)
				}
				if (told > 0) != checked {
					t.Errorf("the checks told %d times with the checks of the cards %t, want some only with them", told, checked)
				}
			}
		})
	}
}

// TestRule611_3a_OnlyTheConditionsOfTheRulesAskedForAreRead checks 611.3a, 613.11: which creatures are goaded reads the conditions of the goadings alone, so that a static ability
// that stops blocking while a creature is goaded reads that without the game reading it without end, and the checks of the cards tell nothing.
func TestRule611_3a_OnlyTheConditionsOfTheRulesAskedForAreRead(t *testing.T) {
	t.Parallel()

	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	goaded := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Goaded: true}
	reader := model.Permanent(model.CopiableValues{Name: "Reader", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Abilities: []model.Ability{model.Static{
		Condition: func(v model.View) bool { return len(v.Permanents(goaded)) > 0 },
		Effect:    model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: creatures}, Mod: model.CantBlock{}}}},
	}}})
	told := 0
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, reader), Checks: engine.Checks{Cards: true, Report: func(error) { told++ }}},
		goadStart(2, permanentOfPlayer(1, "Grizzly Bears"), permanentOfPlayer(0, "Reader")))
	mustGoad(t, g)

	if !g.IsGoaded(1) {
		t.Error("IsGoaded(Grizzly Bears) = false, want true")
	}
	if told > 0 {
		t.Errorf("the checks told %d times, want none", told)
	}
}

// permanentOfPlayer is the card as a permanent of player p's.
func permanentOfPlayer(p model.PlayerID, card string) engine.Permanent {
	return engine.Permanent{Card: card, Owner: p, EnteredUnder: p}
}

// mustGoad has the active player cast Disrupt Decorum, which goads every creature they don't control, and everyone let it resolve.
func mustGoad(t *testing.T, g *engine.Game) {
	t.Helper()

	mustCastWith(t, g, g.ActivePlayer(), "Disrupt Decorum", engine.CastChoices{}, model.ColorRed, model.ColorRed, model.ColorRed, model.ColorRed)
	passAll(t, g)
}

// mustReachTheNextDeclareAttackers plays on to the declare attackers step of the turn.
func mustReachTheNextDeclareAttackers(t *testing.T, g *engine.Game, turn int) {
	t.Helper()

	mustPassUntil(t, g, turn, model.StepPrecombatMain)
	mustReachDeclareAttackers(t, g)
}
