package engine

import (
	"errors"
	"fmt"
)

// Color is one of the five colors of mana (106.1a), or colorless (106.1b).
type Color int

const (
	ColorWhite Color = iota + 1
	ColorBlue
	ColorBlack
	ColorRed
	ColorGreen
	ColorColorless
)

func (c Color) String() string {
	switch c {
	case ColorWhite:
		return "W"
	case ColorBlue:
		return "U"
	case ColorBlack:
		return "B"
	case ColorRed:
		return "R"
	case ColorGreen:
		return "G"
	case ColorColorless:
		return "C"
	default:
		return fmt.Sprintf("Color(%d)", int(c))
	}
}

// manaPool counts mana by type, indexed by color: a player's unspent mana (106.4), the mana symbols of a cost (107.4), or the mana an ability adds (106.3).
type manaPool [ColorColorless + 1]int

func (mp *manaPool) add(mana manaPool) {
	for c, n := range mana {
		mp[c] += n
	}
}

// canPay reports whether the pool holds the mana to pay the cost in full (118.3).
func (mp *manaPool) canPay(c manaCost) bool {
	left := 0
	for color, n := range c.symbols {
		if mp[color] < n {
			return false
		}
		left += mp[color] - n
	}
	return left >= c.generic
}

// pay removes the cost from the pool (118.3a); the pool must be able to pay it.
// Each symbol takes mana of its own type first; the generic part then takes colorless mana, then colors in WUBRG order.
func (mp *manaPool) pay(c manaCost) {
	for color, n := range c.symbols {
		mp[color] -= n
	}
	generic := c.generic
	// TODO(#6): let the player choose which mana pays the generic part.
	for _, color := range []Color{ColorColorless, ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
		n := min(generic, mp[color])
		mp[color] -= n
		generic -= n
	}
}

// manaCost is what a player must spend from their mana pool to cast a card (202.1a).
type manaCost struct {
	symbols manaPool // the colored and colorless mana symbols, which only mana of that type pays (107.4a, 107.4c)
	generic int      // paid with any type of mana (107.4b)
}

// ErrNotEnoughMana is returned when a player casts a spell without the mana in their pool to pay its cost (118.3).
var ErrNotEnoughMana = errors.New("not enough mana to pay the cost")

// ErrNoPriority is returned when a player without priority casts a spell (117.1) or activates a mana ability (605.3a).
var ErrNoPriority = errors.New("player doesn't have priority")

// ErrNoSuchPermanent is returned when an action names a permanent the player doesn't control.
var ErrNoSuchPermanent = errors.New("no such permanent under the player's control")

// ErrNoManaAbility is returned when a player taps for mana a permanent that has no "{T}: Add ..." mana ability (605.1a).
var ErrNoManaAbility = errors.New("permanent has no mana ability")

// ErrNoColorChosen is returned when a player activates a mana ability that adds mana of a color they choose without choosing one (605.3b).
var ErrNoColorChosen = errors.New("no color chosen for the mana")

// ErrTapped is returned when a {T} cost names a permanent that's already tapped (107.5).
var ErrTapped = errors.New("permanent is already tapped")

// ErrSummoningSick is returned when a player activates the {T} ability of a creature they haven't controlled continuously since their most recent turn began (302.6).
var ErrSummoningSick = errors.New("creature hasn't been under its controller's control since their most recent turn began")

// ManaChoice holds the choices a player makes as their mana ability resolves (605.3b); its zero value makes none, which is all a fixed ability such as a basic land's needs.
type ManaChoice struct {
	// Color is the color the player chooses for an ability that adds one mana of a color of their choice,
	// such as Arcane Signet's "{T}: Add one mana of any color in your commander's color identity" (903.4); an ability that makes no choice ignores it.
	Color Color
}

// TapForMana activates the "{T}: Add ..." mana ability of a permanent the player controls (305.6, 605.1a), with the choices it needs:
// it taps the permanent and adds the mana to the player's pool at once (605.3b).
func (g *Game) TapForMana(p PlayerID, id ObjectID, choice ManaChoice) error {
	perm, err := g.manaSource(p, id)
	if err != nil {
		return fmt.Errorf("tapping %d for mana: %w", id, err)
	}
	ability := perm.card().tapsFor
	if !ability.exists() {
		return fmt.Errorf("tapping %s for mana: %w", perm.Name, ErrNoManaAbility)
	}
	mana, err := g.manaAdded(p, ability, choice)
	if err != nil {
		return fmt.Errorf("tapping %s for mana: %w", perm.Name, err)
	}
	g.activateManaAbility(p, perm, mana, ability.damage)
	return nil
}

// manaAdded returns the mana the ability adds for player p with the choice they made, or why the choice is illegal.
func (g *Game) manaAdded(p PlayerID, ability manaAbility, choice ManaChoice) (manaPool, error) {
	var mana manaPool
	switch ability.kind {
	case manaAbilityFixed:
		mana = ability.mana
	case manaAbilityCommanderIdentity:
		name := g.players[p].commander
		if name == "" {
			return manaPool{}, nil // 903.4f: without a commander, the ability adds nothing
		}
		if choice.Color == 0 {
			return manaPool{}, ErrNoColorChosen
		}
		commander, _ := cardNamed(name) // NewCommanderGame took only catalogued commanders
		if !commander.inColorIdentity(choice.Color) {
			return manaPool{}, ErrColorNotInIdentity
		}
		mana[choice.Color] = 1
	}
	return mana, nil
}

// manaSource returns the permanent player p taps to activate one of its mana abilities, or why they can't.
func (g *Game) manaSource(p PlayerID, id ObjectID) (*Permanent, error) {
	if err := g.checkInGame(p); err != nil {
		return nil, err
	}
	if !g.hasPriority(p) {
		return nil, ErrNoPriority // 605.3a
	}
	pl := &g.players[p]
	perm := pl.permanent(id)
	if perm == nil {
		return nil, ErrNoSuchPermanent
	}
	if perm.Tapped {
		return nil, ErrTapped
	}
	if perm.isCreature() && !pl.controlledSinceTurnBegan(*perm) {
		return nil, ErrSummoningSick // 302.6
	}
	return perm, nil
}

// activateManaAbility taps the permanent player p controls and adds the mana to their pool (605.3b), as the ability deals them the damage;
// they then receive priority again (117.3c).
func (g *Game) activateManaAbility(p PlayerID, perm *Permanent, mana manaPool, damage int) {
	pl := &g.players[p]
	perm.Tapped = true
	pl.pool.add(mana)
	pl.life -= damage // 120.3a
	g.retainPriority()
}

// ManaInPool returns how much mana of the color is in the player's mana pool.
func (g *Game) ManaInPool(p PlayerID, c Color) int { return g.players[p].pool[c] }
