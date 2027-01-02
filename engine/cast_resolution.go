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
// and that no timing restriction applies; no player receives priority after it while the resolution lasts ([priority.Give]).
// The choices the sequence needs aren't given beforehand, as the player's act gives them:
// the Chooser makes them, in the order 601.2 announces them (601.2b-c), before anything moves, so that a cast that can't be completed leaves the game as it was (601.2e, 734.1), but for the mana abilities it can't reverse.
// Casting a copy of a card (707.12) goes through the same sequence in this mode: the copy is created in the zone the card is in ([zonechange.CopyCard]) and cast from there, as the card would be.
// TODO(#125, 707.12a): an effect that creates several copies and says "may cast" has the player choose for each one whether to cast it; the effects written so far make one.
// TODO(#125, 707.13, 707.14): the copy of a card defined by name, or as it last existed in a graveyard (Garth One-Eye, Magar of the Magic Strings).
// TODO(#125, 707.10): the copy of a card that another player owns is owned by that player here, and not by the player who casts it, as the copy of a spell is.

// MayCast has the player you choose whether to cast the card, paying its cost, if they can begin to (601.3), then cast it (608.2g).
func (r *resolution) MayCast(id model.ObjectID) bool {
	return r.mayCast(id, model.CastPermission{Spells: model.AnySpell})
}

// MayCastExilingInstead is [resolution.MayCast] for a spell that is exiled if it would be put into a graveyard.
func (r *resolution) MayCastExilingInstead(id model.ObjectID) bool {
	return r.mayCast(id, model.CastPermission{Spells: model.AnySpell, ExileInstead: true})
}

// MayCastWithoutPaying has the player you choose whether to cast the card without paying its mana cost, if they can begin to (601.3, 608.2d), then cast it (608.2g).
func (r *resolution) MayCastWithoutPaying(id model.ObjectID, values model.Numbers) bool {
	return r.mayCast(id, model.CastPermission{Spells: model.AnySpell, Instead: model.WithoutPayingManaCost(), ManaValue: model.Always(values)})
}

// MayCastWithoutPayingExilingInstead is [resolution.MayCastWithoutPaying] for a spell of any mana value that is exiled if it would be put into a graveyard.
func (r *resolution) MayCastWithoutPayingExilingInstead(id model.ObjectID) bool {
	return r.mayCast(id, model.CastPermission{Spells: model.AnySpell, Instead: model.WithoutPayingManaCost(), ExileInstead: true})
}

// MayCastFor has the player you choose whether to cast the card for the cost, if they can begin to, then cast it, as [resolution.MayCastWithoutPaying] does.
func (r *resolution) MayCastFor(id model.ObjectID, instead model.AlternativeCost) bool {
	return r.mayCast(id, model.CastPermission{Spells: model.AnySpell, Instead: instead})
}

// MayCastOneWithoutPaying has you choose one of the cards you can begin to cast as the filter and the mana values say without paying their mana costs, or none,
// then cast it (608.2g).
func (r *resolution) MayCastOneWithoutPaying(among []model.ObjectID, spells model.CastFilter, values model.Numbers) bool {
	return r.LetCastOneWithoutPaying(r.you, among, spells, values) != 0
}

// LetCastOneWithoutPaying has player p choose as [resolution.MayCastOneWithoutPaying] has you, and cast it, and returns the spell it becomes; 0 if they cast none.
func (r *resolution) LetCastOneWithoutPaying(p model.PlayerID, among []model.ObjectID, spells model.CastFilter, values model.Numbers) model.ObjectID {
	permission := model.CastPermission{Spells: spells, ManaValue: model.Always(values), Instead: model.WithoutPayingManaCost()}
	var castable []model.ObjectID
	for _, id := range among {
		if _, _, ok := r.canBegin(p, id, permission); ok {
			castable = append(castable, id)
		}
	}
	// One chosen that turns out not to be castable, as one with no legal target, is taken back, and the choice made again (601.2e, 734.1).
	for {
		id, chosen := r.MayChoose(p, model.Purpose{Action: model.ActionCast}, castable)
		if !chosen {
			return 0
		}
		if begun, granted, ok := r.canBegin(p, id, permission); ok {
			if spell := r.castBegun(p, id, begun, granted); spell != 0 {
				return spell
			}
		}
		castable = slices.DeleteFunc(castable, func(other model.ObjectID) bool { return other == id })
	}
}

// mayCast has you choose whether to cast the card as the permission of the instruction allows, from the zone it is in, if you can begin to, then cast it (608.2g).
func (r *resolution) mayCast(id model.ObjectID, permission model.CastPermission) bool {
	begun, granted, ok := r.canBegin(r.you, id, permission)
	return ok && r.May(r.you, model.Purpose{Action: model.ActionCast}) && r.castBegun(r.you, id, begun, granted) != 0
}

// canBegin reports whether player p can begin to cast the card as the permission of the instruction allows (601.3), and returns that permission as given.
func (r *resolution) canBegin(p model.PlayerID, id model.ObjectID, permission model.CastPermission) (casting.Begun, *rules.Rule[model.CastPermission], bool) {
	if !r.g.world.Players.InGame(p) || !r.g.world.Objects.Exists(id) || r.g.world.Objects.IsAbility(id) {
		return casting.Begun{}, nil, false
	}
	granted := r.instructed(p, id, permission)
	begun, err := r.g.casting.CanBegin(&r.g.world, (*asks)(r.g), p, id, granted)
	return begun, granted, err == nil
}

// castBegun has player p cast the card they can begin to cast, the Chooser making the choices of the cast, and returns the spell it becomes; 0 if it isn't cast.
func (r *resolution) castBegun(p model.PlayerID, id model.ObjectID, begun casting.Begun, granted *rules.Rule[model.CastPermission]) model.ObjectID {
	proposal, announced, ok := r.g.casting.Choose(&r.g.world, (*asks)(r.g), begun, r.object)
	if !ok {
		return 0
	}
	var spell model.ObjectID
	err := r.g.duringAct(func() (err error) {
		spell, err = r.g.casting.Cast(&r.g.world, (*asks)(r.g), p, id, granted, proposal, announced)
		return err
	})
	if err != nil {
		return 0
	}
	return spell
}

// instructed returns the permission the instruction gives player p, its "you", to cast the card from where it is.
func (r *resolution) instructed(p model.PlayerID, id model.ObjectID, permission model.CastPermission) *rules.Rule[model.CastPermission] {
	permission.From = r.g.world.Objects.Object(id).Zone
	return &rules.Rule[model.CastPermission]{
		Ref:  rules.Ref{Origin: rules.OriginInstruction, Source: r.object},
		View: r.g.view(r.source, p),
		Mod:  permission,
	}
}

// CopyCard creates a copy of the card in the zone it is in (707.12), and returns it for the effect to cast (608.2g).
func (r *resolution) CopyCard(id model.ObjectID) model.ObjectID {
	if r.over || !r.g.world.Objects.Exists(id) || r.g.world.Objects.IsAbility(id) {
		return 0
	}
	return zonechange.CopyCard(&r.g.world, (*asks)(r.g), id)
}
