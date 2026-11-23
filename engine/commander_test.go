package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule903_6_CommanderStartsInTheCommandZone checks 903.6, 408.3: each player's commander starts the game in the command zone, not in their library or hand.
func TestRule903_6_CommanderStartsInTheCommandZone(t *testing.T) {
	t.Parallel()

	commanders := []string{"Atraxa, Praetors' Voice", "Tobias Andrion"}
	g, err := engine.NewCommanderGame(commanders)
	if err != nil {
		t.Fatalf("NewCommanderGame(%q) returned unexpected error: %v", commanders, err)
	}

	if got := g.PlayerCount(); got != 2 {
		t.Errorf("PlayerCount() = %d, want 2", got)
	}
	for p, name := range commanders {
		if got, want := g.CommandZone(p), []string{name}; !slices.Equal(got, want) {
			t.Errorf("CommandZone(%d) = %q, want %q", p, got, want)
		}
		if got := g.Hand(p); len(got) != 0 {
			t.Errorf("Hand(%d) = %q, want empty", p, got)
		}
	}
}

// TestRule903_3_CommanderIsACreatureCard checks 903.3, 109.3: a commander must be a creature card, so the game doesn't start with any other card as a commander,
// nor with a card whose characteristics the engine doesn't know.
func TestRule903_3_CommanderIsACreatureCard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		commanders []string
		wantErr    error
	}{
		{name: "noncreature", commanders: []string{"Atraxa, Praetors' Voice", "Sol Ring"}, wantErr: engine.ErrCantBeCommander},
		{name: "unknown_card", commanders: []string{"Atraxa, Praetors' Voice", "Black Lotus"}, wantErr: engine.ErrUnknownCard},
		{name: "one_player", commanders: []string{"Atraxa, Praetors' Voice"}, wantErr: engine.ErrTooFewPlayers},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := engine.NewCommanderGame(tc.commanders); !errors.Is(err, tc.wantErr) {
				t.Errorf("NewCommanderGame(%q) error = %v, want %v", tc.commanders, err, tc.wantErr)
			}
		})
	}
}

// TestRule903_8_CommanderIsCastFromTheCommandZone checks 903.8, 601.2a: a player may cast their commander from the command zone, paying its mana cost;
// it resolves onto the battlefield under their control like any creature spell (608.3a).
func TestRule903_8_CommanderIsCastFromTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	addMana(g, atraxaCost()...)

	if err := g.CastCommander(0); err != nil {
		t.Fatalf("CastCommander(0) returned unexpected error: %v", err)
	}

	if got, want := g.Stack(), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
	if got := g.CommandZone(0); len(got) != 0 {
		t.Errorf("CommandZone(0) = %q, want empty", got)
	}
	for _, c := range allColors() {
		if got := g.ManaInPool(0, c); got != 0 {
			t.Errorf("ManaInPool(0, %v) after paying {W}{U}{B}{G} = %d, want 0", c, got)
		}
	}
	passAll(g)
	if got, want := permanentNames(g, 0), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) after the commander resolved = %q, want %q", got, want)
	}
}

// TestRule903_8_OnlyACommanderInTheCommandZoneIsCastFromIt checks 903.8: a player casts from the command zone only a commander of theirs that is there,
// so not one already on the stack, and nothing in a game where they have no commander.
func TestRule903_8_OnlyACommanderInTheCommandZoneIsCastFromIt(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	addMana(g, atraxaCost()...)
	addMana(g, atraxaCost()...)
	if err := g.CastCommander(0); err != nil {
		t.Fatalf("CastCommander(0) returned unexpected error: %v", err)
	}
	if err := g.CastCommander(0); !errors.Is(err, engine.ErrNotInCommandZone) {
		t.Errorf("CastCommander(0) with the commander on the stack error = %v, want %v", err, engine.ErrNotInCommandZone)
	}

	noCommander := mustNewGameInMainPhase(t)
	if err := noCommander.CastCommander(0); !errors.Is(err, engine.ErrNotInCommandZone) {
		t.Errorf("CastCommander(0) in a game started with NewGame error = %v, want %v", err, engine.ErrNotInCommandZone)
	}
}

