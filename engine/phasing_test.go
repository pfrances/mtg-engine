package engine_test

// Phasing (702.26), with the mode of Brokers Confluence: "Target creature phases out. (Treat it and anything attached to it as though they don't exist
// until its controller's next turn.)"

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// brokersPhasesOut is the index of Brokers Confluence's mode "Target creature phases out".
const brokersPhasesOut = 1

// mustPhaseOut has player 0 cast Brokers Confluence choosing to proliferate twice and to phase the creature out, {2}{G}{W}{U}, and the spell resolve.
func mustPhaseOut(t *testing.T, g *engine.Game, creature engine.ObjectID) {
	t.Helper()

	mustCastWith(t, g, 0, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, brokersPhasesOut}, Targets: oneEach(engine.TargetObject(creature))},
		engine.ColorColorless, engine.ColorColorless, engine.ColorGreen, engine.ColorWhite, engine.ColorBlue)
	resolveStack(t, g)
	if !g.IsPhasedOut(creature) {
		t.Fatalf("IsPhasedOut(%s) = false, want Brokers Confluence to have phased it out", g.Name(creature))
	}
}

// TestRule702_26b_PhasedOutPermanentIsTreatedAsThoughItDoesNotExist checks 702.26b: a phased-out creature isn't among its controller's permanents, and can't be targeted.
func TestRule702_26b_PhasedOutPermanentIsTreatedAsThoughItDoesNotExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears, giant := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Hill Giant")

	mustPhaseOut(t, g, bears)

	if got, want := g.Permanents(1), []engine.ObjectID{giant}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want Hill Giant alone", names(g, got))
	}
	swords := engine.PutInHand(g, 0, "Swords to Plowshares")[0]
	options := g.CastOptions(0, swords, engine.CastChoices{})
	if got, want := options.Modes[0].Targets[0].Candidates, []engine.Target{engine.TargetObject(giant)}; !slices.Equal(got, want) {
		t.Errorf("Swords to Plowshares can target %v, want %v: not the phased-out Grizzly Bears", got, want)
	}
	if err := g.CastSpell(0, swords, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}); err == nil {
		t.Errorf("CastSpell(Swords to Plowshares on the phased-out Grizzly Bears) = nil, want an error")
	}
}

// TestRule502_1_PhasedOutPermanentPhasesInDuringItsControllersUntapStep checks 502.1, 702.26a, 702.26d: a permanent phased out under a player's control phases in
// during their next untap step, not during another player's, as the same object, in its place among the permanents in the order they entered the battlefield, and with its counters.
func TestRule502_1_PhasedOutPermanentPhasesInDuringItsControllersUntapStep(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	engine.PutCounters(g, bears, engine.CounterKindPlusOnePlusOne, 1)
	mustPhaseOut(t, g, bears)

	mustPassUntil(t, g, 2, engine.StepUpkeep)
	if got, want := g.Permanents(2), []engine.ObjectID{giant}; !g.IsPhasedOut(bears) || !slices.Equal(got, want) {
		t.Fatalf("on player 1's turn, IsPhasedOut(Grizzly Bears) = %t, Permanents(2) = %q, want it still phased out", g.IsPhasedOut(bears), names(g, got))
	}
	mustPassUntil(t, g, 3, engine.StepUpkeep)

	if got, want := g.Permanents(2), []engine.ObjectID{bears, giant}; g.IsPhasedOut(bears) || !slices.Equal(got, want) {
		t.Fatalf("on player 2's turn, IsPhasedOut(Grizzly Bears) = %t, Permanents(2) = %q, want the same Grizzly Bears phased in, then Hill Giant", g.IsPhasedOut(bears), names(g, got))
	}
	if got := g.Counters(bears, engine.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 1: counters remain on a phased-out permanent", got)
	}
	if got := g.Power(bears); got != 3 {
		t.Errorf("Power(Grizzly Bears) = %d, want 3", got)
	}
}

// TestRule502_1_PhasedInPermanentDoesntPhaseInAgain checks 502.1, 702.26c: a permanent that phased in during its controller's untap step is no longer phased out,
// so nothing phases in during the untap step of player 0, under whom nothing phased out, and the battlefield lists it once.
func TestRule502_1_PhasedInPermanentDoesntPhaseInAgain(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	mustPhaseOut(t, g, bears)
	mustPassUntil(t, g, 3, engine.StepUpkeep) // player 2's turn: the Grizzly Bears phase in

	mustPassUntil(t, g, 5, engine.StepUpkeep) // player 0's turn

	if got, want := g.Permanents(2), []engine.ObjectID{bears, giant}; !slices.Equal(got, want) {
		t.Errorf("on player 0's next turn, Permanents(2) = %q, want Grizzly Bears once, then Hill Giant", names(g, got))
	}
}

