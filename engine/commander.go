package engine

import (
	"errors"
	"fmt"
)

// ErrCantBeCommander is returned by NewCommanderGame for a commander that isn't a creature card (903.3).
var ErrCantBeCommander = errors.New("card can't be a commander")

// NewCommanderGame starts a game of Commander with one player per commander: player p's commander is commanders[p], and it starts in their command zone (903.6).
// Player 0 takes the first turn. A game started with [NewGame] instead is one where no player has a commander (903.4f).
func NewCommanderGame(commanders []string) (*Game, error) {
	if len(commanders) < 2 {
		return nil, fmt.Errorf("start a game of %d players: %w", len(commanders), ErrTooFewPlayers)
	}
	g := newGame(len(commanders))
	for p, name := range commanders {
		c, ok := cardNamed(name)
		if !ok {
			return nil, fmt.Errorf("start a game with commander %s: %w", name, ErrUnknownCard)
		}
		// 903.3: TODO(#14): it must be legendary too, once the catalog knows supertypes.
		if c.cardType != cardTypeCreature {
			return nil, fmt.Errorf("start a game with commander %s: %w", name, ErrCantBeCommander)
		}
		g.players[p].commander = name
		g.players[p].commandZone = []string{name}
	}
	g.beginStep(StepUntap)
	return g, nil
}

// CommandZone returns a copy of the cards the player has in the command zone (408.1).
func (g *Game) CommandZone(p int) []string { return append([]string(nil), g.players[p].commandZone...) }