// TestRule903_9a_CommanderInTheGraveyardReturnsToTheCommandZone checks 903.9a, 704.3: a commander put into its owner's graveyard may be put into the command zone
// the next time state-based actions are checked; the engine always has the owner do so.
func TestRule903_9a_CommanderInTheGraveyardReturnsToTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	addMana(g, atraxaCost()...)
	commander := mustCastCommander(t, g)

	mustLoseInCombat(t, g, commander)

	if got, want := g.CommandZone(0), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("CommandZone(0) after the commander died = %q, want %q", got, want)
	}
	if got := g.Graveyard(0); len(got) != 0 {
		t.Errorf("Graveyard(0) after the commander died = %q, want empty", got)
	}
	if got := permanentNames(g, 0); len(got) != 0 {
		t.Errorf("Permanents(0) after the commander died = %q, want empty", got)
	}
}

// TestRule903_9a_CommanderInExileReturnsToTheCommandZone checks 903.9a: a commander put into exile may be put into the command zone
// the next time state-based actions are checked; the engine always has the owner do so.
func TestRule903_9a_CommanderInExileReturnsToTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	addMana(g, atraxaCost()...)
	commander := mustCastCommander(t, g)
	engine.ExilePermanent(g, commander)

	g.PassPriority() // state-based actions are checked as player 1 would receive priority

	if got, want := g.CommandZone(0), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("CommandZone(0) after the commander was exiled = %q, want %q", got, want)
	}
	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() after the commander was exiled = %q, want empty", got)
	}
}

// TestRule903_8_CommanderTax checks 903.8, 601.2f: casting a commander from the command zone costs {2} more for each previous time its owner cast it from there this game.
func TestRule903_8_CommanderTax(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	addMana(g, atraxaCost()...)
	mustLoseInCombat(t, g, mustCastCommander(t, g))
	mustPassUntil(t, g, 5, engine.StepPostcombatMain)
	addMana(g, atraxaCost()...)
	addMana(g, engine.ColorColorless)

	if err := g.CastCommander(0); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastCommander(0) the second time with {G}{W}{U}{B}{C} error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	addMana(g, engine.ColorColorless)
	if err := g.CastCommander(0); err != nil {
		t.Fatalf("CastCommander(0) the second time with {G}{W}{U}{B}{C}{C} returned unexpected error: %v", err)
	}
	if got, want := g.Stack(), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
	if got := g.ManaInPool(0, engine.ColorColorless); got != 0 {
		t.Errorf("ManaInPool(0, %v) after paying the commander tax = %d, want 0", engine.ColorColorless, got)
	}
}

// TestRule903_10a_CombatDamageFromACommanderIsTracked checks 903.10a: the game keeps count of the combat damage each commander deals each player over the course of the game,
// besides the life it makes them lose (120.3a).
func TestRule903_10a_CombatDamageFromACommanderIsTracked(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)

	mustHitWithCommander(t, g, 1)

	if got := g.CommanderDamage(1, 0); got != 4 {
		t.Errorf("CommanderDamage(1, 0) after Atraxa hit player 1 = %d, want 4", got)
	}
	if got := g.CommanderDamage(1, 2); got != 0 {
		t.Errorf("CommanderDamage(1, 2) = %d, want 0", got)
	}
	if got := g.Life(1); got != 36 {
		t.Errorf("Life(1) = %d, want 36", got)
	}
}

// TestRule704_6c_TwentyOneCommanderDamageLoses checks 704.6c, 903.10a: a player who has been dealt 21 or more combat damage by the same commander loses the game
// the next time state-based actions are checked, whatever their life total.
func TestRule704_6c_TwentyOneCommanderDamageLoses(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	engine.DealCommanderDamage(g, 1, 0, 17)

	mustHitWithCommander(t, g, 1)

	if got := g.CommanderDamage(1, 0); got != 21 {
		t.Errorf("CommanderDamage(1, 0) = %d, want 21", got)
	}
	if !g.HasLost(1) {
		t.Errorf("HasLost(1) with 21 combat damage from player 0's commander at %d life = false, want true", g.Life(1))
	}
}

