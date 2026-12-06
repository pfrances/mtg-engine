package engine

import (
	"errors"
	"fmt"

	"mtg-engine/model"
)

// colorSet is a set of colors (105.1); its zero value is the empty set.
type colorSet uint8

// colorsWhere returns the set of the five colors (105.1) the predicate holds for; colorless isn't one (105.2c).
func colorsWhere(f func(Color) bool) colorSet {
	var s colorSet
	for c := ColorWhite; c <= ColorGreen; c++ {
		if f(c) {
			s |= 1 << c
		}
	}
	return s
}

// allFiveColors returns the set of the five colors (105.1).
func allFiveColors() colorSet { return colorsWhere(func(Color) bool { return true }) }

// has reports whether the set holds the color, one of the five.
func (s colorSet) has(c Color) bool { return s&(1<<c) != 0 }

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
	return g.act(func(g *Game) error { return g.tapForMana(p, id, choice) })
}

func (g *Game) tapForMana(p PlayerID, id ObjectID, choice ManaChoice) error {
	if err := g.checkManaSource(p, id); err != nil {
		return fmt.Errorf("tapping %s for mana: %w", g.label(id), err)
	}
	abilities := g.characteristics(id).abilities
	if choice.Ability < 0 || choice.Ability >= len(abilities) || !abilities[choice.Ability].Mana.Exists() {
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
func (g *Game) manaAdded(p PlayerID, ability model.ManaAbility, choice ManaChoice) (Mana, error) {
	switch ability.Kind {
	case model.ManaAbilityKindFixed:
		return ability.Mana, nil
	case model.ManaAbilityKindCommanderIdentity:
		if len(g.Commanders(p)) == 0 {
			return Mana{}, nil // 903.4f: without a commander, the ability adds nothing
		}
		mana, err := oneOf(g.commanderIdentityColors(p), choice.Color)
		if errors.Is(err, ErrColorCantBeAdded) {
			return Mana{}, ErrColorNotInIdentity
		}
		return mana, err
	case model.ManaAbilityKindAnyColor:
		return oneOf(allFiveColors(), choice.Color)
	case model.ManaAbilityKindOpponentLandColor:
		var colors colorSet
		for _, id := range g.battlefield {
			if g.controller(id) != p && g.characteristics(id).types.Has(CardTypeLand) {
				colors |= g.colorsCouldProduce(id)
			}
		}
		if colors == 0 {
			return Mana{}, nil // 106.7: no land could produce a color, so the ability adds nothing
		}
		return oneOf(colors, choice.Color)
	}
	return Mana{}, nil
}

// oneOf returns one mana of the chosen color, for an ability that adds one mana of a color among those of the set (605.3b), or why the choice is illegal.
func oneOf(colors colorSet, chosen Color) (Mana, error) {
	if chosen == 0 {
		return Mana{}, ErrNoColorChosen
	}
	if chosen < ColorWhite || chosen > ColorGreen || !colors.has(chosen) {
		return Mana{}, ErrColorCantBeAdded // 105.2c: colorless isn't a color
	}
	var mana Mana
	mana[chosen] = 1
	return mana, nil
}

// colorsCouldProduce returns the colors of mana the permanent's mana abilities could add, whatever their costs and whether they can be activated now (106.7).
// An ability that adds mana of a color another land could produce is left out, as no land of the catalog has one.
func (g *Game) colorsCouldProduce(id ObjectID) colorSet {
	var colors colorSet
	for _, a := range g.characteristics(id).abilities {
		switch a.Mana.Kind {
		case model.ManaAbilityKindFixed:
			colors |= colorsWhere(func(c Color) bool { return a.Mana.Mana[c] > 0 })
		case model.ManaAbilityKindAnyColor:
			colors |= allFiveColors()
		case model.ManaAbilityKindCommanderIdentity:
			colors |= g.commanderIdentityColors(g.controller(id))
		case model.ManaAbilityKindOpponentLandColor:
		}
	}
	return colors
}

// commanderIdentityColors returns the colors of player p's commanders' color identity (903.4), empty without a commander (903.4f).
func (g *Game) commanderIdentityColors(p PlayerID) colorSet {
	var colors colorSet
	for _, commander := range g.Commanders(p) {
		colors |= colorsWhere(g.cards[commander].entry.inColorIdentity)
	}
	return colors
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
	g.players[p].pool.Add(mana)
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