// TestRule506_4_PhasedOutAttackerIsRemovedFromCombat checks 506.4, 702.26b: an attacking creature that phases out is removed from combat, and deals no combat damage.
func TestRule506_4_PhasedOutAttackerIsRemovedFromCombat(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	life := g.Life(1)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 1})

	mustPhaseOut(t, g, giant)
	mustPassUntil(t, g, 1, engine.StepEnd)

	if got := g.Life(1); got != life {
		t.Errorf("Life(1) = %d, want %d: the phased-out Hill Giant was removed from combat", got, life)
	}
}

// TestRule702_26e_EffectResolvedWhilePhasedOutDoesNotAffectIt checks 702.26e: a phased-out creature isn't in the set of objects a continuous effect resolved while it is
// phased out modifies, so Toxic Deluge kills the creatures that are there, and leaves it as it was.
func TestRule702_26e_EffectResolvedWhilePhasedOutDoesNotAffectIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	phased, other := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPhaseOut(t, g, phased)

	mustCastWith(t, g, 0, "Toxic Deluge", engine.CastChoices{X: 2}, engine.ColorColorless, engine.ColorColorless, engine.ColorBlack)
	resolveStack(t, g)

	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Grizzly Bears"}) || slices.Contains(g.Permanents(1), other) {
		t.Fatalf("Graveyard(1) = %q, want the Grizzly Bears that was there", got)
	}
	if got, want := []int{g.Power(phased), g.Toughness(phased)}, []int{2, 2}; !slices.Equal(got, want) {
		t.Errorf("phased-out Grizzly Bears is %v, want %v: Toxic Deluge resolved while it was phased out", got, want)
	}
}

// TestRule702_26f_EffectOnPhasedOutPermanentAppliesOnceItPhasesIn checks 702.26f, 702.26d: an effect that applied to a permanent before it phased out applies to it again
// once it phases in, if it hasn't expired: the permanent didn't leave the battlefield.
func TestRule702_26f_EffectOnPhasedOutPermanentAppliesOnceItPhasesIn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	liliana := putWalker(g, 0, "Liliana, the Last Hope", 3)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	if err := g.ActivateAbility(0, liliana, 0, engine.CastChoices{Targets: oneEach(engine.TargetObject(giant))}); err != nil {
		t.Fatalf("ActivateAbility(0, Liliana, 0) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	mustPhaseOut(t, g, giant)

	mustPassUntil(t, g, 2, engine.StepUpkeep)

	if got, want := []int{g.Power(giant), g.Toughness(giant)}, []int{1, 2}; g.IsPhasedOut(giant) || !slices.Equal(got, want) {
		t.Errorf("phased-in Hill Giant is %v, phased out %t, want %v: -2/-1 until Liliana's controller's next turn", got, g.IsPhasedOut(giant), want)
	}
}

// TestRule702_26f_ForAsLongAsYouControlEndsAsThePermanentPhasesOut checks 702.26f, 611.2b: Kellogg's "for as long as you control Kellogg" ends as Kellogg phases out,
// as its controller no longer controls it, and doesn't begin again once Kellogg phases in.
func TestRule702_26f_ForAsLongAsYouControlEndsAsThePermanentPhasesOut(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 5)
	mustStealWithKellogg(t, g, kellogg, tokens, bears)

	mustPhaseOut(t, g, kellogg)
	if !controls(g, 1, bears) {
		t.Fatalf("Permanents(1) = %q, want Grizzly Bears back", permanentNames(g, 1))
	}
	mustPassUntil(t, g, 3, engine.StepUpkeep)

	if !controls(g, 0, kellogg) || !controls(g, 1, bears) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Kellogg phased in and Grizzly Bears still player 1's", permanentNames(g, 0), permanentNames(g, 1))
	}
}

