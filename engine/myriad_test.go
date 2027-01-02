package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const triad = "Goldlust Triad"

// TestRule702_116a_ATokenCopyAttacksEachOtherOpponent checks 702.116a, 508.4: player 0's Goldlust Triad attacks player 1, and a token copy of it enters tapped and
// attacking players 2 and 3. Never declared, the copies don't trigger their own myriad, and they are exiled at end of combat, after they dealt their damage.
func TestRule702_116a_ATokenCopyAttacksEachOtherOpponent(t *testing.T) {
	t.Parallel()

	var offered []model.PlayerID
	g := newPlayerGame(t, 0, myriadChooser{offered: &offered, players: []model.PlayerID{2, 3}}.chooser())
	attacker := engine.PutOntoBattlefield(g, 0, triad)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	resolveStack(t, g)

	if want := []model.PlayerID{2, 3}; !slices.Equal(offered, want) {
		t.Errorf("the players offered = %v, want %v", offered, want)
	}
	tokens := tokenCopies(t, g, 0, attacker)
	if len(tokens) != 2 {
		t.Fatalf("tokens = %v, want 2", tokens)
	}
	for _, id := range tokens {
		if o, _ := g.Object(id); o.Name != triad || !o.Tapped {
			t.Errorf("token %d is %q, tapped %t, want a tapped %s", id, o.Name, o.Tapped, triad)
		}
	}
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got, want := lives(g), []int{40, 36, 36, 36}; !slices.Equal(got, want) {
		t.Errorf("life totals = %v, want %v", got, want)
	}
	if got := tokenCopies(t, g, 0, attacker); len(got) != 0 {
		t.Errorf("token copies after combat = %v, want none", got)
	}
}

// TestRule702_116a_YouMayCreateATokenForSomeOpponentsOnly checks 702.116a: "you may" is said of each opponent, so player 0 creates a token for player 3 alone,
// or none at all.
func TestRule702_116a_YouMayCreateATokenForSomeOpponentsOnly(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		players []model.PlayerID
		lives   []int
	}{
		"one_opponent": {players: []model.PlayerID{3}, lives: []int{40, 36, 40, 36}},
		"none":         {players: []model.PlayerID{}, lives: []int{40, 36, 40, 40}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 0, myriadChooser{players: tc.players}.chooser())
			attacker := engine.PutOntoBattlefield(g, 0, triad)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

			if got := lives(g); !slices.Equal(got, tc.lives) {
				t.Errorf("life totals = %v, want %v", got, tc.lives)
			}
		})
	}
}

// TestRule702_116a_ATokenCanAttackAPlaneswalkerOfItsOpponent checks 702.116a, 508.4: player 0 has the token for player 2 attack their Jace Beleren instead of them,
// and attacking player 1's planeswalker leaves player 1 the defending player, for whom no token is created (508.5).
func TestRule702_116a_ATokenCanAttackAPlaneswalkerOfItsOpponent(t *testing.T) {
	t.Parallel()

	var offered []model.PlayerID
	g := newPlayerGame(t, 0, myriadChooser{offered: &offered, players: []model.PlayerID{2}, planeswalkers: true}.chooser(), jaceBeleren())
	defended, walker := putWalker(g, 1, jace, 5), putWalker(g, 2, jace, 5)
	attacker := engine.PutOntoBattlefield(g, 0, triad)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1, Planeswalker: defended})
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if want := []model.PlayerID{2, 3}; !slices.Equal(offered, want) {
		t.Errorf("the players offered = %v, want %v", offered, want)
	}
	if got, want := g.Counters(walker, model.CounterKindLoyalty), 1; got != want {
		t.Errorf("loyalty of player 2's Jace = %d, want %d", got, want)
	}
	if got, want := g.Life(2), 40; got != want {
		t.Errorf("Life(2) = %d, want %d", got, want)
	}
}

