package engine

import (
	"fmt"

	"mtg-engine/engine/internal/activating"
	"mtg-engine/engine/internal/ending"
	"mtg-engine/engine/internal/opening"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/priority"
	"mtg-engine/engine/internal/special"
	"mtg-engine/engine/internal/statebased"
	"mtg-engine/model"
)

// act is what a player does, as plain data: it can be done again, in the game or in a clone of it. do must change nothing but the game it is given.
// Each exported method of [Game] that changes the game builds one for [Game.act], with its own copy of what it is given, so that the caller can't change it afterwards.
type act interface {
	do(g *Game) error
}

// drawingHands starts a game of [NewGame]: the opening hands and the mulligans (103.5), the actions taken from them (103.6), then the first turn.
type drawingHands struct{}

func (drawingHands) do(g *Game) error {
	opening.DrawHands(&g.world, (*asks)(g))          // 103.5
	opening.BeginOnBattlefield(&g.world, (*asks)(g)) // 103.6
	g.world.Players.ResetTurnTallies()               // they are drawn in no turn
	g.permanents.ForgetTurnPermanents()              // and these enter in none
	g.world.Layers.Changed()                         // what reads either is computed again
	priority.BeginStep(&g.world, (*asks)(g), model.StepUntap)
	return nil
}

// startingAt starts a game of [NewGameAt], at the step of the active player's turn.
type startingAt struct {
	step   model.Step
	active model.PlayerID
}

func (a startingAt) do(g *Game) error {
	statebased.PerformUntilNone(&g.world, (*asks)(g))
	switch {
	case g.outcome.Over():
	case a.step <= model.StepUpkeep && !g.world.Players.InGame(a.active):
		beginNextTurn(g)
	default:
		priority.BeginStep(&g.world, (*asks)(g), a.step)
	}
	return nil
}

// castingSpell is [Game.CastSpell].
type castingSpell struct {
	player  model.PlayerID
	card    model.ObjectID
	choices CastChoices
}

func (a castingSpell) do(g *Game) error {
	return g.duringAct(func() error {
		_, err := g.casting.Cast(&g.world, (*asks)(g), a.player, a.card, nil, a.choices.Proposal, a.choices.Announced)
		return err
	})
}

// activatingAbility is [Game.ActivateAbility].
type activatingAbility struct {
	player  model.PlayerID
	object  model.ObjectID
	ability int
	choices CastChoices
}

func (a activatingAbility) do(g *Game) error {
	return g.duringAct(func() error {
		return activating.Activate(&g.world, (*asks)(g), a.player, a.object, a.ability, a.choices.Announced)
	})
}

// tappingForMana is [Game.TapForMana].
type tappingForMana struct {
	player    model.PlayerID
	permanent model.ObjectID
	choice    ManaChoice
}

func (a tappingForMana) do(g *Game) error {
	return g.duringAct(func() error {
		return paying.TapForMana(&g.world, (*asks)(g), a.player, a.permanent, paying.ManaChoice(a.choice))
	})
}

// playingLand is [Game.PlayLandAs].
type playingLand struct {
	player model.PlayerID
	card   model.ObjectID
	face   model.Form
}

func (a playingLand) do(g *Game) error {
	return g.duringAct(func() error {
		return special.PlayLand(&g.world, (*asks)(g), a.player, a.card, a.face)
	})
}

// passing is [Game.PassPriority], and [Game.Perform] of the pass.
type passing struct {
	player model.PlayerID
}

func (a passing) do(g *Game) error {
	if err := g.checkInGame(a.player); err != nil {
		return fmt.Errorf("passing priority: %w", err)
	}
	if !priority.Has(&g.world, (*asks)(g), a.player) {
		return fmt.Errorf("passing priority: %w", ErrNoPriority)
	}
	priority.Pass(&g.world, (*asks)(g))
	return nil
}

// declaringAttackers is [Game.DeclareAttackers].
type declaringAttackers struct {
	player  model.PlayerID
	attacks []model.Attack
}

func (a declaringAttackers) do(g *Game) error {
	return g.combat.DeclareAttackers(&g.world, (*asks)(g), a.player, a.attacks)
}

// declaringBlockers is [Game.DeclareBlockers].
type declaringBlockers struct {
	player model.PlayerID
	blocks []model.Block
}

func (a declaringBlockers) do(g *Game) error {
	return g.combat.DeclareBlockers(&g.world, (*asks)(g), a.player, a.blocks)
}

// conceding is [Game.Concede].
type conceding struct {
	player model.PlayerID
}

func (a conceding) do(g *Game) error {
	if err := ending.Concede(&g.world, (*asks)(g), a.player); err != nil {
		return fmt.Errorf("conceding: %w", err)
	}
	return nil
}
