package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// A spell or ability may instruct a player to cast a card as it resolves (608.2g): cascade, discover, "cast it without paying its mana cost". The player casts it
// by the one sequence of 601.2 ([spellCasting.castSpell]) in [castMode] duringResolution; what differs from casting with priority is only that they need none,
// and that no timing restriction applies; the turn gives none after it while the resolution lasts ([turn.Turn.GivePriority]).
// The choices the sequence needs aren't given beforehand, as the player's act gives them:
// the Chooser makes them, in the order 601.2 announces them (601.2b-c), before anything moves, so that a cast that can't be completed leaves the game as it was (601.2e, 734.1), but for the mana abilities it can't reverse.
// Casting a copy of a card (707.12) goes through the same sequence in this mode: the copy is created in the zone the card is in ([zonechange.CopyCard]) and cast from there, as the card would be.
// TODO(#125, 707.10c): "You may choose new targets" for a copy of a spell, which is the copy of a spell on the stack and not a card; the copy of a card has its targets chosen as it is cast (601.2c).
// TODO(#125, 707.12a): an effect that creates several copies and says "may cast" has the player choose for each one whether to cast it; the effects written so far make one.
// TODO(#125, 707.13, 707.14): the copy of a card defined by name, or as it last existed in a graveyard (Garth One-Eye, Magar of the Magic Strings).
// TODO(#125, 707.10): the copy of a card that another player owns is owned by that player here, and not by the player who casts it, as the copy of a spell is.

// MayCastWithoutPaying has the player you choose whether to cast the card without paying its mana cost, if they can begin to (601.3, 608.2d), then cast it (608.2g).
func (r *resolution) MayCastWithoutPaying(id model.ObjectID, values model.Numbers) bool {
	if !r.g.players.InGame(r.you) || !r.g.objects.Exists(id) || r.g.objects.IsAbility(id) {
		return false
	}
	mode := castMode{duringResolution: true, granted: r.freeCast(id, values)}
	cc := newCastCtxIn(r.you, id, mode)
	begin, err := r.g.spellCasting.canBegin((*spellCastingPort)(r.g), cc)
	if err != nil || !r.May(r.you, model.Purpose{Action: model.ActionCast}) {
		return false
	}
	choices, ok := r.g.spellCasting.chooseCasting((*spellCastingPort)(r.g), cc, begin, r.object)
	return ok && r.g.spellCasting.castSpell((*spellCastingPort)(r.g), r.you, id, choices, mode) == nil
}

// freeCast returns the permission the instruction gives to cast the card from where it is without paying its mana cost, for the resulting spells whose mana value is among the values.
func (r *resolution) freeCast(id model.ObjectID, values model.Numbers) *rules.Rule[model.CastPermission] {
	return &rules.Rule[model.CastPermission]{
		Ref:  rules.Ref{Origin: rules.OriginInstruction, Source: r.object},
		View: r.g.view(r.source, r.you),
		Mod: model.CastPermission{
			From: r.g.objects.Object(id).Zone, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost(), ManaValue: model.Always(values),
		},
	}
}

// PutOnBottom puts the cards on the bottom of their owners' libraries at once, in a random order (401.4), one owner's cards after another's.
func (r *resolution) PutOnBottom(ids ...model.ObjectID) []model.LeftZone {
	if r.over {
		return nil
	}
	ids = slices.DeleteFunc(slices.Clone(ids), func(id model.ObjectID) bool { return !r.g.objects.Exists(id) || r.g.objects.IsAbility(id) })
	r.g.rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	ms := make([]objects.ZoneChange, len(ids))
	for i, id := range ids {
		ms[i] = objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneLibrary}, Bottom: true}
	}
	return zonechange.MoveAll((*zoneChangesPort)(r.g), ms)
}

// CopyCard creates a copy of the card in the zone it is in (707.12), and returns it for the effect to cast (608.2g).
func (r *resolution) CopyCard(id model.ObjectID) model.ObjectID {
	if r.over || !r.g.objects.Exists(id) || r.g.objects.IsAbility(id) {
		return 0
	}
	return zonechange.CopyCard((*zoneChangesPort)(r.g), id)
}