// TestRule702_26g_AuraPhasesOutIndirectlyWithItsHost checks 702.26g, 702.26d: Control Magic phases out with the creature it enchants, and in with it, still attached,
// and its controller has controlled the creature continuously since their turn began, phasing being no change of control.
func TestRule702_26g_AuraPhasesOutIndirectlyWithItsHost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, engine.ColorColorless, engine.ColorColorless, engine.ColorBlue, engine.ColorBlue)
	resolveStack(t, g)
	magic := g.Permanents(0)[1]
	if g.Name(magic) != "Control Magic" {
		t.Fatalf("Permanents(0) = %q, want Grizzly Bears, then Control Magic", permanentNames(g, 0))
	}

	mustPhaseOut(t, g, bears)
	if !g.IsPhasedOut(magic) || len(g.Permanents(0)) != 0 || !slices.Equal(names(g, g.Graveyard(0)), []string{"Brokers Confluence"}) {
		t.Fatalf("IsPhasedOut(Control Magic) = %t, Permanents(0) = %q, Graveyard(0) = %q, want Control Magic phased out with Grizzly Bears",
			g.IsPhasedOut(magic), permanentNames(g, 0), names(g, g.Graveyard(0)))
	}
	mustPassUntil(t, g, 2, engine.StepUpkeep)
	if !g.IsPhasedOut(bears) {
		t.Fatalf("IsPhasedOut(Grizzly Bears) = false on player 1's turn, want it phased out until player 0's")
	}
	mustPassUntil(t, g, 5, engine.StepUpkeep)

	if !controls(g, 0, bears) || !controls(g, 0, magic) || g.AttachedTo(magic) != bears {
		t.Fatalf("Permanents(0) = %q, AttachedTo(Control Magic) = %d, want both phased in, Control Magic on Grizzly Bears %d", permanentNames(g, 0), g.AttachedTo(magic), bears)
	}
	if !g.CanAttack(bears) {
		t.Errorf("CanAttack(Grizzly Bears) = false, want true: phasing doesn't change its controller (702.26d, 302.6)")
	}
}

// TestRule702_26g_AttachmentPhasesInWithItsHostNotUnderItsController checks 702.26g: player 1's Rune of Flight, which phased out with player 0's Hill Giant,
// doesn't phase in during player 1's untap step, but with the Hill Giant during player 0's, still attached to it.
func TestRule702_26g_AttachmentPhasesInWithItsHostNotUnderItsController(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	runeOfFlight := engine.PutOntoBattlefield(g, 1, "Rune of Flight")
	engine.Attach(g, runeOfFlight, giant)
	resolveStack(t, g) // Rune of Flight's enters trigger
	mustPhaseOut(t, g, giant)

	mustPassUntil(t, g, 2, engine.StepUpkeep)
	if !g.IsPhasedOut(runeOfFlight) {
		t.Fatalf("IsPhasedOut(Rune of Flight) = false on player 1's turn, Graveyard(1) = %q, want it phased out with Hill Giant", names(g, g.Graveyard(1)))
	}
	mustPassUntil(t, g, 5, engine.StepUpkeep)

	if !controls(g, 1, runeOfFlight) || g.AttachedTo(runeOfFlight) != giant || !engine.HasKeyword(g, giant, engine.KeywordFlying) {
		t.Errorf("Permanents(1) = %q, AttachedTo(Rune of Flight) = %d, want Rune of Flight phased in on Hill Giant %d, which flies", permanentNames(g, 1), g.AttachedTo(runeOfFlight), giant)
	}
}

// TestRule514_2_DamageIsRemovedFromPhasedOutPermanents checks 514.2: damage marked on a phased-out permanent is removed in the cleanup step, so it phases in with none.
func TestRule514_2_DamageIsRemovedFromPhasedOutPermanents(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	dreadmaw := engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw")
	mustCastWith(t, g, 0, "Scorching Dragonfire", engine.CastChoices{Targets: oneEach(engine.TargetObject(dreadmaw))}, engine.ColorColorless, engine.ColorRed)
	resolveStack(t, g)
	mustPhaseOut(t, g, dreadmaw)

	mustPassUntil(t, g, 2, engine.StepUpkeep)

	if got := g.Damage(dreadmaw); got != 0 || g.IsPhasedOut(dreadmaw) {
		t.Errorf("Damage(Colossal Dreadmaw) = %d, phased out %t, want 0, phased in", got, g.IsPhasedOut(dreadmaw))
	}
}

// TestRule702_26k_PhasedOutPermanentLeavesTheGameWithItsOwner checks 702.26k, 800.4a: a phased-out permanent owned by a player who leaves the game leaves it too.
func TestRule702_26k_PhasedOutPermanentLeavesTheGameWithItsOwner(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPhaseOut(t, g, bears)

	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)

	if !g.HasLost(1) || g.IsPhasedOut(bears) {
		t.Errorf("HasLost(1) = %t, IsPhasedOut(Grizzly Bears) = %t, want player 1 gone, with the Grizzly Bears", g.HasLost(1), g.IsPhasedOut(bears))
	}
}

