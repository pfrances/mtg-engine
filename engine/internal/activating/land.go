package activating

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

var (
	// ErrNoPermissionToPlay is returned when a player tries to play a card as a land from where it is, and no rule lets them (116.2a, 305.1).
	ErrNoPermissionToPlay = errors.New("no rule allows playing this card from where it is")
	// ErrNotALand is returned when a player tries to play a card that isn't a land as a land (305.1).
	ErrNotALand = errors.New("not a land card")
	// ErrCantPlayLandNow is returned when a player tries to play a land when the timing forbids it (305.1, 505.6b).
	ErrCantPlayLandNow = errors.New("can't play a land now")
	// ErrLandAlreadyPlayed is returned when a player tries to play a land after playing as many as they can this turn (305.2, 305.2b).
	ErrLandAlreadyPlayed = errors.New("already played as many lands as possible this turn")
)

// landFaceChecking is what checking whether a card has a face that is a land asks (305.1, 712.9).
type landFaceChecking interface {
	FormsFrom(id model.ObjectID) []model.Form // the forms it may be cast in from the zone it is in (601.3e)
	Zone(id model.ObjectID) model.Zone
	CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics
	Controller(id model.ObjectID) model.PlayerID
}

// landCounting is what comparing the number of lands a player can play this turn with the number they have played asks (305.2a).
type landCounting interface {
	ruleViews
	LandsPlayed(p model.PlayerID) int
}

// landPutting is what the special action of playing a land and an instruction to play one share: the act itself (305.1).
type landPutting interface {
	PlayedLand(p model.PlayerID)
	Move(m objects.ZoneChange) model.LeftZone
}

// landPlaying is what validating and performing the special action of playing a land asks (116.2a, 305.1, 117.3c).
type landPlaying interface {
	landPutting
	CheckInGame(p model.PlayerID) error
	HasPriority(p model.PlayerID) bool
	CanActAtSorcerySpeed(p model.PlayerID) bool
	RetainPriority()
	Label(id model.ObjectID) string
	Name(id model.ObjectID) string
}

// landPermitting is what asking whether a rule in force lets a player play a face of a card as a land asks (116.2a, 305.1).
type landPermitting interface {
	MayPlayLand(p model.PlayerID, id model.ObjectID, face model.Form, effects []rules.Effect) bool
}

// PlayLand has player p play the face of the land card from the zone it is in as a special action (116.2a, 305.1, 712.9).
func PlayLand(g interface {
	landPlaying
	landFaceChecking
	landPermitting
	landCounting
	RulesEffects() []rules.Effect
}, p model.PlayerID, id model.ObjectID, face model.Form) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("playing %s: %w", g.Label(id), err)
	}
	if !g.HasPriority(p) || !g.CanActAtSorcerySpeed(p) {
		return fmt.Errorf("playing %s: %w", g.Label(id), ErrCantPlayLandNow)
	}
	effects := g.RulesEffects()          // the one walk of the rules in force the call makes
	if !HasLandPlayLeft(g, effects, p) { // 305.2b
		return fmt.Errorf("playing %s: %w", g.Label(id), ErrLandAlreadyPlayed)
	}
	if !isLandFace(g, id, face) {
		return fmt.Errorf("playing %s: %w", g.Name(id), ErrNotALand)
	}
	if !g.MayPlayLand(p, id, face, effects) {
		return fmt.Errorf("playing %s: %w", g.Label(id), ErrNoPermissionToPlay)
	}
	putPlayedLand(g, p, id, face)
	g.RetainPriority() // 117.3c: playing a land is a special action (116.2a)
	return nil
}

// putPlayedLand has player p play that face of the card: it takes one of their land plays of the turn and enters with the face up it was played as (712.9).
func putPlayedLand(g landPutting, p model.PlayerID, id model.ObjectID, face model.Form) {
	g.PlayedLand(p)
	g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: p, Form: face}})
}

// instructedLandPlaying is what playing a land as a resolving spell or ability has a player do asks (608.2g).
type instructedLandPlaying interface {
	landPutting
	landFaceChecking
	landCounting
	Active() model.PlayerID
	RulesEffects() []rules.Effect
	Chosen(c choosing.Choice) []int
}

// PlayByInstruction has player p choose whether to play the card as a land, and with which face (712.9), as a resolving spell or ability has them do (608.2g), and
// reports whether they did. They can't if it isn't their turn (305.3) or they have no land play left (305.2b), nor with a permanent; they need no permission, as the
// instruction is one, and no player receives priority.
func PlayByInstruction(g instructedLandPlaying, p model.PlayerID, id model.ObjectID) bool {
	if g.Active() != p || g.Zone(id) == model.ZoneBattlefield || !HasLandPlayLeft(g, g.RulesEffects(), p) {
		return false
	}
	faces := slices.DeleteFunc(g.FormsFrom(id), func(face model.Form) bool { return !isLandFace(g, id, face) })
	if len(faces) == 0 {
		return false
	}
	options := make([]choosing.Option, len(faces))
	for i, f := range faces {
		name := g.CharacteristicsIn(id, layers.ObjectState{Zone: g.Zone(id), Form: f, Controller: p}).Name
		options[i] = choosing.Option{Kind: choosing.OptionKindForm, Number: i, Form: f, Text: name}
	}
	chosen := g.Chosen(choosing.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPlayLand}, Options: options, Most: 1})
	if len(chosen) == 0 {
		return false
	}
	putPlayedLand(g, p, id, options[chosen[0]].Form)
	return true
}

// normalLandPlays is the number of lands a player can play in a turn when no rule in force increases it (305.2).
const normalLandPlays = 1

// HasLandPlayLeft reports whether the number of lands player p can play this turn, one and those the rules about them among the effects add (305.2),
// is greater than the number they have already played this turn (305.2a, 305.2b).
func HasLandPlayLeft(g landCounting, effects []rules.Effect, p model.PlayerID) bool {
	n := normalLandPlays
	for _, r := range rules.Of[model.AdditionalLandPlays](g, effects) {
		if r.Mod.About(r.View, p) {
			n += r.Mod.N
		}
	}
	return n > g.LandsPlayed(p)
}

// isLandFace reports whether the card has that face, [model.FormNormal] for the front, which is a land; the object's own zone and owner aside.
func isLandFace(g landFaceChecking, id model.ObjectID, face model.Form) bool {
	return slices.Contains(g.FormsFrom(id), face) && g.CharacteristicsIn(id, layers.ObjectState{Zone: g.Zone(id), Form: face, Controller: g.Controller(id)}).Types.Has(model.CardTypeLand)
}