// TestRule903_10a_CommanderDamageAddsUpPerCommander checks 903.10a: only the combat damage dealt by the same commander adds up toward 21,
// not the damage that different commanders dealt the player.
func TestRule903_10a_CommanderDamageAddsUpPerCommander(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	engine.DealCommanderDamage(g, 1, 2, 20)

	mustHitWithCommander(t, g, 1)

	if g.HasLost(1) {
		t.Errorf("HasLost(1) with 20 combat damage from player 2's commander and 4 from player 0's = true, want false")
	}
}

// TestRule903_4_ArcaneSignetAddsAColorOfTheCommandersIdentity checks 903.4, 605.3b: Arcane Signet's "{T}: Add one mana of any color in your commander's color identity"
// adds one mana of the color its controller chooses among the colors of the mana symbols in their commander's mana cost.
func TestRule903_4_ArcaneSignetAddsAColorOfTheCommandersIdentity(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	signet := engine.PutOntoBattlefield(g, 0, "Arcane Signet")

	if err := g.TapForManaOfColor(0, signet, engine.ColorBlack); err != nil {
		t.Fatalf("TapForManaOfColor(0, Arcane Signet, %v) returned unexpected error: %v", engine.ColorBlack, err)
	}

	if tapped, ok := g.IsTapped(signet); !tapped || !ok {
		t.Errorf("IsTapped(Arcane Signet) = %t, %t, want true, true", tapped, ok)
	}
	if got := g.ManaInPool(0, engine.ColorBlack); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1", engine.ColorBlack, got)
	}
}

// TestRule903_4_ColorOutsideTheCommandersIdentityCantBeChosen checks 903.4, 105.2c: Arcane Signet can't add a color outside its controller's commander's color identity,
// nor colorless mana, which has no color; the illegal activation is undone (605.3a, 734), so it stays untapped.
// A permanent without that ability can't be tapped for it either.
func TestRule903_4_ColorOutsideTheCommandersIdentityCantBeChosen(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		card    string
		color   engine.Color
		wantErr error
	}{
		{name: "color_outside_identity", card: "Arcane Signet", color: engine.ColorRed, wantErr: engine.ErrColorNotInIdentity},
		{name: "colorless", card: "Arcane Signet", color: engine.ColorColorless, wantErr: engine.ErrColorNotInIdentity},
		{name: "no_such_ability", card: "Island", color: engine.ColorBlue, wantErr: engine.ErrNoManaAbility},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewCommanderGameInMainPhase(t)
			id := engine.PutOntoBattlefield(g, 0, tc.card)

			if err := g.TapForManaOfColor(0, id, tc.color); !errors.Is(err, tc.wantErr) {
				t.Errorf("TapForManaOfColor(0, %s, %v) error = %v, want %v", tc.card, tc.color, err, tc.wantErr)
			}
			if tapped, _ := g.IsTapped(id); tapped {
				t.Errorf("IsTapped(%s) after an illegal activation = true, want false", tc.card)
			}
			if got := g.ManaInPool(0, tc.color); got != 0 {
				t.Errorf("ManaInPool(0, %v) = %d, want 0", tc.color, got)
			}
		})
	}
}

// TestRule903_4f_ArcaneSignetAddsNoManaWithoutACommander checks 903.4f: without a commander, the color identity Arcane Signet refers to is undefined,
// so its ability can still be activated, tapping it, but adds no mana.
func TestRule903_4f_ArcaneSignetAddsNoManaWithoutACommander(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	signet := engine.PutOntoBattlefield(g, 0, "Arcane Signet")

	if err := g.TapForManaOfColor(0, signet, engine.ColorBlue); err != nil {
		t.Fatalf("TapForManaOfColor(0, Arcane Signet, %v) without a commander returned unexpected error: %v", engine.ColorBlue, err)
	}

	if tapped, ok := g.IsTapped(signet); !tapped || !ok {
		t.Errorf("IsTapped(Arcane Signet) = %t, %t, want true, true", tapped, ok)
	}
	for _, c := range allColors() {
		if got := g.ManaInPool(0, c); got != 0 {
			t.Errorf("ManaInPool(0, %v) = %d, want 0", c, got)
		}
	}
}

