package engine_test

// Skrelv, Defector Mite: "{W/P}, {T}: Choose a color. Another target creature you control gains toxic 1 and hexproof from that color until end of turn.
// It can't be blocked by creatures of that color this turn."

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
)

// choosing returns a chooser that has every choice of a color be that color, and the others be the default.
func choosing(color engine.Color) engine.Chooser {
	return picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		for i, o := range c.Options {
			if o.Kind == engine.OptionKindColor && o.Color == color {
				return []int{i}
			}
		}
		return nil
	}}
}

// mustResolveSkrelv puts Skrelv, Defector Mite and a creature, which player 0 controls, onto the battlefield, and has Skrelv's ability resolve with the color chosen, targeting the creature.
// It returns the creature.
func mustResolveSkrelv(t *testing.T, color engine.Color, creature string) (*engine.Game, engine.ObjectID) {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, choosing(color))
	id := engine.PutOntoBattlefield(g, 0, skrelv)
	target := engine.PutOntoBattlefield(g, 0, creature)
	engine.AddMana(g, 0, W)
	if err := g.ActivateAbility(0, id, 0, engine.CastChoices{Targets: oneEach(engine.TargetObject(target))}); err != nil {
		t.Fatalf("ActivateAbility(0, %s) returned unexpected error: %v", skrelv, err)
	}
	passAll(g) // the ability resolves
	return g, target
}

// canTarget reports whether player p, casting the card, can choose the permanent for a target of it.
func canTarget(g *engine.Game, p engine.PlayerID, card string, target engine.ObjectID) bool {
	id := engine.PutInHand(g, p, card)[0]
	for _, m := range g.CastOptions(p, id, engine.CastChoices{}).Modes {
		for _, t := range m.Targets {
			if slices.Contains(t.Candidates, engine.TargetObject(target)) {
				return true
			}
		}
	}
	return false
}

// TestRule702_164c_SkrelvGivesToxic1ToTheCreatureItTargets checks 702.164b, 702.164c, 120.3g: the creature gains toxic 1, so combat damage it deals gives the player a poison counter;
// a creature that has toxic 1 already, Venerated Rotpriest, has a total toxic value of 2: two poison counters.
func TestRule702_164c_SkrelvGivesToxic1ToTheCreatureItTargets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		creature string
		want     int
	}{
		{creature: "Grizzly Bears", want: 1},
		{creature: "Venerated Rotpriest", want: 2},
	}
	for _, tc := range tests {
		t.Run(tc.creature, func(t *testing.T) {
			t.Parallel()

			g, target := mustResolveSkrelv(t, W, tc.creature)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: target, Defender: 1})
			mustPassUntil(t, g, 1, engine.StepCombatDamage)

			if got := g.PoisonCounters(1); got != tc.want {
				t.Errorf("PoisonCounters(1) after %s with Skrelv's toxic 1 dealt combat damage = %d, want %d", tc.creature, got, tc.want)
			}
		})
	}
}

// TestRule702_11d_HexproofFromAColorStopsSpellsOfThatColorOfOpponents checks 702.11d, 115.1, 601.2c: with white chosen, the creature can't be the target of a white spell an opponent controls,
// Swords to Plowshares, but can be of a black one, Heartless Act, and its controller can target it with a white one.
func TestRule702_11d_HexproofFromAColorStopsSpellsOfThatColorOfOpponents(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		p     engine.PlayerID
		card  string
		color engine.Color
		want  bool
	}{
		{name: "opponents_spell_of_the_color", p: 1, card: "Swords to Plowshares", color: W, want: false},
		{name: "opponents_spell_of_another_color", p: 1, card: "Heartless Act", color: W, want: true},
		{name: "controllers_spell_of_the_color", p: 0, card: "Swords to Plowshares", color: W, want: true},
		{name: "the_color_chosen_is_the_one_stopped", p: 1, card: "Heartless Act", color: B, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, target := mustResolveSkrelv(t, tc.color, "Grizzly Bears")

			if got := canTarget(g, tc.p, tc.card, target); got != tc.want {
				t.Errorf("player %d can target the creature with %s after %v is chosen = %t, want %t", tc.p, tc.card, tc.color, got, tc.want)
			}
		})
	}
}

// TestRule509_1b_SkrelvMakesTheCreatureUnblockableByCreaturesOfTheColor checks 509.1b: with green chosen, a green creature, Grizzly Bears, can't be declared as a blocker of it,
// and a red one, Boggart Brute, can; with white chosen, Grizzly Bears can.
func TestRule509_1b_SkrelvMakesTheCreatureUnblockableByCreaturesOfTheColor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		color   engine.Color
		blocker string
		wantErr error
	}{
		{name: "blocker_of_the_color", color: G, blocker: "Grizzly Bears", wantErr: engine.ErrCantBlock},
		{name: "blocker_of_another_color", color: G, blocker: "Boggart Brute"},
		{name: "another_color_chosen", color: W, blocker: "Grizzly Bears"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, target := mustResolveSkrelv(t, tc.color, "Grizzly Bears")
			blocker := engine.PutOntoBattlefield(g, 1, tc.blocker)
			other := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: target, Defender: 1}, engine.Attack{Attacker: other, Defender: 1}) // so player 1 has a declaration to make
			passAll(g)

			err := g.DeclareBlockers(1, []engine.Block{{Blocker: blocker, Attacker: target}})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %s blocking the creature) with %v chosen error = %v, want %v", tc.blocker, tc.color, err, tc.wantErr)
			}
		})
	}
}

// TestRule514_2_SkrelvsGrantsEndInCleanup checks 514.2: next turn the creature the ability targeted has no toxic, no hexproof from the color and can be blocked by a creature of it.
func TestRule514_2_SkrelvsGrantsEndInCleanup(t *testing.T) {
	t.Parallel()

	for _, blocked := range []bool{false, true} {
		t.Run(map[bool]string{false: "unblocked", true: "blocked"}[blocked], func(t *testing.T) {
			t.Parallel()

			g, target := mustResolveSkrelv(t, G, "Grizzly Bears")
			blocker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			mustPassUntil(t, g, g.PlayerCount()+1, engine.StepDeclareAttackers) // player 0 again
			mustDeclareAttackers(t, g, engine.Attack{Attacker: target, Defender: 1})
			passAll(g)

			if blocked {
				mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blocker, Attacker: target})
			} else {
				mustDeclareBlockers(t, g, 1)
				passAll(g) // combat damage
				if got := g.PoisonCounters(1); got != 0 {
					t.Errorf("PoisonCounters(1) = %d, want 0: toxic 1 ended", got)
				}
			}
			if !canTarget(g, 1, "Heartless Act", target) {
				t.Errorf("player 1 can't target the creature with Heartless Act, want hexproof from green ended")
			}
		})
	}
}
