package engine

// Carrying out what [Game.Actions] lists: the player names the action, and the choices it takes are the Chooser's.

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/activating"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/model"
)

// ErrNoSuchAction is returned when a player performs an [Action] of no kind.
var ErrNoSuchAction = errors.New("no such action")

// Perform has player p, who has priority, do the action, as [Game.Actions] lists it: pass, play the land as the face listed, cast the card the way listed,
// suspend the card, or activate the ability, a mana ability included. It reads the action's Kind, Object, Proposal and Ability, not what it says of the cost.
// The choices casting or activating takes, the Chooser makes as they are announced (601.2b-d, 602.2b): for a spell with a cost paid any number of times,
// how many times it is paid ([model.ActionChooseTimes]), the value of X ([model.ActionChooseX]),
// then the modes, the targets, the division among them ([model.ActionDivide]) and what is named for the cost; for a mana ability, the color it adds ([model.ActionAddMana]).
// X is asked, for a spell, among every value the rules allow up to the most the player could pay, one whose cost they can't pay once the targets are chosen being refused (601.2h);
// for an ability, whose cost doesn't depend on its targets, among [choices.Options].X.
// An action that can't be done returns the error of [Game.PlayLandAs], [Game.CastSpell], [Game.ActivateAbility] or [Game.TapForMana], or why the card can't be suspended or the permanent turned face up ([ErrNoSuspend], [ErrNoTurnFaceUp]), and changes nothing (601.2e);
// passing without priority returns [ErrNoPriority]. A mana ability with no color to add, as one of a commander's color identity has for a colorless commander, adds none (903.4f, 106.5),
// where [Game.TapForMana] asks for a color.
func (g *Game) Perform(p model.PlayerID, a Action) error {
	a.Optional = slices.Clone(a.Optional)
	return g.act(func(g *Game) error { return g.perform(p, a) })
}

// perform does the action of [Game.Perform].
func (g *Game) perform(p model.PlayerID, a Action) error {
	switch a.Kind {
	case ActionKindPass:
		if err := g.checkInGame(p); err != nil {
			return fmt.Errorf("passing priority: %w", err)
		}
		if !g.turn.HasPriority((*turnPort)(g), p) {
			return fmt.Errorf("passing priority: %w", ErrNoPriority)
		}
		g.turn.PassPriority((*turnPort)(g))
		return nil
	case ActionKindPlayLand:
		return activating.PlayLand((*activatingPort)(g), p, a.Object, a.Way.Form)
	case ActionKindCast:
		return g.casting.Perform((*castingPort)(g), p, a.Object, a.Proposal)
	case ActionKindActivate:
		return activating.Perform((*activatingPort)(g), p, a.Object, a.Ability)
	case ActionKindSuspend:
		return activating.Suspend((*activatingPort)(g), p, a.Object)
	case ActionKindTurnFaceUp:
		return activating.TurnFaceUp((*activatingPort)(g), p, a.Object)
	case ActionKindMana:
		return paying.ActivateChoosing((*payingPort)(g), p, a.Object, a.Ability)
	}
	return fmt.Errorf("performing an action of kind %d: %w", a.Kind, ErrNoSuchAction)
}
