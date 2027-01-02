package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// hungryStart is player 0's declare attackers step with Galactus, the other players at the life totals given, player 1 having a planeswalker, and the permanents.
func hungryStart(life1, life2 int, permanents ...string) engine.Start {
	battlefield := permanentsNamed(append([]string{"Galactus, Devourer of Worlds"}, permanents...)...)
	walker := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 3)}
	s := threePlayers(append(battlefield, walker)...)
	s.Step = model.StepDeclareAttackers
	s.Players[0].Life, s.Players[1].Life, s.Players[2].Life = 40, life1, life2
	return s
}

// TestGalactusExilesATargetPermanentAsItEnters checks "When Galactus enters, exile target permanent." and "Flying, trample, indestructible".
func TestGalactusExilesATargetPermanentAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Sol Ring"}, mainPhase([]string{"Galactus, Devourer of Worlds"}, with(forests(10), "Sol Ring")...))
	mustCastFromHandAndResolve(t, g)

	if n := countNamed(g, 0, "Sol Ring"); n != 0 {
		t.Errorf("Sol Ring is on the battlefield %d times, want it exiled", n)
	}
	o := mustPermanentNamed(t, g, 0, "Galactus, Devourer of Worlds")
	for _, k := range []model.Keyword{model.KeywordFlying, model.KeywordTrample, model.KeywordIndestructible} {
		if !o.Keywords.Has(k) {
			t.Errorf("Galactus lacks the keyword %v", k)
		}
	}
}

// TestGalactusAttacksAnOpponentWithTheMostLife checks "Galactus attacks an opponent with the most life among your opponents each combat if able": you, who have
// more, aren't one of them, and a planeswalker of theirs isn't one either.
func TestGalactusAttacksAnOpponentWithTheMostLife(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name         string
		life1, life2 int
		attacked     model.PlayerID // 0 attacks nothing
		walker       bool
		legal        bool
	}{
		{name: "the_one_with_the_most", life1: 20, life2: 30, attacked: 2, legal: true},
		{name: "another_one", life1: 20, life2: 30, attacked: 1},
		{name: "nobody", life1: 20, life2: 30},
		{name: "one_of_those_tied", life1: 30, life2: 30, attacked: 1, legal: true},
		{name: "a_planeswalker_of_the_one_with_the_most", life1: 30, life2: 20, attacked: 1, walker: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, hungryStart(tc.life1, tc.life2))
			var attacks []model.Attack
			if tc.attacked != 0 {
				a := model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Galactus, Devourer of Worlds").ID, Defender: tc.attacked}
				if tc.walker {
					a.Planeswalker = mustPermanentNamed(t, g, 1, "Liliana, the Last Hope").ID
				}
				attacks = append(attacks, a)
			}

			err := g.DeclareAttackers(0, attacks)
			if tc.legal && err != nil {
				t.Errorf("DeclareAttackers(0, %v) returned unexpected error: %v", attacks, err)
			}
			if !tc.legal && !errors.Is(err, engine.ErrUnobeyedRequirement) {
				t.Errorf("DeclareAttackers(0, %v) error = %v, want %v", attacks, err, engine.ErrUnobeyedRequirement)
			}
		})
	}
}

// TestGalactusAttacksAsItPleasesBesideItsHerald checks "unless you control a creature named Silver Surfer, Galactus's Herald": an opponent's doesn't count.
func TestGalactusAttacksAsItPleasesBesideItsHerald(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		owner model.PlayerID
		legal bool
	}{{name: "yours", owner: 0, legal: true}, {name: "an_opponents", owner: 2}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := hungryStart(20, 30)
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Silver Surfer, Galactus's Herald", Owner: tc.owner, EnteredUnder: tc.owner})
			g := mustGameAt(t, s)

			err := g.DeclareAttackers(0, nil)
			if (err == nil) != tc.legal {
				t.Errorf("DeclareAttackers(0, nil) error = %v, want legal %t", err, tc.legal)
			}
		})
	}
}
