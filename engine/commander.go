package engine

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrCantBeCommander is the [CommanderError.Err] of a card that can't be a commander (903.3, 903.12c, 702.124k).
var ErrCantBeCommander = errors.New("card can't be a commander")

// ErrCommanderNotYetSupported is wrapped with [ErrCantBeCommander] for a card the rules let be a commander and the engine doesn't yet: a legendary Vehicle or Spacecraft (#157).
var ErrCommanderNotYetSupported = errors.New("the engine doesn't support this commander yet, see #157")

// ErrNoFormat is returned by [NewGame], [NewGameAt] and [CheckCommanders] for a [Format] that isn't one of the constants.
var ErrNoFormat = errors.New("a game needs a format")

// ErrCommandersNotAllowed is returned by [NewGame], [NewGameAt] and [CheckCommanders] for a commander in a game without commanders.
var ErrCommandersNotAllowed = errors.New("a game of this format has no commanders")

// ErrWrongCommanderCount is the [CommanderError.Err] of a player of a Commander or Brawl game who has no commander (903.3, 903.12c), or more than two (702.124g).
var ErrWrongCommanderCount = errors.New("a player of this format has one or two commanders")

// ErrCommandersCantPair is the [CommanderError.Err] of two commanders that no partner ability allows a player to designate together (702.124a, 702.124f, 702.124j, 702.124k).
var ErrCommandersCantPair = errors.New("no partner ability lets these cards be commanders together")

// CommanderError is the rule that cards break as a player's commanders (903.3, 903.12c, 702.124a, 702.124f, 702.124g, 702.124j, 702.124k).
type CommanderError struct {
	// Rule is the Comprehensive Rules number of the rule they break.
	Rule string
	// Cards are the names of the cards concerned, each once, in the order they first appear; none for a player who has no commander.
	Cards []string
	// Err is the reason: [ErrWrongCommanderCount], [ErrCantBeCommander] or [ErrCommandersCantPair], which [errors.Is] reaches.
	Err error
}

func (e *CommanderError) Error() string {
	if len(e.Cards) == 0 {
		return e.Err.Error()
	}
	return fmt.Sprintf("%s: %v", strings.Join(e.Cards, ", "), e.Err)
}

// Unwrap returns the reason.
func (e *CommanderError) Unwrap() error { return e.Err }

// CheckCommanders returns why the named cards can't be a player's commanders in a game of the format, nil if they can:
// a game without commanders has none ([ErrCommandersNotAllowed]); a Commander or Brawl game has one commander, or two (903.3, 903.12c, 702.124g);
// each can be a commander (903.3, 903.12c, 702.124k) and, of two, a partner ability lets them be commanders together (702.124a, 702.124f, 702.124j, 702.124k): each failure is a [*CommanderError].
// A card that can't be a commander is reported without the pair, which is checked only when both cards can be commanders.
// A format that isn't one of the constants is [ErrNoFormat], which has no player in it.
// With one commander or two, a card the catalog doesn't hold is [ErrUnknownCard], joined with the [*CommanderError] the known cards break;
// the pair isn't checked when one is unknown. A count over two is reported as it is, the cards unchecked.
func CheckCommanders(f Format, commanders []string, catalog *Catalog) error {
	switch {
	case !f.known():
		return fmt.Errorf("checking commanders for format %d: %w", f, ErrNoFormat)
	case f == FormatNoCommander:
		if len(commanders) > 0 {
			return fmt.Errorf("checking commanders %q: %w", commanders, ErrCommandersNotAllowed)
		}
		return nil
	}
	brawl := f == FormatBrawl
	switch {
	case len(commanders) == 0:
		return &CommanderError{Rule: model.DesignationRule(brawl), Err: ErrWrongCommanderCount}
	case len(commanders) > 2:
		return &CommanderError{Rule: "702.124g", Cards: distinct(commanders), Err: ErrWrongCommanderCount}
	}

	var errs []error
	var known []*cardtext.Entry
	var broken []string
	var rule string // every card that can't be a commander breaks the same rule ([model.CopiableValues.CommanderRuleBroken])
	reason := ErrCantBeCommander
	for _, name := range commanders {
		def, ok := catalog.lookup(name)
		if !ok {
			errs = append(errs, fmt.Errorf("commander %s: %w", name, ErrUnknownCard))
			continue
		}
		known = append(known, def)
		if r := def.CommanderRuleBroken(len(commanders) == 2, brawl); r != "" {
			broken, rule = append(broken, name), r
			if def.CommanderNotYetSupported() {
				reason = fmt.Errorf("%w: %w", ErrCantBeCommander, ErrCommanderNotYetSupported)
			}
		}
	}
	switch {
	case len(broken) > 0:
		errs = append(errs, &CommanderError{Rule: rule, Cards: distinct(broken), Err: reason})
	case len(known) == 2:
		if r := model.PairRuleBroken(known[0].CopiableValues, known[1].CopiableValues); r != "" {
			errs = append(errs, &CommanderError{Rule: r, Cards: distinct(commanders), Err: ErrCommandersCantPair})
		}
	}
	return errors.Join(errs...)
}

