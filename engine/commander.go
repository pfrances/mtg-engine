package engine

import (
	"errors"
	"fmt"
	"slices"
)

// ErrCantBeCommander is returned by NewCommanderGame for a commander that isn't a creature card (903.3).
var ErrCantBeCommander = errors.New("card can't be a commander")

// NewCommanderGame starts a game of Commander with one player per commander: player p's commander is commanders[p], and it starts in their command zone (903.6).
// Player 0 takes the first turn. A game started with [NewGame] instead is one where no player has a commander (903.4f).
func NewCommanderGame(commanders []string) (*Game, error) {
	for _, name := range commanders {
		c, ok := cardNamed(name)
		if !ok {
			return nil, fmt.Errorf("starting a game with commander %s: %w", name, ErrUnknownCard)
		}
		// 903.3: TODO(#14): it must be legendary too, once the catalog knows supertypes.
		if c.cardType != cardTypeCreature {
			return nil, fmt.Errorf("starting a game with commander %s: %w", name, ErrCantBeCommander)
		}
	}
	return newGame(len(commanders), commanders)
}

// CommandZone returns a copy of the cards the player has in the command zone (408.1).
func (g *Game) CommandZone(p PlayerID) []string {
	return append([]string(nil), g.players[p].commandZone...)
}

// ErrNotInCommandZone is returned when a player casts their commander while it isn't in the command zone, or while they have no commander (903.8).
var ErrNotInCommandZone = errors.New("commander not in the command zone")

// commanderTax is the additional generic mana a commander costs for each previous time its owner cast it from the command zone (903.8).
const commanderTax = 2

// CastCommander has the player cast their commander from the command zone (903.8, 601.2), paying its mana cost plus the commander tax.
func (g *Game) CastCommander(p PlayerID) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("casting commander: %w", err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("casting commander: %w", ErrNoPriority) // 117.1
	}
	pl := &g.players[p]
	if pl.commander == "" || !slices.Contains(pl.commandZone, pl.commander) {
		return fmt.Errorf("casting commander: %w", ErrNotInCommandZone)
	}
	cost, err := g.checkCastable(p, pl.commander, commanderTax*pl.commanderCasts)
	if err != nil {
		return fmt.Errorf("casting %s: %w", pl.commander, err)
	}
	removeCard(&pl.commandZone, pl.commander)
	pl.commanderCasts++
	g.putOnStack(p, pl.commander, cost)
	return nil
}

// returnCommanders puts each commander in its owner's graveyard or in exile into the command zone, the state-based action of 903.9a; it reports whether it moved any.
// Only a commander put there since the last check may move, and the engine always moves it, so any commander still there arrived since then.
// TODO(#16): let the owner leave it there.
// TODO(#17): 903.9b, once an effect can put a commander into its owner's hand or library.
func (g *Game) returnCommanders() bool {
	moved := false
	for p := range g.playerCount() {
		pl := &g.players[p]
		if pl.commander == "" {
			continue
		}
		if removeCard(&pl.graveyard, pl.commander) {
			pl.commandZone = append(pl.commandZone, pl.commander)
			moved = true
		}
		if removeCard(&g.exile, exiledCard{name: pl.commander, owner: p}) {
			pl.commandZone = append(pl.commandZone, pl.commander)
			moved = true
		}
	}
	return moved
}

// isCommander reports whether the permanent is its owner's commander (903.3).
func (g *Game) isCommander(perm Permanent) bool {
	commander := g.players[perm.owner].commander
	return commander != "" && perm.Name == commander
}

// CommanderDamage returns the combat damage dealt to player p over the course of the game by the commander the owner owns (903.10a).
func (g *Game) CommanderDamage(p, owner PlayerID) int { return g.players[p].commanderDamage[owner] }

// ErrColorNotInIdentity is returned when a player chooses a color outside their commander's color identity for an ability that adds mana of a color in it (903.4).
var ErrColorNotInIdentity = errors.New("color not in the commander's color identity")
