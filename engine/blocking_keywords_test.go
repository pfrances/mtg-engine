package engine_test

// Jade Avenger, a 2/2: "Bushido 2".
// Benalish Cavalry, a 2/2: "Flanking".
// Cavalry Master, a 3/3: "Flanking. Other creatures you control with flanking have flanking."
// Craw Giant, a 6/4: "Trample. Rampage 2".
// Khenra Eternal, a 2/2: "Afflict 1".
// Severed Legion, a 2/2: "Fear".
// Bog Wraith, a 3/3: "Swampwalk".

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	jadeAvenger     = "Jade Avenger"
	benalishCavalry = "Benalish Cavalry"
	cavalryMaster   = "Cavalry Master"
	crawGiant       = "Craw Giant"
	khenraEternal   = "Khenra Eternal"
	severedLegion   = "Severed Legion"
	bogWraith       = "Bog Wraith"
)

func TestRule702_45a_BushidoPumpsTheCreatureOnceAsItBlocksOrBecomesBlocked(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		attackers, blockers []string
		avengerController   model.PlayerID
	}{
		"becomes blocked by two creatures": {attackers: []string{jadeAvenger}, blockers: []string{"Grizzly Bears", "Grizzly Bears"}},
		"blocks":                           {attackers: []string{"Grizzly Bears"}, blockers: []string{jadeAvenger}, avengerController: 1},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g, attackers, blockers := mustAttackedGame(t, tc.attackers, tc.blockers)
			blocks := make([]engine.Block, len(blockers))
			for i, id := range blockers {
				blocks[i] = engine.Block{Blocker: id, Attacker: attackers[0]}
			}
			avenger := g.Permanents(tc.avengerController)[0]

			mustDeclareBlockers(t, g, 1, blocks...)

			if got, want := len(g.Stack()), 1; got != want {
				t.Fatalf("len(Stack()) = %d, want %d", got, want)
			}
			resolveStack(t, g)
			if o, _ := g.Object(avenger); o.Power != 4 || o.Toughness != 4 {
				t.Errorf("Jade Avenger is %d/%d, want 4/4", o.Power, o.Toughness)
			}
		})
	}
}

func TestRule702_25a_FlankingShrinksEachBlockerWithoutFlanking(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{benalishCavalry}, []string{"Grizzly Bears", benalishCavalry, "Hill Giant"})

	mustBlockFirstAttackerAndResolve(t, g, attackers, blockers)

	if got, want := powersAndToughnesses(t, g, blockers), []string{"1/1", "2/2", "2/2"}; !slices.Equal(got, want) {
		t.Errorf("blockers are %v, want %v", got, want)
	}
}

func TestRule702_25a_FlankingDoesNothingAsItsCreatureBlocks(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears"}, []string{benalishCavalry})

	mustBlockFirstAttackerAndResolve(t, g, attackers, blockers)

	if got, want := powersAndToughnesses(t, g, attackers), []string{"2/2"}; !slices.Equal(got, want) {
		t.Errorf("attacker is %v, want %v", got, want)
	}
}

func TestRule702_25b_EachInstanceOfFlankingTriggersSeparately(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{benalishCavalry, cavalryMaster}, []string{"Hill Giant"})

	mustBlockFirstAttackerAndResolve(t, g, attackers, blockers)

	if got, want := powersAndToughnesses(t, g, blockers), []string{"1/1"}; !slices.Equal(got, want) {
		t.Errorf("blocker is %v, want %v", got, want)
	}
}

func TestRule702_23a_RampagePumpsForEachBlockerBeyondTheFirst(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		blockers []string
		want     string
	}{
		"one blocker":    {blockers: []string{"Grizzly Bears"}, want: "6/4"},
		"three blockers": {blockers: []string{"Grizzly Bears", "Grizzly Bears", "Hill Giant"}, want: "10/8"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g, attackers, blockers := mustAttackedGame(t, []string{crawGiant}, tc.blockers)

			mustBlockFirstAttackerAndResolve(t, g, attackers, blockers)

			if got, want := powersAndToughnesses(t, g, attackers), []string{tc.want}; !slices.Equal(got, want) {
				t.Errorf("Craw Giant is %v, want %v", got, want)
			}
		})
	}
}

func TestRule702_23b_RampageCountsTheBlockersAsItResolves(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{crawGiant}, []string{"Grizzly Bears", "Grizzly Bears", "Hill Giant"})
	mustDeclareBlockers(t, g, 1,
		engine.Block{Blocker: blockers[0], Attacker: attackers[0]},
		engine.Block{Blocker: blockers[1], Attacker: attackers[0]},
		engine.Block{Blocker: blockers[2], Attacker: attackers[0]})

	engine.ExilePermanent(g, blockers[0])
	resolveStack(t, g)

	if got, want := powersAndToughnesses(t, g, attackers), []string{"8/6"}; !slices.Equal(got, want) {
		t.Errorf("Craw Giant is %v, want %v", got, want)
	}
}