// distinct returns the names, each once, in the order they first appear.
func distinct(names []string) []string {
	var out []string
	for _, name := range names {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// CommandZone returns the objects the player owns in the command zone (408.1); nil for an ID no player has.
func (g *Game) CommandZone(p PlayerID) []ObjectID {
	if !g.players.isPlayer(p) {
		return nil
	}
	return slices.Clone(g.objects.byOwner[p].commandZone)
}

// Commanders returns the player's commanders (903.3); none in a game without commanders (903.4f).
func (g *Game) Commanders(p PlayerID) []CardID {
	var commanders []CardID
	for c, cd := range g.objects.cards {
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
	if !g.objects.inZone(id, zoneCommand, p) || !g.objects.isCommander(id) || g.objects.owner(id) != p { // 903.8: a commander they own
		return fmt.Errorf("casting %s: %w", g.label(id), ErrNotInCommandZone)
	}
	return g.castSpell(p, id, choices, castMode{}) // 903.8: a permission of the rules, with the tax
}

// commandersToReturn returns each commander put into its owner's graveyard or into exile since the last check of state-based actions
// that its owner chooses to put into the command zone, the state-based action of 903.9a. A commander left there isn't asked about again.
func (g *Game) commandersToReturn() []ObjectID {
	var commanders []ObjectID
	for i := range g.players.count() {
		p := (g.active + i) % g.players.count() // APNAP order (101.4)
		for _, id := range slices.Concat(g.objects.byOwner[p].graveyard, g.objects.exile) {
			o := &g.objects.byID[id]
			if !g.objects.isCommander(id) || g.objects.owner(id) != p || o.stayedOutOfCommandZone {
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
// It gets one opportunity at an event, as 614.5 has it, where 903.9b lets it apply more than once. That is the same for every card: it would be offered again only once
// another effect, after its opportunity, had the event put the commander into a hand or library again, and every effect that puts a card there instead replaces its being put
// into a graveyard or exile (Wheel of Sun and Moon, Progenitus), but The Grand Calcutron's, which no format allows.
func commandZoneInstead() model.Replacement[model.ProposedMove] {
	return model.Replacement[model.ProposedMove]{
		Text:    "If this commander would be put into its owner's hand or library, its owner may put it into the command zone instead.",
		Applies: func(_ model.View, m model.ProposedMove) bool { return m.To == zoneHand || m.To == zoneLibrary },
		Modify: func(_ model.Replacing, m model.ProposedMove) model.ProposedMove {
			m.To = zoneCommand
			return m
		},
		May: model.ActionReturnToCommandZone,
	}
}

// CommanderDamage returns the combat damage dealt to player p over the course of the game by the commander (903.10a).
// It returns 0 for an ID no player has.
func (g *Game) CommanderDamage(p PlayerID, commander CardID) int {
	if !g.players.isPlayer(p) {
		return 0
	}
	return g.players[p].commanderDamageFrom(commander)
}

// ErrColorNotInIdentity is returned when a player chooses a color outside their commander's color identity for an ability that adds mana of a color in it (903.4).
var ErrColorNotInIdentity = errors.New("color not in the commander's color identity")
