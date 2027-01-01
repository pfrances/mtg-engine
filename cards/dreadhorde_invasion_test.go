package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestDreadhordeInvasionAmassesOneArmy checks "At the beginning of your upkeep, you lose 1 life and amass Zombies 1.": the first creates the Army, the next puts a
// second counter on it (701.47a).
func TestDreadhordeInvasionAmassesOneArmy(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island", "Island")}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: permanentsNamed("Dreadhorde Invasion"),
	})

	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Zombie Army Token"); got != 1 {
		t.Fatalf("player 0 controls %q, want one Zombie Army", names(g, g.Permanents(0)))
	}
	army := mustPermanentNamed(t, g, 0, "Zombie Army Token")
	if got := army.Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 || mustPlayer(t, g, 0).Life != 18 {
		t.Errorf("the Army has %d +1/+1 counters and player 0 %d life, want 2 and 18", got, mustPlayer(t, g, 0).Life)
	}
}

// TestDreadhordeInvasionMakesAnArmyAZombie checks "If it isn't a Zombie, it becomes a Zombie in addition to its other types." (701.47a), with a Metallic Mimic that
// is an Army.
func TestDreadhordeInvasionMakesAnArmyAZombie(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Metallic Mimic"}, append(lands("Swamp", 2), permanentsNamed("Dreadhorde Invasion")...)...)
	g := mustGameChoosingAt(t, choosingType("Army"), s)
	mustCastAndResolve(t, g, "Metallic Mimic")

	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Zombie Army Token"); got != 0 {
		t.Errorf("player 0 controls a Zombie Army token, want the Mimic to be the Army")
	}
	mimic := mustPermanentNamed(t, g, 0, "Metallic Mimic")
	if got := mimic.Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 || !mimic.Subtypes.Has("Zombie") || !mimic.Subtypes.Has("Shapeshifter") {
		t.Errorf("Metallic Mimic has %d +1/+1 counters and subtypes %v, want 1 and Zombie in addition", got, mimic.Subtypes)
	}
}

// TestDreadhordeInvasionGivesLifelinkToABigZombieToken checks "Whenever a Zombie token you control with power 6 or greater attacks, it gains lifelink until end of
// turn.": not one with power 5, and not a card.
func TestDreadhordeInvasionGivesLifelinkToABigZombieToken(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name     string
		token    bool
		counters int
		life     int
	}{
		{"a token with power 6", true, 4, 26},
		{"a token with power 5", true, 3, 20},
		{"a card with power 6", false, 4, 20},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Taurean Mauler, a 2/2 with changeling, is a Zombie.
			mauler := engine.Permanent{Card: "Taurean Mauler", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, tt.counters)}
			if tt.token {
				mauler.Card, mauler.TokenCopyOf = "", mauler.Card
			}
			g := mustGameAt(t, mainPhase(nil, engine.Permanent{Card: "Dreadhorde Invasion"}, mauler))

			mustPassTo(t, g, 3, model.StepDeclareAttackers)
			mustDeclareAttackers(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Taurean Mauler").ID, Defender: 1})
			mustPassTo(t, g, 3, model.StepEndOfCombat)

			if got := mustPlayer(t, g, 0).Life; got != tt.life {
				t.Errorf("Player(0).Life = %d, want %d", got, tt.life)
			}
		})
	}
}

// TestDreadhordeInvasionAmassesBesideAnOpponentsArmy checks "an Army you control": a Taurean Mauler, which is every creature type, is an opponent's.
func TestDreadhordeInvasionAmassesBesideAnOpponentsArmy(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Dreadhorde Invasion"}, {Card: "Taurean Mauler", Owner: 1, EnteredUnder: 1}},
	})

	mustResolveStack(t, g)

	mauler := mustPermanentNamed(t, g, 1, "Taurean Mauler")
	if got := countNamed(g, 0, "Zombie Army Token"); got != 1 || mauler.Counters.Of(model.CounterKindPlusOnePlusOne) != 0 {
		t.Errorf("player 0 controls %d Zombie Armies and the Mauler has %d counters, want 1 and 0", got, mauler.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}

// choosingType is a Chooser that chooses the creature type, and chooses as [engine.DefaultChooser] does otherwise.
type choosingType string

func (subtype choosingType) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionChooseCreatureType {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Text == string(subtype) })}, true
}
