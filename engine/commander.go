package engine

import (
	"errors"
	"fmt"
	"slices"
)

// ErrCantBeCommander is returned by NewCommanderGame for a commander that isn't a legendary creature card (903.3).
var ErrCantBeCommander = errors.New("card can't be a commander")

// NewCommanderGame starts a game of Commander with one player per commander: player p's commander is commanders[p], and it starts in their command zone (903.6).
// Player 0 takes the first turn. A game started with [NewGame] instead is one where no player has a commander (903.4f).
func NewCommanderGame(commanders []string) (*Game, error) {
	for _, name := range commanders {
		c, ok := lookupCard(name)
		if !ok {
			return nil, fmt.Errorf("starting a game with commander %s: %w", name, ErrUnknownCard)
		}
		if !c.Supertypes.Has(SupertypeLegendary) || !c.Types.Has(CardTypeCreature) { // 903.3
			return nil, fmt.Errorf("starting a game with commander %s: %w", name, ErrCantBeCommander)
		}
	}
	return newGame(len(commanders), commanders)
}

// CommandZone returns the objects the player owns in the command zone (408.1).
func (g *Game) CommandZone(p PlayerID) []ObjectID { return slices.Clone(g.players[p].commandZone) }

// Commanders returns the player's commanders (903.3); none in a game started with [NewGame].
func (g *Game) Commanders(p PlayerID) []CardID {
	var commanders []CardID
	for c, cd := range g.cards {
		if cd.commander && cd.owner == p {
			commanders = append(commanders, CardID(c))
		}
	}
	return commanders
}

// ErrNotInCommandZone is returned when a player casts from the command zone an object that isn't a commander of theirs there (903.8).
var ErrNotInCommandZone = errors.New("commander not in the command zone")

// commanderTax is the additional generic mana a commander costs for each previous time its owner cast it from the command zone (903.8).
const commanderTax = 2

// CastCommander has the player cast their commander from the command zone (903.8, 601.2), paying its mana cost plus the commander tax.
func (g *Game) CastCommander(p PlayerID, id ObjectID) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("casting commander: %w", err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("casting commander: %w", ErrNoPriority) // 117.1
	}
	if !g.inZone(id, zoneCommand, p) || !g.isCommander(id) {
		return fmt.Errorf("casting %s: %w", g.label(id), ErrNotInCommandZone)
	}
	c := &g.cards[g.objects[id].card]
	cost, err := g.checkCastable(p, id, commanderTax*c.commandZoneCasts)
	if err != nil {
		return fmt.Errorf("casting %s: %w", g.Name(id), err)
	}
	c.commandZoneCasts++
	g.putOnStack(p, id, cost)
	return nil
}

// commandersToReturn returns each commander put into its owner's graveyard or into exile since the last check of state-based actions
// that its owner chooses to put into the command zone, the state-based action of 903.9a. A commander left there isn't asked about again.
// TODO(#17): 903.9b, once an effect can put a commander into its owner's hand or library.
func (g *Game) commandersToReturn() []ObjectID {
	var commanders []ObjectID
	for p := range g.playerCount() {
		for _, id := range slices.Concat(g.players[p].graveyard, g.exile) {
			o := &g.objects[id]
			if !g.isCommander(id) || g.owner(id) != p || o.stayedOutOfCommandZone {
				continue
			}
			if g.chooser.ReturnCommander(g, id) {
				commanders = append(commanders, id)
			} else {
				o.stayedOutOfCommandZone = true
			}
		}
	}
	return commanders
}

// CommanderDamage returns the combat damage dealt to player p over the course of the game by the commander (903.10a).
func (g *Game) CommanderDamage(p PlayerID, commander CardID) int {
	return g.players[p].commanderDamageFrom(commander)
}

// ErrColorNotInIdentity is returned when a player chooses a color outside their commander's color identity for an ability that adds mana of a color in it (903.4).
var ErrColorNotInIdentity = errors.New("color not in the commander's color identity")