// TestRule702_26n_PermanentPhasedOutUnderAPlayerWhoLeftPhasesInAfterTheirTurnWouldHaveBegun checks 702.26n, 800.4a: a creature player 0 stole and phased out,
// whose owner is player 2, stays phased out as player 0 leaves the game, the effect that gave it to them ending, and phases in during the untap step after
// player 0's next turn would have begun, under its owner's control.
func TestRule702_26n_PermanentPhasedOutUnderAPlayerWhoLeftPhasesInAfterTheirTurnWouldHaveBegun(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustCastWith(t, g, 0, "Act of Treason", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, engine.ColorColorless, engine.ColorColorless, engine.ColorRed)
	resolveStack(t, g)
	mustPhaseOut(t, g, bears)
	engine.SetLife(g, 0, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(0) || !g.IsPhasedOut(bears) {
		t.Fatalf("HasLost(0) = %t, IsPhasedOut(Grizzly Bears) = %t, want player 0 gone and the Grizzly Bears still phased out", g.HasLost(0), g.IsPhasedOut(bears))
	}

	mustPassUntil(t, g, 4, engine.StepUpkeep) // player 3's turn, the last before player 0's would have begun
	if !g.IsPhasedOut(bears) {
		t.Fatalf("IsPhasedOut(Grizzly Bears) = false on player 3's turn, want it phased out until player 0's turn would have begun")
	}
	mustPassUntil(t, g, 5, engine.StepUpkeep) // player 1's turn, where player 0's would have begun

	if !controls(g, 2, bears) {
		t.Errorf("IsPhasedOut(Grizzly Bears) = %t, Permanents(2) = %q, want it phased in under its owner's control", g.IsPhasedOut(bears), permanentNames(g, 2))
	}
}

// TestRule702_26d_PhasingInUnderTheControlEffectThatStillAppliesIsNoChangeOfControl checks 702.26d, 702.26f, 302.6: player 0's Control Magic takes player 2's
// Llanowar Elves; player 1's Act of Treason takes them and player 1 phases them out. Act of Treason ends in turn 2's cleanup step: player 0 controls them from then on,
// phased out or not. They phase in during player 1's untap step, in turn 6; in turn 7, player 0 has controlled them since their turn 5 began, and taps them for mana.
func TestRule702_26d_PhasingInUnderTheControlEffectThatStillAppliesIsNoChangeOfControl(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elves := engine.PutOntoBattlefield(g, 2, "Llanowar Elves")
	blue := engine.ColorBlue
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(engine.TargetObject(elves))}, engine.ColorColorless, engine.ColorColorless, blue, blue)
	resolveStack(t, g)
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustCastWith(t, g, 1, "Act of Treason", engine.CastChoices{Targets: oneEach(engine.TargetObject(elves))}, engine.ColorColorless, engine.ColorColorless, engine.ColorRed)
	resolveStack(t, g)
	mustCastWith(t, g, 1, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, brokersPhasesOut}, Targets: oneEach(engine.TargetObject(elves))},
		engine.ColorColorless, engine.ColorColorless, engine.ColorGreen, engine.ColorWhite, blue)
	resolveStack(t, g)
	mustPassUntil(t, g, 7, engine.StepUpkeep)
	if !controls(g, 0, elves) {
		t.Fatalf("Permanents(0) = %q, want the Elves phased in under Control Magic", permanentNames(g, 0))
	}
	mustPassToPlayer(t, g, 0)

	if err := g.TapForMana(0, elves, engine.ManaChoice{}); err != nil {
		t.Errorf("TapForMana(0, Llanowar Elves) in turn 7 returned unexpected error: %v, want none: player 0 has controlled them since Act of Treason ended in turn 2", err)
	}
}

// TestRule702_26d_PhasingIsNoZoneChange checks 702.26d: a creature phasing out doesn't die, and phasing in doesn't enter, so Zulaport Cutthroat and Champion of Lambholt
// don't trigger on it.
func TestRule702_26d_PhasingIsNoZoneChange(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	champion := engine.PutOntoBattlefield(g, 0, "Champion of Lambholt")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	life := g.Life(1)

	mustPhaseOut(t, g, bears)
	if got := g.Life(1); got != life {
		t.Errorf("Life(1) = %d, want %d: Zulaport Cutthroat doesn't trigger on a creature phasing out", got, life)
	}
	mustPassUntil(t, g, 5, engine.StepUpkeep)

	if !controls(g, 0, bears) {
		t.Fatalf("Permanents(0) = %q, want Grizzly Bears phased in", permanentNames(g, 0))
	}
	if got := g.Counters(champion, engine.CounterKindPlusOnePlusOne); got != 0 || len(g.Stack()) != 0 {
		t.Errorf("Counters(Champion of Lambholt, +1/+1) = %d, Stack() = %q, want 0 and nothing: Grizzly Bears phasing in doesn't enter", got, names(g, g.Stack()))
	}
}

