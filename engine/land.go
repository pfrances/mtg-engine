package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/model"
)

// ErrNoPermissionToPlay is returned when a player tries to play a card as a land from where it is, and no rule lets them (116.2a, 305.1): by default
// only the hand's lands, which a static ability or a resolution may add to ([model.CastRules]).
var ErrNoPermissionToPlay = errors.New("no rule allows playing this card from where it is")

// ErrNotALand is returned when a player tries to play a card that isn't a land as a land (305.1).
var ErrNotALand = errors.New("not a land card")

// ErrCantPlayLandNow is returned when a player tries to play a land outside a main phase of their turn, without priority or while the stack isn't empty (305.1, 505.6b).
var ErrCantPlayLandNow = errors.New("can't play a land now")

// ErrLandAlreadyPlayed is returned when a player tries to play a land after playing one this turn (305.2).
var ErrLandAlreadyPlayed = errors.New("already played a land this turn")

// PlayLand has the player play a land card, which the rules let them play from the zone it is in, as the card itself (305.1, 116.2a)
// and returns the permanent it becomes. It is [Game.PlayLandAs] with the front face.
func (g *Game) PlayLand(p PlayerID, id ObjectID) (ObjectID, error) {
	return g.PlayLandAs(p, id, model.FormNormal)
}

// PlayLandAs is [Game.PlayLand] for the face of the card the player chooses to play (712.9), as the form it has it in ([model.FormNormal] for the front face): the card enters the battlefield with that face up.
// A card that is a land and another type is played as a land only (305.9).
func (g *Game) PlayLandAs(p PlayerID, id ObjectID, face model.Form) (ObjectID, error) {
	perm := ObjectID(len(g.objects)) // the first object that the act makes
	if err := g.act(func(g *Game) error { return g.playLand(p, id, face) }); err != nil {
		return 0, err
	}
	return perm, nil
}

func (g *Game) playLand(p PlayerID, id ObjectID, face model.Form) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("playing %s: %w", g.label(id), err)
	}
	if !g.hasPriority(p) || !g.canActAtSorcerySpeed(p) {
		return fmt.Errorf("playing %s: %w", g.label(id), ErrCantPlayLandNow)
	}
	pl := &g.players[p]
	if pl.landsPlayed > 0 {
		return fmt.Errorf("playing %s: %w", g.label(id), ErrLandAlreadyPlayed)
	}
	if !g.isLandFace(id, face) {
		return fmt.Errorf("playing %s: %w", g.Name(id), ErrNotALand)
	}
	if !slices.Contains(g.landFaces(newCastCtx(p, id)), face) {
		return fmt.Errorf("playing %s: %w", g.label(id), ErrNoPermissionToPlay)
	}
	pl.landsPlayed++
	g.move(zoneMove{id: id, enters: objectState{zone: zoneBattlefield, controller: p, form: face}}) // it enters with the face up it was played as (712.9)
	g.retainPriority()                                                                              // 117.3c: playing a land is a special action (116.2a)
	return nil
}

// isLandFace reports whether the card has that face, [model.FormNormal] for the front, which is a land; the object's own zone and owner aside.
func (g *Game) isLandFace(id ObjectID, face model.Form) bool {
	return slices.Contains(g.formsFrom(id), face) && g.characteristicsIn(id, objectState{zone: g.objects[id].zone, form: face, controller: g.controller(id)}).types.Has(CardTypeLand)
}

// landFaces returns the faces of the card that player p may play as a land now but for the timing and the land drop: those that are lands,
// when a rule lets them play lands from the zone it is in, for the card it is (116.2a, 712.9). A land is a face the engine doesn't cast (305.9).
func (g *Game) landFaces(cc *castCtx) []model.Form {
	o := &g.objects[cc.id]
	if o.gone || o.ability != nil {
		return nil
	}
	var faces []model.Form
	for _, face := range g.formsFrom(cc.id) {
		if g.castAs(cc, CastWay{Form: face}).types.Has(CardTypeLand) {
			faces = append(faces, face)
		}
	}
	if len(faces) == 0 || !g.availableTo(cc.id, cc.p) {
		return nil // most cards: don't read the rules in force
	}
	in := g.rules(cc)
	return slices.DeleteFunc(faces, func(face model.Form) bool {
		land := g.objectWith(cc.id, g.castAs(cc, CastWay{Form: face}))
		land.Form = face
		c := model.Casting{
			Player: cc.p, Spell: land, From: o.zone, Active: g.active, Turn: g.turn, Step: g.step, SorceryTiming: g.canActAtSorcerySpeed(cc.p),
		}
		for i := range in.lands {
			if perm := &in.lands[i]; perm.mod.From == o.zone && perm.view.you == cc.p && !perm.ref.ofOtherFace(face) && perm.mod.Lands(&perm.view, c) {
				return false
			}
		}
		return true
	})
}

// onTopOfLibrary reports whether the card is the top card of its owner's library: the only one a player may play from it, as "the top of your library" says (Bolas's Citadel).
func (g *Game) onTopOfLibrary(id ObjectID) bool {
	lib := g.players[g.owner(id)].library
	return len(lib) > 0 && lib[len(lib)-1] == id
}

// Permanents returns the permanents the player controls, in the order they entered the battlefield; none that is phased out (702.26b), which [Game.Object] reads on the battlefield.
func (g *Game) Permanents(p PlayerID) []ObjectID { return g.permanentsControlledBy(p) }

// IsTapped reports whether the permanent is tapped; ok is false for an object that isn't on the battlefield, a phased-out permanent included,
// whose status [Game.Object] reads.
func (g *Game) IsTapped(id ObjectID) (tapped, ok bool) {
	if perm := g.permanent(id); perm != nil {
		return perm.tapped, true
	}
	return false, false
}

// Damage returns the damage marked on the object (120.3e); an object that has ceased to exist keeps what it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Damage(id ObjectID) int {
	if !g.known(id) {
		return 0
	}
	return g.objects[id].damage
}
