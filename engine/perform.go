package engine

// Carrying out what [Game.Actions] lists: the player names the action, and the choices it takes are the Chooser's.

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/activating"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/priority"
	"mtg-engine/engine/internal/special"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// ErrNoSuchAction is returned when a player performs an [Action] of no kind.
var ErrNoSuchAction = errors.New("no such action")

// Perform has player p, who has priority, do the action, as [Game.Actions] lists it: pass, play the land as the face listed, cast the card the way listed,
// suspend the card, or activate the ability, a mana ability included. It reads the action's Kind, Object, Proposal and Ability, not what it says of the cost.
// An action listed earlier does what it listed or nothing: its ability is the one it named whatever abilities the object has gained or lost since (113.2c),
// refused if the object has it no longer, and an object that has changed zones is a new one, which the action isn't about (400.7).
// The choices casting or activating takes, the Chooser makes as they are announced (601.2b-d, 602.2b): for a spell with costs paid any number of times,
// how many times each is paid ([model.ActionChooseTimes]), the value of X ([model.ActionChooseX]),
// then the modes, the targets, the division among them ([model.ActionDivide]) and what is named for the cost; for a mana ability, the color it adds, or
// that of each mana for one that adds them in any combination of colors ([model.ActionAddMana]).
// X is asked, for a spell, among every value the rules allow up to the most the player could pay, one whose cost they can't pay once the targets are chosen being refused (601.2h);
// for an ability, whose cost doesn't depend on its targets, among [choices.Options].X.
// An action that can't be done returns the error of [Game.PlayLandAs], [Game.CastSpell], [Game.ActivateAbility] or [Game.TapForMana], or why the card can't be suspended or the permanent turned face up ([ErrNoSuspend], [ErrNoTurnFaceUp]), and changes nothing (601.2e), but for what [ErrNotReversed] says;
// passing without priority returns [ErrNoPriority]. A mana ability with no color to add, as one of a commander's color identity has for a colorless commander, adds none (903.4f, 106.5),
// where [Game.TapForMana] asks for a color.
func (g *Game) Perform(p model.PlayerID, a Action) error {
	a.Optional = slices.Clone(a.Optional)
	return g.act(performing{player: p, kind: a.Kind, object: a.Object, ability: a.Ability, byMorph: a.ByMorph, proposal: a.Proposal})
}

// performing is [Game.Perform]: of the [Action], what says which it is.
type performing struct {
	player   model.PlayerID
	kind     ActionKind
	object   model.ObjectID
	ability  model.AbilityID
	byMorph  bool
	proposal spellcast.Proposal
}

// do does the action of [Game.Perform].
func (a performing) do(g *Game) error {
	if a.kind == ActionKindPass {
		if err := g.checkInGame(a.player); err != nil {
			return fmt.Errorf("passing priority: %w", err)
		}
		if !priority.Has(&g.world, (*asks)(g), a.player) {
			return fmt.Errorf("passing priority: %w", ErrNoPriority)
		}
		priority.Pass(&g.world, (*asks)(g))
		return nil
	}
	return g.duringAct(func() error { return a.play(g) })
}

// play does the action if it is another than passing: casting a spell, activating an ability or taking a special action.
func (a performing) play(g *Game) error {
	switch a.kind { //nolint:exhaustive // passing is do's
	case ActionKindPlayLand:
		return special.PlayLand(&g.world, (*asks)(g), a.player, a.object, a.proposal.Way.Form)
	case ActionKindCast:
		return g.casting.Perform(&g.world, (*asks)(g), a.player, a.object, a.proposal)
	case ActionKindActivate:
		return activating.Perform(&g.world, (*asks)(g), a.player, a.object, a.ability)
	case ActionKindSuspend:
		return special.Suspend(&g.world, (*asks)(g), a.player, a.object)
	case ActionKindTurnFaceUp:
		by := special.ProcedureByManaCost
		if a.byMorph {
			by = special.ProcedureByMorphCost
		}
		return special.TurnFaceUp(&g.world, (*asks)(g), a.player, a.object, by)
	case ActionKindMana:
		return paying.ActivateChoosing(&g.world, (*asks)(g), a.player, a.object, a.ability)
	}
	return fmt.Errorf("performing an action of kind %d: %w", a.kind, ErrNoSuchAction)
}