// TestRule702_26b_PhasedOutPermanentIsNotExiledByADelayedTrigger checks 702.26b, 702.185a: Nova Hellkite cast for its warp cost, phased out, isn't exiled
// as the next end step begins, as nothing can affect it, and stays on the battlefield once it phases in.
func TestRule702_26b_PhasedOutPermanentIsNotExiledByADelayedTrigger(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Thrummingbird")
	mustCastWith(t, g, 0, "Nova Hellkite", engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, engine.ColorRed, engine.ColorColorless, engine.ColorColorless)
	resolveStack(t, g)
	hellkite := permanentNamed(g, 0, "Nova Hellkite")
	mustPhaseOut(t, g, hellkite)

	mustPassUntil(t, g, 1, engine.StepEnd)
	resolveStack(t, g)
	if got := names(g, g.Exile()); slices.Contains(got, "Nova Hellkite") || !g.IsPhasedOut(hellkite) {
		t.Fatalf("Exile() = %q, IsPhasedOut(Nova Hellkite) = %t, want it still phased out", got, g.IsPhasedOut(hellkite))
	}
	mustPassUntil(t, g, 5, engine.StepUpkeep)

	if !controls(g, 0, hellkite) {
		t.Errorf("Permanents(0) = %q, want Nova Hellkite phased in", permanentNames(g, 0))
	}
}

// TestRule800_4a_PhasedOutPermanentALeavingPlayerControlsIsExiled checks 800.4a, 702.26n: player 0 casts player 1's Grizzly Bears through Hostage Taker, phases them out,
// and leaves the game: the Bears, which player 0 still controls, are exiled, and never phase in under the player who left.
func TestRule800_4a_PhasedOutPermanentALeavingPlayerControlsIsExiled(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastWith(t, g, 0, "Hostage Taker", engine.CastChoices{}, engine.ColorColorless, engine.ColorColorless, engine.ColorBlue, engine.ColorBlack)
	resolveStack(t, g)
	exiled := g.Exile()
	if got := names(g, exiled); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Fatalf("Exile() = %q, want the Grizzly Bears Hostage Taker exiled", got)
	}
	mustCastID(t, g, 0, exiled[0], engine.CastChoices{}, engine.ColorGreen, engine.ColorColorless)
	resolveStack(t, g)
	bears := permanentNamed(g, 0, "Grizzly Bears")
	mustPhaseOut(t, g, bears)

	engine.SetLife(g, 0, 0)
	engine.PerformStateBasedActions(g)

	if got := names(g, g.Exile()); !g.HasLost(0) || g.IsPhasedOut(bears) || !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("HasLost(0) = %t, IsPhasedOut(Grizzly Bears) = %t, Exile() = %q, want player 0 gone and the Grizzly Bears exiled", g.HasLost(0), g.IsPhasedOut(bears), got)
	}
}

// TestRule702_26d_ControlEffectEndingWhilePhasedOutIsNoChangeOnceItPhasesIn checks 702.26f, 702.26d, 302.6: player 0 takes player 2's Llanowar Elves with Act of Treason
// and phases them out; the effect ends in the cleanup step, while they are phased out, and they phase in under player 2's control, which they never left as far as player 2
// is concerned: player 2 can tap them for mana at once.
func TestRule702_26d_ControlEffectEndingWhilePhasedOutIsNoChangeOnceItPhasesIn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elves := engine.PutOntoBattlefield(g, 2, "Llanowar Elves")
	mustCastWith(t, g, 0, "Act of Treason", engine.CastChoices{Targets: oneEach(engine.TargetObject(elves))}, engine.ColorColorless, engine.ColorColorless, engine.ColorRed)
	resolveStack(t, g)
	mustPhaseOut(t, g, elves)

	mustPassUntil(t, g, 5, engine.StepUpkeep)
	if !controls(g, 2, elves) {
		t.Fatalf("Permanents(2) = %q, want Llanowar Elves phased in under player 2's control", permanentNames(g, 2))
	}
	mustPassToPlayer(t, g, 2)

	if err := g.TapForMana(2, elves, engine.ManaChoice{}); err != nil {
		t.Errorf("TapForMana(2, Llanowar Elves) returned unexpected error: %v: player 2 has controlled them since before their turn began", err)
	}
}

