package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const escape = "Chronomantic Escape"

// Creatures can't attack Chronomantic Escape's caster until their next turn, those entering after it resolves too, and may still attack their planeswalker (611.2c, 508.1c).
func TestChronomanticEscapeKeepsCreaturesFromAttackingItsCaster(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, escapeStart())
	liliana, bears := g.Permanents(0)[0], g.Permanents(1)[0]
	mustCastAndResolve(t, g, escape)
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Timeline Culler) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	culler := g.Permanents(1)[len(g.Permanents(1))-1]
	mustPassTo(t, g, 4, model.StepDeclareAttackers)

	for _, attacker := range []model.ObjectID{bears, culler} {
		if err := g.DeclareAttackers(1, []model.Attack{{Attacker: attacker, Defender: 0}}); err == nil {
			t.Errorf("DeclareAttackers(%s on the caster) succeeded, want an error", mustObject(t, g, attacker).Name)
		}
	}
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: bears, Defender: 0, Planeswalker: liliana}, {Attacker: culler, Defender: 0, Planeswalker: liliana}}); err != nil {
		t.Errorf("DeclareAttackers(on the caster's planeswalker) returned unexpected error: %v", err)
	}
}

// The restriction ends as its caster's next turn begins (514.2, 611.2a).
func TestChronomanticEscapeEndsAtItsCastersNextTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, escapeStart())
	bears := g.Permanents(1)[0]
	mustCastAndResolve(t, g, escape)
	mustPassTo(t, g, 6, model.StepDeclareAttackers)

	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: bears, Defender: 0}}); err != nil {
		t.Errorf("DeclareAttackers after the caster's next turn returned unexpected error: %v", err)
	}
}

// Chronomantic Escape exiles itself with three time counters as it resolves, so it isn't put into a graveyard (608.2n), and the counters, put on a card in exile,
// aren't changed by what changes those put on permanents and players (122.6).
func TestChronomanticEscapeExilesItselfWithThreeTimeCounters(t *testing.T) {
	t.Parallel()

	s := escapeStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Vorinclex, Monstrous Raider", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	mustCastAndResolve(t, g, escape)

	exiled := g.Exile()
	if got := names(g, exiled); !slices.Equal(got, []string{escape}) {
		t.Fatalf("Exile() = %q, want the Escape", got)
	}
	if got := mustObject(t, g, exiled[0]).Counters.Of(model.CounterKindTime); got != 3 {
		t.Errorf("Object(the Escape).Counters.Of(time) = %d, want 3", got)
	}
	if got := g.Graveyard(0); len(got) != 0 {
		t.Errorf("Graveyard(0) = %q, want nothing", names(g, got))
	}
}

// escapeStart is a start of player 0's precombat main phase with the lands to cast Chronomantic Escape and a planeswalker, against a player with a creature
// to attack with and a haste creature to cast.
func escapeStart() engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{escape}, Library: engine.NewLibrary("Island", "Island", "Island", "Island")},
			{Life: 20, Hand: []string{"Timeline Culler"}, Library: engine.NewLibrary("Island", "Island", "Island", "Island")},
		},
		Battlefield: []engine.Permanent{
			{Card: "Liliana, the Last Hope", Counters: model.Counters{}.With(model.CounterKindLoyalty, 3)},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
			{Card: "Swamp", Owner: 1, EnteredUnder: 1},
			{Card: "Swamp", Owner: 1, EnteredUnder: 1},
		},
	}
	for range 6 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains"})
	}
	return s
}