// TestRule508_4_TheCopiesAreAttackingAsTheyEnter checks 508.4, 603.6a: what triggers on an attacking creature entering triggers on the copies of myriad.
func TestRule508_4_TheCopiesAreAttackingAsTheyEnter(t *testing.T) {
	t.Parallel()

	attacking := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Attacking: true}
	watcher := model.Permanent(model.CopiableValues{Name: "Test Watcher", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Whenever(model.Enters(model.A(attacking)), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
	})
	g := newPlayerGame(t, 0, myriadChooser{players: []model.PlayerID{2, 3}}.chooser(), watcher)
	engine.PutOntoBattlefield(g, 0, "Test Watcher")
	attacker := engine.PutOntoBattlefield(g, 0, triad)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	resolveStack(t, g)

	if got, want := g.Life(0), 42; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule508_5_TheDefendingPlayerIsTheOneNowAttacked checks 508.5, 508.7: player 1's Misleading Signpost reselects the attacking Goldlust Triad onto player 2 before
// myriad resolves, which makes player 2 the defending player and player 1 another opponent.
func TestRule508_5_TheDefendingPlayerIsTheOneNowAttacked(t *testing.T) {
	t.Parallel()

	var offered []model.PlayerID
	g := newPlayerGame(t, 0, reselectingOnto(2, myriadChooser{offered: &offered}))
	attacker := engine.PutOntoBattlefield(g, 0, triad)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	mustReselectWithSignpost(t, g, 1)
	resolveStack(t, g)

	if want := []model.PlayerID{1, 3}; !slices.Equal(offered, want) {
		t.Errorf("the players offered = %v, want %v", offered, want)
	}
}

// TestRule508_5_ACreatureNoLongerAttackingKeepsItsDefendingPlayer checks 508.5, 608.2h: Goldlust Triad is destroyed before its myriad resolves. The defending player is
// still the one it was attacking before it was removed from combat, reselected or not, and the copies of the Triad as it last was attack the other opponents.
func TestRule508_5_ACreatureNoLongerAttackingKeepsItsDefendingPlayer(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		reselected bool
		offered    []model.PlayerID
		lives      []int
	}{
		"as_declared": {offered: []model.PlayerID{2, 3}, lives: []int{40, 40, 36, 36}},
		"reselected":  {reselected: true, offered: []model.PlayerID{1, 3}, lives: []int{40, 36, 40, 36}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var offered []model.PlayerID
			g := newPlayerGame(t, 0, reselectingOnto(2, myriadChooser{offered: &offered, players: []model.PlayerID{1, 2, 3}}))
			attacker := engine.PutOntoBattlefield(g, 0, triad)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			if tc.reselected {
				mustReselectWithSignpost(t, g, 1)
			}
			mustCastWith(t, g, 0, "Go for the Throat", engine.CastChoices{Targets: oneEach(model.TargetObject(attacker))}, B, B)
			mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

			if !slices.Equal(offered, tc.offered) {
				t.Errorf("the players offered = %v, want %v", offered, tc.offered)
			}
			if got := lives(g); !slices.Equal(got, tc.lives) {
				t.Errorf("life totals = %v, want %v", got, tc.lives)
			}
		})
	}
}

// reselectingOnto chooses as m does, and has a creature whose attack is reselected attack the player.
func reselectingOnto(p model.PlayerID, m myriadChooser) picker {
	tokens := m.chooser()
	return picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionChooseAttacked {
			return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Player == p })}
		}
		return tokens.pick(v, c)
	}}
}

// mustReselectWithSignpost has the player, after player 0 passes priority, cast Misleading Signpost and its ability resolve, leaving what was on the stack before.
func mustReselectWithSignpost(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	below := len(g.Stack())
	mustPass(t, g, 0)
	mustCastWith(t, g, p, "Misleading Signpost", engine.CastChoices{}, U, U, U)
	for len(g.Stack()) > below {
		mustPass(t, g, g.WaitsOn().Player)
	}
}

// TestRule702_116b_EachInstanceOfMyriadTriggersSeparately checks 702.116b: Blade of Selves gives Goldlust Triad a second myriad, and each creates a token for player 2.
func TestRule702_116b_EachInstanceOfMyriadTriggersSeparately(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, myriadChooser{players: []model.PlayerID{2}}.chooser())
	blade := engine.PutOntoBattlefield(g, 0, "Blade of Selves")
	attacker := engine.PutOntoBattlefield(g, 0, triad)
	mustEquip(t, g, blade, attacker, W, W, W, W)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	resolveStack(t, g) // the two instances, in the order player 0 puts them

	if got := tokenCopies(t, g, 0, attacker); len(got) != 2 {
		t.Errorf("tokens = %v, want 2", got)
	}
}

// myriadChooser creates the tokens of myriad for the players, among those offered, and has each attack its player, or else their planeswalker.
type myriadChooser struct {
	offered       *[]model.PlayerID
	players       []model.PlayerID
	planeswalkers bool
}

func (m myriadChooser) chooser() picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionChooseAttacked && m.planeswalkers {
			return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindObject })}
		}
		if c.Purpose.Action != model.ActionCreateTokenFor {
			return nil
		}
		chosen := []int{}
		for i, o := range c.Options {
			if m.offered != nil {
				*m.offered = append(*m.offered, o.Player)
			}
			if slices.Contains(m.players, o.Player) {
				chosen = append(chosen, i)
			}
		}
		return chosen
	}}
}

// tokenCopies returns the player's creatures other than of, which in these games are its token copies.
func tokenCopies(t *testing.T, g *engine.Game, p model.PlayerID, of model.ObjectID) []model.ObjectID {
	t.Helper()

	var tokens []model.ObjectID
	for _, id := range g.Permanents(p) {
		if o, ok := g.Object(id); ok && id != of && o.Types.Has(model.CardTypeCreature) {
			tokens = append(tokens, id)
		}
	}
	return tokens
}