// TestRule702_26b_PhasedOutPermanentIsInNoZoneACardSees checks 702.26b: a card reading a phased-out permanent sees it in no zone, not on the battlefield.
func TestRule702_26b_PhasedOutPermanentIsInNoZoneACardSees(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPhaseOut(t, g, bears)

	if got := engine.ObjectAsSeen(g, bears).Zone; got != 0 {
		t.Errorf("ObjectAsSeen(Grizzly Bears).Zone = %v, want 0, no zone", got)
	}
}

// TestRule702_26d_PhasingInUnderTheEffectThatGaveItIsNoChangeOfControl checks 702.26d, 302.6: Grizzly Bears Kellogg took, phased out, phase in under the effect that still
// gives them to Kellogg's controller, who has controlled them continuously since their turn began, and can attack with them.
func TestRule702_26d_PhasingInUnderTheEffectThatGaveItIsNoChangeOfControl(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 5)
	mustStealWithKellogg(t, g, kellogg, tokens, bears)
	mustPhaseOut(t, g, bears)

	mustPassUntil(t, g, 3, engine.StepUpkeep)

	if !controls(g, 0, bears) || !g.CanAttack(bears) {
		t.Errorf("Permanents(0) = %q, CanAttack(Grizzly Bears) = %t, want them phased in under Kellogg's effect, able to attack", permanentNames(g, 0), g.CanAttack(bears))
	}
}

// TestRule800_4a_PhasedOutPermanentAnotherPlayerControlsStaysAsAPlayerLeaves checks 800.4a, 702.26d: player 0 casts player 2's Grizzly Bears through Hostage Taker, player 1
// takes them with Control Magic and phases them out, and player 0 leaves the game: the Bears were player 1's as they phased out, so they aren't exiled, and phase in under
// Control Magic during player 1's untap step.
func TestRule800_4a_PhasedOutPermanentAnotherPlayerControlsStaysAsAPlayerLeaves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustCastWith(t, g, 0, "Hostage Taker", engine.CastChoices{}, engine.ColorColorless, engine.ColorColorless, engine.ColorBlue, engine.ColorBlack)
	resolveStack(t, g)
	mustCastID(t, g, 0, g.Exile()[0], engine.CastChoices{}, engine.ColorGreen, engine.ColorColorless)
	resolveStack(t, g)
	bears := permanentNamed(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustCastWith(t, g, 1, "Control Magic", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, engine.ColorColorless, engine.ColorColorless, engine.ColorBlue, engine.ColorBlue)
	resolveStack(t, g)
	mustCastWith(t, g, 1, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, brokersPhasesOut}, Targets: oneEach(engine.TargetObject(bears))},
		engine.ColorColorless, engine.ColorColorless, engine.ColorGreen, engine.ColorWhite, engine.ColorBlue)
	resolveStack(t, g)

	engine.SetLife(g, 0, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(0) || !g.IsPhasedOut(bears) {
		t.Fatalf("HasLost(0) = %t, IsPhasedOut(Grizzly Bears) = %t, Exile() = %q, want player 0 gone and the Grizzly Bears still phased out", g.HasLost(0), g.IsPhasedOut(bears), names(g, g.Exile()))
	}
	mustPassUntil(t, g, 5, engine.StepUpkeep) // player 1's turn, player 0's being skipped

	if !controls(g, 1, bears) {
		t.Errorf("Permanents(1) = %q, want the Grizzly Bears phased in under Control Magic", permanentNames(g, 1))
	}
}