func TestRule702_23a_RampagePumpsNothingWhenNoCreatureStillBlocksIt(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{crawGiant}, []string{"Grizzly Bears"})
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})

	engine.ExilePermanent(g, blockers[0])
	resolveStack(t, g)

	if got, want := powersAndToughnesses(t, g, attackers), []string{"6/4"}; !slices.Equal(got, want) {
		t.Errorf("Craw Giant is %v, want %v", got, want)
	}
}

func TestRule702_130a_AfflictHasTheDefendingPlayerLoseLifeOnce(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{khenraEternal}, []string{"Grizzly Bears", "Grizzly Bears"})

	mustBlockFirstAttackerAndResolve(t, g, attackers, blockers)

	if got, want := g.Life(1), 19; got != want {
		t.Errorf("Life(1) = %d, want %d", got, want)
	}
}

func TestRule508_5_AfflictFindsTheDefendingPlayerOfACreatureThatHasLeftCombat(t *testing.T) {
	t.Parallel()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}}}
	s.Battlefield = []engine.Permanent{{Card: khenraEternal}, {Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2}}
	g := mustStartAt(t, engine.Config{}, s)
	mustReachDeclareAttackers(t, g)
	khenra, bears := g.Permanents(0)[0], g.Permanents(2)[0]
	mustDeclareAttackers(t, g, engine.Attack{Attacker: khenra, Defender: 2})
	passAll(g)
	mustDeclareBlockers(t, g, 2, engine.Block{Blocker: bears, Attacker: khenra})

	engine.ExilePermanent(g, khenra)
	resolveStack(t, g)

	if got, want := []int{g.Life(1), g.Life(2)}, []int{20, 19}; !slices.Equal(got, want) {
		t.Errorf("lives of players 1 and 2 are %v, want %v", got, want)
	}
}

func TestRule702_36b_FearLetsOnlyArtifactAndBlackCreaturesBlock(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		blocker string
		want    error
	}{
		"artifact":        {blocker: "Darksteel Myr"},
		"black":           {blocker: "Typhoid Rats"},
		"neither":         {blocker: "Grizzly Bears", want: engine.ErrCantBlock},
		"black with fear": {blocker: severedLegion},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g, attackers, blockers := mustAttackedGame(t, []string{severedLegion}, []string{tc.blocker, "Typhoid Rats"})

			err := g.DeclareBlockers(1, []engine.Block{{Blocker: blockers[0], Attacker: attackers[0]}})

			if !errors.Is(err, tc.want) {
				t.Errorf("DeclareBlockers(1, %s) error = %v, want %v", tc.blocker, err, tc.want)
			}
		})
	}
}

func TestRule702_14c_SwampwalkCantBeBlockedWhileTheDefendingPlayerControlsASwamp(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		defender      []string
		attackerLands []string // the lands the attacking player controls
		want          error
	}{
		"defending player controls a Swamp":  {defender: []string{"Grizzly Bears", "Swamp"}, want: engine.ErrCantBlock},
		"defending player controls no Swamp": {defender: []string{"Grizzly Bears", "Forest"}},
		"only the attacking player does":     {defender: []string{"Grizzly Bears"}, attackerLands: []string{"Swamp"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g, attackers, blockers := mustAttackedGame(t, []string{bogWraith, "Grizzly Bears"}, tc.defender) // Grizzly Bears gives player 1 a declaration to make (509.1b)
			for _, land := range tc.attackerLands {
				engine.PutOntoBattlefield(g, 0, land)
			}

			err := g.DeclareBlockers(1, []engine.Block{{Blocker: blockers[0], Attacker: attackers[0]}})

			if !errors.Is(err, tc.want) {
				t.Errorf("DeclareBlockers(1, Grizzly Bears) error = %v, want %v", err, tc.want)
			}
		})
	}
}

// mustBlockFirstAttackerAndResolve has all the blockers of player 1 block the first attacker, then resolves what triggers.
func mustBlockFirstAttackerAndResolve(t *testing.T, g *engine.Game, attackers, blockers []model.ObjectID) {
	t.Helper()

	blocks := make([]engine.Block, len(blockers))
	for i, id := range blockers {
		blocks[i] = engine.Block{Blocker: id, Attacker: attackers[0]}
	}
	mustDeclareBlockers(t, g, 1, blocks...)
	resolveStack(t, g)
}

// powersAndToughnesses returns the power and toughness of each of the objects, as "2/2".
func powersAndToughnesses(t *testing.T, g *engine.Game, ids []model.ObjectID) []string {
	t.Helper()

	got := make([]string, len(ids))
	for i, id := range ids {
		o, ok := g.Object(id)
		if !ok {
			t.Fatalf("Object(%d) not found", id)
		}
		got[i] = fmt.Sprintf("%d/%d", o.Power, o.Toughness)
	}
	return got
}