// mustCastCommander has the active player cast their commander from the command zone with the mana in their pool, then has every player pass so it resolves;
// it returns the permanent the commander becomes.
func mustCastCommander(t *testing.T, g *engine.Game) engine.ObjectID {
	t.Helper()

	p := g.ActivePlayer()
	if err := g.CastCommander(p); err != nil {
		t.Fatalf("CastCommander(%d) returned unexpected error: %v", p, err)
	}
	passAll(g)
	perms := g.Permanents(p)
	if len(perms) == 0 {
		t.Fatalf("Permanents(%d) after the commander resolved = %+v, want the commander last", p, perms)
	}
	return perms[len(perms)-1].ID
}

// mustLoseInCombat plays on to player 0's next turn, where the creature, which player 0 cast on turn 1, attacks player 1 and dies blocked by two Hill Giants;
// the game then stands in the combat damage step of turn 5.
func mustLoseInCombat(t *testing.T, g *engine.Game, creature engine.ObjectID) {
	t.Helper()

	giants := []engine.ObjectID{engine.PutOntoBattlefield(g, 1, "Hill Giant"), engine.PutOntoBattlefield(g, 1, "Hill Giant")}
	mustPassUntil(t, g, 5, engine.StepDeclareAttackers)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: creature, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: giants[0], Attacker: creature}, engine.Block{Blocker: giants[1], Attacker: creature})
	passAll(g)
	if got := g.Step(); got != engine.StepCombatDamage {
		t.Fatalf("Step() after blocking = %v, want %v", got, engine.StepCombatDamage)
	}
}

// mustHitWithCommander has player 0 cast Atraxa, their commander, on turn 1 with mana put in their pool for it,
// then plays on to their next turn, where Atraxa attacks the defending player unblocked; the game then stands in the combat damage step of turn 5.
func mustHitWithCommander(t *testing.T, g *engine.Game, defender int) {
	t.Helper()

	addMana(g, atraxaCost()...)
	commander := mustCastCommander(t, g)
	mustPassUntil(t, g, 5, engine.StepDeclareAttackers)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: commander, Defender: defender})
	mustPassUntil(t, g, 5, engine.StepCombatDamage)
}

// atraxa is player 0's commander in the games mustNewCommanderGameInMainPhase starts.
const atraxa = "Atraxa, Praetors' Voice"

// atraxaCost returns the mana that pays Atraxa's mana cost, {G}{W}{U}{B}.
func atraxaCost() []engine.Color {
	return []engine.Color{engine.ColorGreen, engine.ColorWhite, engine.ColorBlue, engine.ColorBlack}
}

// mustNewCommanderGameInMainPhase starts a four-player Commander game in which every player has a library to draw from and Atraxa as their commander,
// and moves it to player 0's first precombat main phase.
func mustNewCommanderGameInMainPhase(t *testing.T) *engine.Game {
	t.Helper()

	commanders := []string{atraxa, atraxa, atraxa, atraxa}
	g, err := engine.NewCommanderGame(commanders)
	if err != nil {
		t.Fatalf("NewCommanderGame(%q) returned unexpected error: %v", commanders, err)
	}
	for p := range g.PlayerCount() {
		engine.PutOnTopOfLibrary(g, p, "Island", "Island", "Island", "Island", "Island")
	}
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	return g
}

// addMana puts the mana in player 0's mana pool.
func addMana(g *engine.Game, mana ...engine.Color) {
	for _, c := range mana {
		engine.AddMana(g, 0, c)
	}
}