// TestRule800_4c_PhasedOutPermanentWhoseDefaultControllerLeftIsExiledOnceTheEffectEnds checks 800.4c, 702.26n: player 0 casts player 2's Grizzly Bears through Hostage Taker,
// player 1 takes them with Act of Treason and phases them out, and player 0 leaves the game: the Bears stay phased out under Act of Treason, which ends in the cleanup step,
// and as nothing gives them to a player in the game, they are exiled rather than phasing in under the player who left, from player 1's control (800.4b).
func TestRule800_4c_PhasedOutPermanentWhoseDefaultControllerLeftIsExiledOnceTheEffectEnds(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustCastWith(t, g, 0, "Hostage Taker", engine.CastChoices{}, engine.ColorColorless, engine.ColorColorless, engine.ColorBlue, engine.ColorBlack)
	resolveStack(t, g)
	mustCastID(t, g, 0, g.Exile()[0], engine.CastChoices{}, engine.ColorGreen, engine.ColorColorless)
	resolveStack(t, g)
	bears := permanentNamed(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	castActOfTreason(t, g, 1, bears)
	resolveStack(t, g)
	mustCastWith(t, g, 1, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, brokersPhasesOut}, Targets: oneEach(engine.TargetObject(bears))},
		engine.ColorColorless, engine.ColorColorless, engine.ColorGreen, engine.ColorWhite, engine.ColorBlue)
	resolveStack(t, g)
	engine.SetLife(g, 0, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(0) || !g.IsPhasedOut(bears) {
		t.Fatalf("HasLost(0) = %t, IsPhasedOut(Grizzly Bears) = %t, want player 0 gone and the Grizzly Bears still phased out", g.HasLost(0), g.IsPhasedOut(bears))
	}

	mustPassUntil(t, g, 3, engine.StepUpkeep) // Act of Treason ended in the cleanup step of turn 2

	if got := names(g, g.Exile()); g.IsPhasedOut(bears) || !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("IsPhasedOut(Grizzly Bears) = %t, Exile() = %q, want the Grizzly Bears exiled", g.IsPhasedOut(bears), got)
	}
	if o := mustObject(t, g, bears); o.Controller != 1 {
		t.Errorf("Object(the Grizzly Bears as they were).Controller = %d, want 1: they never changed to the control of the player who left", o.Controller)
	}
}

// TestRule800_4a_PhasedOutPermanentWhoseControlEffectEndedIsExiledAsItsDefaultControllerLeaves checks 800.4a, 702.26n: player 0 casts player 2's Grizzly Bears through
// Hostage Taker, player 1 takes them with Act of Treason and phases them out, and Act of Treason ends in the cleanup step while the Bears are phased out: when player 0 then
// leaves the game, no effect gives the Bears to another player, so player 0 still controls them by default and they are exiled, though they phased out under player 1.
func TestRule800_4a_PhasedOutPermanentWhoseControlEffectEndedIsExiledAsItsDefaultControllerLeaves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustCastWith(t, g, 0, "Hostage Taker", engine.CastChoices{}, engine.ColorColorless, engine.ColorColorless, engine.ColorBlue, engine.ColorBlack)
	resolveStack(t, g)
	mustCastID(t, g, 0, g.Exile()[0], engine.CastChoices{}, engine.ColorGreen, engine.ColorColorless)
	resolveStack(t, g)
	bears := permanentNamed(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	castActOfTreason(t, g, 1, bears)
	resolveStack(t, g)
	mustCastWith(t, g, 1, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, brokersPhasesOut}, Targets: oneEach(engine.TargetObject(bears))},
		engine.ColorColorless, engine.ColorColorless, engine.ColorGreen, engine.ColorWhite, engine.ColorBlue)
	resolveStack(t, g)
	mustPassUntil(t, g, 3, engine.StepUpkeep)
	if !g.IsPhasedOut(bears) {
		t.Fatalf("IsPhasedOut(Grizzly Bears) = false, want them still phased out under player 1, whose untap step is over")
	}

	engine.SetLife(g, 0, 0)
	engine.PerformStateBasedActions(g)

	if got := names(g, g.Exile()); !g.HasLost(0) || g.IsPhasedOut(bears) || !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("HasLost(0) = %t, IsPhasedOut(Grizzly Bears) = %t, Exile() = %q, want player 0 gone and the Grizzly Bears exiled", g.HasLost(0), g.IsPhasedOut(bears), got)
	}
}

// TestRule702_26b_APhasedOutAuraIsNotReadAsAttached checks 702.26b, 702.26g: Rune of Flight phases out with the creature it enchants. A permanent that doesn't exist
// is attached to nothing a player can ask about, while reading the phased-out Aura itself, which mentions its status, shows it still attached.
func TestRule702_26b_APhasedOutAuraIsNotReadAsAttached(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	flight := engine.PutOntoBattlefield(g, 1, "Rune of Flight")
	mustAttach(t, g, flight, bears)

	mustPhaseOut(t, g, bears)

	if got := g.AttachedTo(flight); got != 0 {
		t.Errorf("AttachedTo(the phased-out Rune of Flight) = %d, want 0", got)
	}
	if o := mustObject(t, g, flight); !o.PhasedOut || o.AttachedTo != bears {
		t.Errorf("Object(the phased-out Rune of Flight): phased out %t, attached to %d, want phased out, attached to Grizzly Bears (%d)", o.PhasedOut, o.AttachedTo, bears)
	}
}

