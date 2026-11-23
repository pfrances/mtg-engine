package engine

import (
	"errors"
	"fmt"
	"slices"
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

// Mana counts mana by type, indexed by color: a player's unspent mana (106.4), the mana symbols of a cost (107.4), or the mana an ability adds (106.3).
type Mana [ColorColorless + 1]int

func (mp *Mana) add(mana Mana) {
	for c, n := range mana {
		mp[c] += n
	}
}

// canPay reports whether the pool holds the mana to pay the cost in full (118.3).
func (mp *Mana) canPay(c ManaCost) bool {
	left := 0
	for color, n := range c.Symbols {
		if mp[color] < n {
			return false
		}
		left += mp[color] - n
	}
	return left >= c.Generic
}

// ManaCost is what a player must spend from their mana pool to cast a card (202.1a).
type ManaCost struct {
	Symbols Mana // the colored and colorless mana symbols, which only mana of that type pays (107.4a, 107.4c)
	Generic int  // paid with any type of mana (107.4b)
	X       int  // the number of {X} symbols, each generic mana of the value its caster announces (107.3a)
}

// legalX reports whether x is a legal value to announce for X in the cost (107.3): one that isn't negative (107.1b), and 0 unless the cost has {X} (107.3a).
func (c ManaCost) legalX(x int) bool { return x >= 0 && (x == 0 || c.X > 0) }

// withX returns the cost with the value x announced for X: each {X} is generic mana of that value (107.3a).
func (c ManaCost) withX(x int) ManaCost {
	c.Generic += x * c.X
	c.X = 0
	return c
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

// ErrColorCantBeAdded is returned when a player chooses a type of mana that the mana ability they activate can't add, such as colorless for one that adds mana of any color (106.1a).
var ErrColorCantBeAdded = errors.New("the ability can't add mana of that type")

// ErrTapped is returned when a {T} cost names a permanent that's already tapped (107.5).
var ErrTapped = errors.New("permanent is already tapped")

// ErrSummoningSick is returned when a player activates the {T} ability of a creature they haven't controlled continuously since their most recent turn began (302.6).
var ErrSummoningSick = errors.New("creature hasn't been under its controller's control since their most recent turn began")

// ManaChoice names the mana ability a player activates and holds the choices they make as it resolves (605.3b);
// its zero value activates the first ability and makes no other choice, which is all a basic land needs.
type ManaChoice struct {
	// Ability is the index, among the permanent's abilities, of the mana ability the player activates; 0, the first, is a basic land's only one.
	Ability int
	// Color is the color the player chooses for an ability that adds one mana of a color of their choice,
	// such as Birds of Paradise's "{T}: Add one mana of any color" or Arcane Signet's "{T}: Add one mana of any color in your commander's color identity" (903.4);
	// an ability that makes no choice ignores it.
	Color Color
}

// TapForMana activates the "{T}: Add ..." mana ability of a permanent the player controls that the choice names (305.6, 605.1a), with the choices it needs:
// it taps the permanent and adds the mana to the player's pool at once (605.3b).
func (g *Game) TapForMana(p PlayerID, id ObjectID, choice ManaChoice) error {
	if err := g.checkManaSource(p, id); err != nil {
		return fmt.Errorf("tapping %s for mana: %w", g.label(id), err)
	}
	abilities := g.characteristics(id).abilities
	if choice.Ability < 0 || choice.Ability >= len(abilities) || !abilities[choice.Ability].Mana.exists() {
		return fmt.Errorf("tapping %s for mana: %w", g.Name(id), ErrNoManaAbility)
	}
	ability := abilities[choice.Ability].Mana
	mana, err := g.manaAdded(p, ability, choice)
	if err != nil {
		return fmt.Errorf("tapping %s for mana: %w", g.Name(id), err)
	}
	g.activateManaAbility(p, id, mana, ability.Damage)
	return nil
}

// manaAdded returns the mana the ability adds for player p with the choice they made, or why the choice is illegal.
func (g *Game) manaAdded(p PlayerID, ability ManaAbility, choice ManaChoice) (Mana, error) {
	var mana Mana
	switch ability.Kind {
	case ManaAbilityKindFixed:
		mana = ability.Mana
	case ManaAbilityKindCommanderIdentity:
		commanders := g.Commanders(p)
		if len(commanders) == 0 {
			return Mana{}, nil // 903.4f: without a commander, the ability adds nothing
		}
		if choice.Color == 0 {
			return Mana{}, ErrNoColorChosen
		}
		if !slices.ContainsFunc(commanders, func(c CardID) bool { return g.cards[c].def.inColorIdentity(choice.Color) }) {
			return Mana{}, ErrColorNotInIdentity
		}
		mana[choice.Color] = 1
	case ManaAbilityKindAnyColor:
		if choice.Color == 0 {
			return Mana{}, ErrNoColorChosen
		}
		if choice.Color < ColorWhite || choice.Color > ColorGreen {
			return Mana{}, ErrColorCantBeAdded // 106.1a, 106.1b: colorless isn't a color
		}
		mana[choice.Color] = 1
	}
	return mana, nil
}

// checkManaSource returns why player p can't tap the permanent to activate one of its mana abilities, if they can't.
func (g *Game) checkManaSource(p PlayerID, id ObjectID) error {
	if err := g.checkInGame(p); err != nil {
		return err
	}
	if !g.hasPriority(p) {
		return ErrNoPriority // 605.3a
	}
	perm := g.permanentControlledBy(p, id)
	if perm == nil {
		return ErrNoSuchPermanent
	}
	if perm.tapped {
		return ErrTapped
	}
	if g.isSummoningSick(id) {
		return ErrSummoningSick // 302.6
	}
	return nil
}

// activateManaAbility taps the permanent player p controls and adds the mana to their pool (605.3b), as the permanent deals them the damage, if any;
// they then receive priority again (117.3c).
func (g *Game) activateManaAbility(p PlayerID, id ObjectID, mana Mana, amount int) {
	g.setTapped(id, true)
	g.players[p].pool.add(mana)
	g.dealDamage([]damage{{source: id, amount: amount, player: p}})
	g.retainPriority()
}

// ManaInPool returns how much mana of the color is in the player's mana pool; 0 for an ID no player has.
func (g *Game) ManaInPool(p PlayerID, c Color) int {
	if !g.isPlayer(p) {
		return 0
	}
	return g.players[p].pool[c]
}
