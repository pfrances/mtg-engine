package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCaptainJanewayDrawsAndCreatesAnOfficerOnceForAllOfficersThatHit checks "Whenever one or more Officers you control deal combat damage to a player, you draw a card and create a 1/1 red Officer creature token.".
func TestCaptainJanewayDrawsAndCreatesAnOfficerOnceForAllOfficersThatHit(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		attackers [2]string
		others    []engine.Permanent
		want      int
	}{
		{attackers: [2]string{"Captain Janeway, Endgame", "Commander William Riker"}, want: 1},
		{attackers: [2]string{"Grizzly Bears", "Hill Giant"}, others: []engine.Permanent{{Card: "Captain Janeway, Endgame", Tapped: true}}},
	} {
		s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island", "Island")}, {Life: 20}}}
		s.Battlefield = append(permanentsNamed(c.attackers[0], c.attackers[1]), c.others...)
		g := mustGameAt(t, s)
		passRound(t, g) // precombat main
		passRound(t, g) // beginning of combat
		var attacks []model.Attack
		for _, name := range c.attackers {
			attacks = append(attacks, model.Attack{Attacker: mustPermanentNamed(t, g, 0, name).ID, Defender: 1})
		}
		if err := g.DeclareAttackers(0, attacks); err != nil {
			t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
		}
		mustPassTo(t, g, 3, model.StepEndOfCombat)

		if got := len(g.Hand(0)); got != c.want {
			t.Errorf("%q hit: len(Hand(0)) = %d, want %d", c.attackers, got, c.want)
		}
		if got := permanentsCount(g, "Officer Token"); got != c.want {
			t.Errorf("%q hit: %d Officer tokens, want %d", c.attackers, got, c.want)
		}
	}
}

// TestCaptainJanewayCantBeBlockedAfterTappingACreature checks "{2}, Tap an untapped creature you control: Captain Janeway can't be blocked this turn.".
func TestCaptainJanewayCantBeBlockedAfterTappingACreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: append(permanentsNamed("Captain Janeway, Endgame", "Grizzly Bears", "Hill Giant", "Island", "Island"),
			engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}),
	})
	janeway := mustPermanentNamed(t, g, 0, "Captain Janeway, Endgame").ID
	tapped := mustPermanentNamed(t, g, 0, "Hill Giant").ID

	if err := g.ActivateAbility(0, janeway, 1, engine.CastChoices{Paid: []model.ObjectID{tapped}}); err != nil {
		t.Fatalf("ActivateAbility(0, Captain Janeway) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	attacks := []model.Attack{{Attacker: janeway, Defender: 1}, {Attacker: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, Defender: 1}}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
	}
	passRound(t, g)

	err := g.DeclareBlockers(1, []model.Block{{Blocker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Attacker: janeway}})

	if !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, Grizzly Bears blocking Janeway) returned error %v, want %v", err, engine.ErrCantBlock)
	}
	if got, want := tappedOf(t, g, "Hill Giant"), []bool{true}; !slices.Equal(got, want) {
		t.Errorf("tapped Hill Giant = %v, want %v", got, want)
	}
}