// testBlink returns the definition of an instant, outside the catalog, that phases out its target, a permanent, naming it times times.
func testBlink(times int) *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Test Blink",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PhaseOut(slices.Repeat(targets, times)...)
			})},
		},
	})
}

// mustBlink has player 0 cast [testBlink] on the permanent, and the spell resolve.
func mustBlink(t *testing.T, g *engine.Game, permanent engine.ObjectID, times int) {
	t.Helper()

	blink := engine.PutCardInHand(g, 0, testBlink(times))
	if err := g.CastSpell(0, blink, engine.CastChoices{Targets: oneEach(engine.TargetObject(permanent))}); err != nil {
		t.Fatalf("CastSpell(0, Test Blink) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
}

// TestRule702_26b_APermanentNamedTwiceAsItPhasesOutPhasesOutOnce checks 702.26b: a permanent an effect names twice phases out once, and phases in once.
func TestRule702_26b_APermanentNamedTwiceAsItPhasesOutPhasesOutOnce(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")

	mustBlink(t, g, giant, 2)

	if !g.IsPhasedOut(giant) || len(g.Permanents(0)) != 0 {
		t.Fatalf("IsPhasedOut(Hill Giant) = %t, Permanents(0) = %q, want it phased out", g.IsPhasedOut(giant), permanentNames(g, 0))
	}
	mustPassUntil(t, g, 5, engine.StepUpkeep)
	if got, want := g.Permanents(0), []engine.ObjectID{giant}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) on its next turn = %v, want %v: the Hill Giant once", got, want)
	}
}

// TestRule702_26a_AnAuraPhasedOutOnItsOwnPhasesInDuringItsOwnControllersUntapStep checks 702.26a, 702.26g: player 0's Rune of Flight, phased out on its own before player 1's Hill Giant it is attached to,
// stays phased out as the Hill Giant phases in during player 1's untap step, and phases in during player 0's, still attached to it.
func TestRule702_26a_AnAuraPhasedOutOnItsOwnPhasesInDuringItsOwnControllersUntapStep(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	runeOfFlight := engine.PutOntoBattlefield(g, 0, "Rune of Flight")
	engine.Attach(g, runeOfFlight, giant)
	resolveStack(t, g) // Rune of Flight's enters trigger
	mustBlink(t, g, runeOfFlight, 1)
	mustBlink(t, g, giant, 1)

	mustPassUntil(t, g, 2, engine.StepUpkeep)
	if g.IsPhasedOut(giant) || !g.IsPhasedOut(runeOfFlight) {
		t.Fatalf("on player 1's turn, IsPhasedOut(Hill Giant) = %t, IsPhasedOut(Rune of Flight) = %t, want the Giant phased in alone", g.IsPhasedOut(giant), g.IsPhasedOut(runeOfFlight))
	}
	mustPassUntil(t, g, 5, engine.StepUpkeep)
	if g.IsPhasedOut(runeOfFlight) || g.AttachedTo(runeOfFlight) != giant {
		t.Errorf("on player 0's turn, IsPhasedOut(Rune of Flight) = %t, AttachedTo(Rune of Flight) = %d, want it phased in on Hill Giant %d", g.IsPhasedOut(runeOfFlight), g.AttachedTo(runeOfFlight), giant)
	}
}

// TestRule702_26b_WhatDidNotMoveHasItsPlaceInTheResults checks 702.26b: exiling a phased-out permanent and another returns the zero LeftZone for the first, which
// doesn't move, then what happened to the other.
func TestRule702_26b_WhatDidNotMoveHasItsPlaceInTheResults(t *testing.T) {
	t.Parallel()

	var got []model.LeftZone
	var ids []engine.ObjectID
	exile := instant("Exile Them", model.Do(func(ctx model.Ctx) {
		ids = ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
		ctx.PhaseOut(ids[0])
		got = ctx.Exile(ids[0], ids[1])
	}))
	cfg, decks := testConfig(t, exile)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, bears)
	engine.PutOntoBattlefield(g, 0, bears)

	mustCastWith(t, g, 0, "Exile Them", engine.CastChoices{})
	mustResolveStack(t, g)

	if len(got) != 2 || got[0] != (model.LeftZone{}) || got[1].Object != ids[1] {
		t.Errorf("Exile = %+v, want the zero one for the phased-out permanent, then the other", got)
	}
}
