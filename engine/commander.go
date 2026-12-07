package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/model"
)

// ErrCantBeCommander is returned by NewGame for a commander that isn't a legendary creature card (903.3), or a legendary Background enchantment card, which can be a commander only
// beside a commander with "choose a Background" (702.124k).
var ErrCantBeCommander = errors.New("card can't be a commander")

// checkCommanders returns why the cards can't be a player's commanders: one is a legendary creature card (903.3), and two are, or one is a legendary Background enchantment card,
// that a partner ability of either lets a player designate together (702.124a). A pair is the most a player has (702.124g), which checkFormat has seen to.
func checkCommanders(commanders []*entry) error {
	for _, def := range commanders {
		canBe := def.Supertypes.Has(SupertypeLegendary) && (def.Types.Has(CardTypeCreature) || len(commanders) == 2 && isBackground(def)) // 903.3, 702.124k
		if !canBe {
			return fmt.Errorf("%s: %w", def.Name, ErrCantBeCommander)
		}
	}
	if len(commanders) == 2 && !model.CanBeCommandersTogether(commanders[0].CopiableValues, commanders[1].CopiableValues) {
		return fmt.Errorf("%s and %s: %w", commanders[0].Name, commanders[1].Name, ErrCommandersCantPair)
	}
	return nil
}

// isBackground reports whether the card is a Background enchantment card (702.124k).
func isBackground(def *entry) bool {
	return def.Types.Has(CardTypeEnchantment) && def.Subtypes.Has(model.SubtypeBackground)
}

// CommandZone returns the objects the player owns in the command zone (408.1); nil for an ID no player has.
func (g *Game) CommandZone(p PlayerID) []ObjectID {
	if !g.isPlayer(p) {
		return nil
	}
	return slices.Clone(g.players[p].commandZone)
}

// Commanders returns the player's commanders (903.3); none in a game without commanders (903.4f).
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

// CastCommander has the player cast their commander from the command zone (903.8, 601.2) with the choices they make for it, as [Game.CastSpell] does,
// paying its mana cost, with the value announced for X, plus the commander tax.
func (g *Game) CastCommander(p PlayerID, id ObjectID, choices CastChoices) error {
	choices = choices.clone()
	return g.act(func(g *Game) error { return g.castCommander(p, id, choices) })
}

func (g *Game) castCommander(p PlayerID, id ObjectID, choices CastChoices) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("casting commander: %w", err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("casting commander: %w", ErrNoPriority) // 117.1
	}
	if !g.inZone(id, zoneCommand, p) || !g.isCommander(id) || g.owner(id) != p { // 903.8: a commander they own
		return fmt.Errorf("casting %s: %w", g.label(id), ErrNotInCommandZone)
	}
	return g.castSpell(p, id, choices, castMode{}) // 903.8: a permission of the rules, with the tax
}

// commandersToReturn returns each commander put into its owner's graveyard or into exile since the last check of state-based actions
// that its owner chooses to put into the command zone, the state-based action of 903.9a. A commander left there isn't asked about again.
func (g *Game) commandersToReturn() []ObjectID {
	var commanders []ObjectID
	for i := range g.playerCount() {
		p := (g.active + i) % g.playerCount() // APNAP order (101.4)
		for _, id := range slices.Concat(g.players[p].graveyard, g.exile) {
			o := &g.objects[id]
			if !g.isCommander(id) || g.owner(id) != p || o.stayedOutOfCommandZone {
				continue
			}
			returns := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionReturnToCommandZone}, Options: []Option{{Kind: OptionKindDo}}, Most: 1}
			if len(g.chosen(returns)) > 0 {
				commanders = append(commanders, id)
			} else {
				o.stayedOutOfCommandZone = true
			}
		}
	}
	return commanders
}

// commandZoneInstead is the replacement effect the rules give the owner of a commander (903.9b): one that would be put into its owner's hand or library, from anywhere,
// may be put into the command zone instead.
// TODO(903.9b): it gets one opportunity at an event, as 614.5 has it; the exception 903.9b makes to that rule matters once a replacement can send
// a commander whose owner declined to a hand or library again.
func commandZoneInstead() model.Replacement {
	return model.Replacement{
		Text:    "If this commander would be put into its owner's hand or library, its owner may put it into the command zone instead.",
		Applies: func(_ model.View, m model.ProposedMove) bool { return m.To == zoneHand || m.To == zoneLibrary },
		Modify: func(_ model.View, m model.ProposedMove) model.ProposedMove {
			m.To = zoneCommand
			return m
		},
		May: model.ActionReturnToCommandZone,
	}
}

// CommanderDamage returns the combat damage dealt to player p over the course of the game by the commander (903.10a).
// It returns 0 for an ID no player has.
func (g *Game) CommanderDamage(p PlayerID, commander CardID) int {
	if !g.isPlayer(p) {
		return 0
	}
	return g.players[p].commanderDamageFrom(commander)
}

// ErrColorNotInIdentity is returned when a player chooses a color outside their commander's color identity for an ability that adds mana of a color in it (903.4).
var ErrColorNotInIdentity = errors.New("color not in the commander's color identity")
