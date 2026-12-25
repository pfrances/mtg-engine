package engine

import (
	"slices"

	"mtg-engine/engine/internal/casting"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// A spell or ability may instruct a player to cast a card as it resolves (608.2g): cascade, discover, "cast it without paying its mana cost". The player casts it
// by the one sequence of 601.2 ([casting.Casting.Cast]), through the permission the instruction gives; what differs from casting with priority is only that they need none,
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
	return r.mayCast(id, model.CastPermission{Spells: model.AnySpell, Instead: model.WithoutPayingManaCost(), ManaValue: model.Always(values)})
}

// MayCastFor has the player you choose whether to cast the card for the cost, if they can begin to, then cast it, as [resolution.MayCastWithoutPaying] does.
func (r *resolution) MayCastFor(id model.ObjectID, instead model.AlternativeCost) bool {
	return r.mayCast(id, model.CastPermission{Spells: model.AnySpell, Instead: instead})
}

// MayCastOneWithoutPaying has you choose one of the cards you can begin to cast as the filter says without paying their mana costs, or none, then cast it (608.2g).
func (r *resolution) MayCastOneWithoutPaying(among []model.ObjectID, spells model.CastFilter) bool {
	permission := model.CastPermission{Spells: spells, Instead: model.WithoutPayingManaCost()}
	var castable []model.ObjectID
	for _, id := range among {
		if _, _, ok := r.canBegin(id, permission); ok {
			castable = append(castable, id)
		}
	}
	// One chosen that turns out not to be castable, as one with no legal target, is taken back, and the choice made again (601.2e, 734.1).
	for {
		id, chosen := r.MayChoose(r.you, model.Purpose{Action: model.ActionCast}, castable)
		if !chosen {
			return false
		}
		if begun, granted, ok := r.canBegin(id, permission); ok && r.castBegun(id, begun, granted) {
			return true
		}
		castable = slices.DeleteFunc(castable, func(other model.ObjectID) bool { return other == id })
	}
}

// mayCast has you choose whether to cast the card as the permission of the instruction allows, from the zone it is in, if you can begin to, then cast it (608.2g).
func (r *resolution) mayCast(id model.ObjectID, permission model.CastPermission) bool {
	begun, granted, ok := r.canBegin(id, permission)
	return ok && r.May(r.you, model.Purpose{Action: model.ActionCast}) && r.castBegun(id, begun, granted)
}

// canBegin reports whether you can begin to cast the card as the permission of the instruction allows (601.3), and returns that permission as given.
func (r *resolution) canBegin(id model.ObjectID, permission model.CastPermission) (casting.Begun, *rules.Rule[model.CastPermission], bool) {
	if !r.g.players.InGame(r.you) || !r.g.objects.Exists(id) || r.g.objects.IsAbility(id) {
		return casting.Begun{}, nil, false
	}
	granted := r.instructed(id, permission)
	begun, err := r.g.casting.CanBegin((*castingPort)(r.g), r.you, id, granted)
	return begun, granted, err == nil
}

// castBegun casts the card you can begin to cast, the Chooser making the choices of the cast, and reports whether it was cast.
func (r *resolution) castBegun(id model.ObjectID, begun casting.Begun, granted *rules.Rule[model.CastPermission]) bool {
	proposal, announced, ok := r.g.casting.Choose((*castingPort)(r.g), begun, r.object)
	return ok && r.g.casting.Cast((*castingPort)(r.g), r.you, id, granted, proposal, announced) == nil
}

// instructed returns the permission the instruction gives to cast the card from where it is.
func (r *resolution) instructed(id model.ObjectID, permission model.CastPermission) *rules.Rule[model.CastPermission] {
	permission.From = r.g.objects.Object(id).Zone
	return &rules.Rule[model.CastPermission]{
		Ref:  rules.Ref{Origin: rules.OriginInstruction, Source: r.object},
		View: r.g.view(r.source, r.you),
		Mod:  permission,
	}
}

// CopyCard creates a copy of the card in the zone it is in (707.12), and returns it for the effect to cast (608.2g).
func (r *resolution) CopyCard(id model.ObjectID) model.ObjectID {
	if r.over || !r.g.objects.Exists(id) || r.g.objects.IsAbility(id) {
		return 0
	}
	return zonechange.CopyCard((*zoneChangesPort)(r.g), id)
}
