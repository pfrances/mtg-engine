package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestConcertedEffortSharesTheKeywordsAmongYourCreatures(t *testing.T) {
	t.Parallel()

	g, mine, theirs := mustUpkeepWithConcertedEffort(t, []string{"Grizzly Bears", "Serra Angel", "Severed Legion", "Bog Wraith", "Black Knight"}, nil, []string{"Hill Giant"})

	want := model.NewKeywordSet(model.KeywordFlying, model.KeywordFear, model.KeywordFirstStrike, model.KeywordVigilance, model.KeywordLandwalk, model.KeywordProtection)
	for _, id := range mine {
		if o, _ := g.Object(id); o.Keywords != want {
			t.Errorf("%s has keywords %b, want %b", o.Name, o.Keywords, want)
		}
	}
	if o, _ := g.Object(theirs[0]); o.Keywords != 0 {
		t.Errorf("the opponent's %s has keywords %b, want none", o.Name, o.Keywords)
	}
}

func TestConcertedEffortSharesLandwalkAndProtection(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		from, land string
		blocker    string
	}{
		"swampwalk":             {from: "Bog Wraith", land: "Swamp", blocker: "Hill Giant"},
		"protection from white": {from: "Black Knight", land: "Forest", blocker: "Serra Angel"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g, mine, theirs := mustUpkeepWithConcertedEffort(t, []string{"Grizzly Bears", tc.from, "Plains", "Plains", "Mountain"}, []string{"Commander William Riker"}, []string{tc.blocker, tc.land})
			// Riker, who entered after the effect began, has none of the abilities (611.2c): he can be blocked, so player 1 has a declaration to make (509.1b).
			mustPassTo(t, g, 4, model.StepPrecombatMain)
			mustCastAndResolve(t, g, "Commander William Riker")
			late := mustPermanentNamed(t, g, 0, "Commander William Riker").ID
			mustPassTo(t, g, 4, model.StepDeclareAttackers)
			bears := mine[0]
			if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}, {Attacker: late, Defender: 1}}); err != nil {
				t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
			}
			passRound(t, g)

			err := g.DeclareBlockers(1, []model.Block{{Blocker: theirs[0], Attacker: bears}})

			if !errors.Is(err, engine.ErrCantBlock) {
				t.Errorf("DeclareBlockers(1, %s blocking Grizzly Bears) error = %v, want %v", tc.blocker, err, engine.ErrCantBlock)
			}
		})
	}
}

func TestConcertedEffortSharesAtAnOpponentsUpkeep(t *testing.T) {
	t.Parallel()

	lib := []string{"Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepEnd, Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(lib...)}, {Life: 20, Library: engine.NewLibrary(lib...)}},
		Battlefield: []engine.Permanent{{Card: "Concerted Effort"}, {Card: "Grizzly Bears"}, {Card: "Serra Angel"}},
	})

	mustPassTo(t, g, 4, model.StepUpkeep)
	mustResolveStack(t, g)

	if bears := mustPermanentNamed(t, g, 0, "Grizzly Bears"); !bears.Keywords.Has(model.KeywordFlying) {
		t.Errorf("Grizzly Bears has keywords %b, want flying among them", bears.Keywords)
	}
}

func TestConcertedEffortSharesOnlyTheAbilitiesItNames(t *testing.T) {
	t.Parallel()

	g, mine, _ := mustUpkeepWithConcertedEffort(t, []string{"Grizzly Bears", "Giant Spider"}, nil, nil)

	if o, _ := g.Object(mine[0]); o.Keywords != 0 {
		t.Errorf("Grizzly Bears has keywords %b, want none, reach not being named", o.Keywords)
	}
}

func TestConcertedEffortSharesNothingWithAnOpponentsCreatures(t *testing.T) {
	t.Parallel()

	g, mine, _ := mustUpkeepWithConcertedEffort(t, []string{"Grizzly Bears"}, nil, []string{"Serra Angel"})

	if o, _ := g.Object(mine[0]); o.Keywords != 0 {
		t.Errorf("Grizzly Bears has keywords %b, want none", o.Keywords)
	}
}

// mustUpkeepWithConcertedEffort has Concerted Effort resolve its ability in player 0's upkeep, with the permanents beside it under player 0's control, the cards in player 0's hand and the defender's permanents.
func mustUpkeepWithConcertedEffort(t *testing.T, permanents, hand, defender []string) (g *engine.Game, mine, theirs []model.ObjectID) {
	t.Helper()

	lib := []string{"Island", "Island"}
	s := engine.Start{Turn: 3, Active: 1, Step: model.StepEnd, Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(lib...), Hand: hand}, {Life: 20, Library: engine.NewLibrary(lib...)}}}
	s.Battlefield = []engine.Permanent{{Card: "Concerted Effort"}}
	for _, name := range permanents {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	for _, name := range defender {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1})
	}
	g = mustGameAt(t, s)
	mustPassTo(t, g, 4, model.StepUpkeep)
	mustResolveStack(t, g)
	return g, g.Permanents(0)[1:], g.Permanents(1)
}
