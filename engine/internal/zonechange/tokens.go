package zonechange

import (
	"fmt"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Tokens is a set of tokens of one definition a player would create (111.3), all alike.
type Tokens struct {
	Def *cardtext.Entry
	// Move is the move each makes as it enters the battlefield, which names no object: under the control of its controller, who creates it and owns it (111.2).
	Move  objects.ZoneChange
	Count int
}

// NewTokens returns the set of n tokens of the definition the player would create, which enter as how says.
func NewTokens(def *cardtext.Entry, p model.PlayerID, n int, how model.Entering) Tokens {
	attachTo, said := how.Attached.To()
	move := objects.ZoneChange{Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: p}, Tapped: how.Tapped, Counters: how.Counters, AttachTo: model.RecipientObject(attachTo), AttachSaid: said}
	return Tokens{Def: def, Move: move, Count: n}
}

// CompileToken returns the definition of the token, an error if it isn't one the engine can play ([model.Token.Check]).
func CompileToken(token model.Token) (*cardtext.Entry, error) {
	if err := token.Check(); err != nil {
		return nil, err
	}
	return cardtext.CompileToken(token), nil
}

// CompileByName returns the definition of a token created by the card's name (111.11), an error if the card isn't one the engine can play ([model.OracleCard.Check])
// or is an instant or sorcery card, of which no token is created (111.5).
func CompileByName(card *model.OracleCard) (*cardtext.Entry, error) {
	if err := card.Check(); err != nil {
		return nil, err
	}
	def := cardtext.CompileByName(card)
	if !def.Types.IsPermanent() {
		return nil, fmt.Errorf("%s is an instant or sorcery card", def.Name)
	}
	return def, nil
}

// createReplacementTokens creates at once the tokens the replacement effects applied to the moves of an event have had their controllers create (614.6, 614.16).
// One that can't be ([CompileToken]) isn't created, which the game keeps as its fault.
func createReplacementTokens(w *world.State, g Asks, creations []model.TokenCreation) {
	var sets []Tokens
	for _, c := range creations {
		def, err := CompileToken(c.Token)
		if err != nil {
			g.KeepFault(fmt.Errorf("creating a token a replacement effect creates: %v", err))
			continue
		}
		sets = append(sets, NewTokens(def, c.Player, c.Count, model.Entering{}))
	}
	if len(sets) > 0 {
		CreateTokens(w, g, sets)
	}
}

// CreateTokens creates the tokens of the sets at once (608.2f) and returns those that entered, those of each set in the order of the sets.
// What each player creates of them is one event, which the replacement effects of creating tokens apply to first (614.16, 616.1), the players' choices
// made in APNAP order (101.4). A player who has left the game creates none (800.4b).
func CreateTokens(w *world.State, g Asks, sets []Tokens) [][]model.ObjectID {
	w.Batch.Begin()
	defer w.End(g)
	replaced := replacedSets(w, g, sets)
	created := make([][]model.ObjectID, len(sets))
	for i, set := range replaced {
		for range set.Count {
			if id := createToken(w, g, set.Def, set.Move); id != 0 {
				created[i] = append(created[i], id)
			}
		}
	}
	return created
}

// replacedSets returns the sets as the replacement effects make each player's creation, in the same order: how many tokens of each are created, and of what definition.
// The count is 0 for a set no token of which is.
func replacedSets(w *world.State, g Asks, sets []Tokens) []Tokens {
	var events []replacement.Process[model.ProposedTokens]
	var theirs [][]int // the sets of each event, by index
	replaced := slices.Clone(sets)
	for i, set := range sets {
		replaced[i].Count = 0
		p := set.Move.Enters.Controller
		if set.Count <= 0 || !w.Players.InGame(p) {
			continue
		}
		k := 0
		for k < len(events) && events[k].Event.Player != p {
			k++
		}
		if k == len(events) {
			events = append(events, replacement.Process[model.ProposedTokens]{Event: model.ProposedTokens{Player: p}})
			theirs = append(theirs, nil)
		}
		events[k].Event.Sets = append(events[k].Event.Sets, model.ProposedTokenSet{Count: set.Count, Types: set.Def.Types})
		theirs[k] = append(theirs[k], i)
	}
	for k := range events {
		events[k] = replacement.NewProcess(events[k].Event, replacement.For(w, events[k].Event))
	}
	replacement.ReplaceAll(w, g, events)
	for k, indices := range theirs {
		for j, i := range indices {
			after := events[k].Event.Sets[j]
			replaced[i].Count = after.Count
			if after.Instead == nil {
				continue
			}
			def, err := CompileToken(*after.Instead)
			if err != nil {
				g.KeepFault(fmt.Errorf("creating the tokens a replacement effect creates instead: %v", err))
				replaced[i].Count = 0
				continue
			}
			replaced[i].Def = def
		}
	}
	return replaced
}

// createToken creates a token of the definition and has it enter the battlefield as the move says, which names no object: under the control of its controller, who
// owns it (111.2). It returns the permanent it becomes; 0 if it doesn't enter:
// an Aura with nothing to enchant isn't created (303.4g), and one a replacement effect puts elsewhere is created there (614.6), where it ceases to exist (111.7). The token enters the battlefield as an object does, through [Move], so that the replacement effects that apply to its entering do (701.7b)
// and what triggers on it entering sees it so (603.6a).
func createToken(w *world.State, g Asks, def *cardtext.Entry, move objects.ZoneChange) model.ObjectID {
	controller := move.Enters.Controller
	c := w.Objects.NewCard(def, controller, false)
	w.Objects.MarkToken(c)
	id := w.Objects.Add(objects.Spec{Zone: objects.ZoneNone, Controller: controller, Card: c, EnteredTurn: w.Turn.Number(), Timestamp: w.Layers.Tick()})
	move.ID = id
	left := Move(w, g, move)
	if left.To != model.ZoneBattlefield {
		return 0
	}
	w.Record(model.TokenCreated{Player: controller, Token: left.Became}, g)
	return left.Became
}
