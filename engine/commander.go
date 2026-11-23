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

// ErrNotInCommandZone is returned when a player casts their commander while it isn't in the command zone, or while they have no commander (903.8).
var ErrNotInCommandZone = errors.New("commander not in the command zone")

// commanderTax is the additional generic mana a commander costs for each previous time its owner cast it from the command zone (903.8).
const commanderTax = 2

// CastCommander has the player cast their commander from the command zone (903.8, 601.2), paying its mana cost plus the commander tax.
func (g *Game) CastCommander(p int) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("cast commander: %w", err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("cast commander: %w", ErrNoPriority) // 117.1
	}
	pl := &g.players[p]
	i := slices.Index(pl.commandZone, pl.commander)
	if pl.commander == "" || i < 0 {
		return fmt.Errorf("cast commander: %w", ErrNotInCommandZone)
	}
	cost, err := g.checkCastable(p, pl.commander, commanderTax*pl.commanderCasts)
	if err != nil {
		return fmt.Errorf("cast %s: %w", pl.commander, err)
	}
	pl.commandZone = slices.Delete(pl.commandZone, i, i+1)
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
	for p := range g.players {
		pl := &g.players[p]
		if pl.commander == "" {
			continue
		}
		if i := slices.Index(pl.graveyard, pl.commander); i >= 0 {
			pl.graveyard = slices.Delete(pl.graveyard, i, i+1)
			pl.commandZone = append(pl.commandZone, pl.commander)
			moved = true
		}
		if i := slices.Index(g.exile, exiledCard{name: pl.commander, owner: p}); i >= 0 {
			g.exile = slices.Delete(g.exile, i, i+1)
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
func (g *Game) CommanderDamage(p, owner int) int { return g.players[p].commanderDamage[owner] }

// ErrColorNotInIdentity is returned when a player chooses a color outside their commander's color identity for an ability that adds mana of a color in it (903.4).
var ErrColorNotInIdentity = errors.New("color not in the commander's color identity")

// TapForManaOfColor activates the mana ability "{T}: Add one mana of any color in your commander's color identity" of a permanent the player controls (903.4),
// adding one mana of the chosen color, which must be in that color identity. With no commander, the ability adds no mana (903.4f).
func (g *Game) TapForManaOfColor(p int, id ObjectID, c Color) error {
	perm, err := g.manaSource(p, id)
	if err != nil {
		return fmt.Errorf("tap %d for %v: %w", id, c, err)
	}
	if !perm.card().tapsForIdentity {
		return fmt.Errorf("tap %s for %v: %w", perm.Name, c, ErrNoManaAbility)
	}
	var mana manaPool
	if name := g.players[p].commander; name != "" { // 903.4f: without a commander, the ability adds nothing
		commander, _ := cardNamed(name) // NewCommanderGame took only catalogued commanders
		if !commander.inColorIdentity(c) {
			return fmt.Errorf("tap %s for %v: %w", perm.Name, c, ErrColorNotInIdentity)
		}
		mana[c] = 1
	}
	g.activateManaAbility(p, perm, mana)
	return nil
}
