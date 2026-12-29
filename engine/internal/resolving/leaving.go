package resolving

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// spellLeaving is what moving an instant or sorcery spell that is done resolving off the stack asks (608.2n).
type spellLeaving interface {
	State(id model.ObjectID) layers.ObjectState
	Cast(id model.ObjectID) objects.CastRecord
	Characteristics(id model.ObjectID) layers.Characteristics
	Controller(id model.ObjectID) model.PlayerID
	Move(c objects.ZoneChange) model.LeftZone
	CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous)
	CreateDelayed(source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility)
}

// leaveStack puts the instant or sorcery spell where it goes once it is done resolving, its owner's graveyard unless something it does as it resolves says otherwise.
func (*Resolving) leaveStack(g spellLeaving, spell model.ObjectID, resolved bool) {
	switch {
	case resolved && g.State(spell).Form == model.FormAdventure: // 716.3
		card := g.Move(exiling(spell)).Became
		that := model.TheseObjects{card}
		g.CreateEffect(spell, g.Controller(spell), model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{ // 716.3d: "that player may play it"
			{Scope: that, Mod: model.CastPermission{From: model.ZoneExile, Spells: notAsAdventure}},
			{Scope: that, Mod: model.LandPermission{From: model.ZoneExile, Lands: model.AnyCard}}, // no filter against the Adventure: only faces that are lands are asked about, and an Adventure is an instant or sorcery (205.3k)
		}})
	case resolved && g.Cast(spell).From == model.ZoneHand && g.Characteristics(spell).Keywords.Has(model.KeywordRebound):
		controller := g.Controller(spell)
		if card := g.Move(exiling(spell)).Became; card != 0 { // 608.2n: a spell that left the stack while it resolved isn't exiled
			g.CreateDelayed(spell, controller, rebound(card)) // 702.88a, 603.7d
		}
	default:
		g.Move(objects.ZoneChange{ID: spell, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}}) // 608.2b, 608.2n
	}
}

// exiling is the spell going to exile.
func exiling(spell model.ObjectID) objects.ZoneChange {
	return objects.ZoneChange{ID: spell, Enters: layers.ObjectState{Zone: model.ZoneExile}}
}

// notAsAdventure covers a spell that isn't cast as its Adventure: a card exiled on an adventure can't be cast as the Adventure again (716.3d).
func notAsAdventure(_ model.View, c model.Casting) bool { return c.Spell.Form != model.FormAdventure }

// rebound is the delayed triggered ability of the card a rebounding spell exiled: at the beginning of its controller's next upkeep, they may cast it
// from exile without paying its mana cost (702.88a). A card that has left exile is another object by then, and isn't cast (603.7c, 400.7).
func rebound(card model.ObjectID) model.TriggeredAbility {
	return model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
		ctx.MayCastWithoutPaying(card, model.AtLeast(0))
	}))
}
