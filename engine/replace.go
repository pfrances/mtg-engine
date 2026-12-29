package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// applying is the game as a replacement effect sees it as it modifies an event ([model.Replacing]): a view from its source for its controller, and the choices it has players make,
// about the affected object, 0 for an event that affects a player.
type applying struct {
	view

	affected model.ObjectID
}

var _ model.Replacing = (*applying)(nil)

// newApplying returns the game as the replacement effect of the source, controlled by you, sees it as it modifies an event that affects the affected object, as entering has it if it isn't nil.
func newApplying(g *Game, source model.ObjectID, you model.PlayerID, affected model.ObjectID, entering *layers.Row) *applying {
	a := &applying{g: g, source: source, you: you, asIf: entering, affected: affected}
	if entering != nil && source == affected {
		a.x = g.objects.Object(source).Cast().X // 107.3m: what a permanent's own effect on how it enters reads as X is that of the spell it was
	}
	return a
}

func (a *applying) MayPayLife(p model.PlayerID, n int) bool {
	return paying.MayPayLife((*payingPort)(a.g), p, n, a.affected)
}

func (a *applying) MayChooseObject(p model.PlayerID, purpose model.Purpose, m model.Matching) (chosen model.ObjectID, ok bool) {
	var among []model.ObjectID
	chooser := a.g.viewValue(a.source, p)
	before := replacement.BeforeEvent((*replacementPort)(a.g)) // 614.12a: what is already there, not what enters with it
	zones := cardtext.ZonesOf(m)
	if zones.Has(model.ZoneBattlefield) {
		for _, id := range before.Battlefield {
			if a.g.objects.Permanent(id) != nil && chooser.matches(&m.Filter, id) {
				among = append(among, id)
			}
		}
	}
	if zones.Has(model.ZoneGraveyard) {
		for _, id := range before.Graveyards {
			if chooser.matches(&m.Filter, id) {
				among = append(among, id)
			}
		}
	}
	if len(among) == 0 {
		return 0, false
	}
	o, ok := choosing.First(a.g.choose(choices.Choice{Player: p, Object: a.affected, Purpose: purpose, Options: choosing.ObjectOptions(among), Most: 1}))
	return o.Object, ok
}

// ChooseCreatureType offers every creature type of 205.3m, whether or not an object has it.
func (a *applying) ChooseCreatureType(p model.PlayerID) string {
	options := choosing.TextOptions(model.CreatureTypes())
	o, _ := choosing.First(a.g.choose(choices.Choice{Player: p, Object: a.affected, Purpose: model.Purpose{Action: model.ActionChooseCreatureType}, Options: options, Least: 1, Most: 1}))
	return o.Text
}

func (a *applying) ChooseColor(p model.PlayerID) model.Color {
	o, _ := choosing.First(a.g.choose(choices.Choice{Player: p, Object: a.affected, Purpose: model.Purpose{Action: model.ActionChooseColor}, Options: colorOptions(), Least: 1, Most: 1}))
	return o.Color
}

func (a *applying) ChooseOption(p model.PlayerID, purpose model.Purpose, options ...string) int {
	o, _ := choosing.First(a.g.choose(choices.Choice{Player: p, Object: a.affected, Purpose: purpose, Options: choosing.TextOptions(options), Least: 1, Most: 1}))
	return o.Number
}

// MayReveal shows nothing: the engine has no hidden information, so the choice is all there is to revealing, and the card stays where it is (701.20b).
// TODO(#113): show the card revealed, once a player sees only what they may.
func (a *applying) MayReveal(p model.PlayerID, f model.ObjectFilter) bool {
	options := choosing.ObjectOptions(a.Hand(p, f))
	_, revealed := choosing.First(a.g.choose(choices.Choice{Player: p, Object: a.affected, Purpose: model.Purpose{Action: model.ActionReveal}, Options: options, Most: 1}))
	return revealed
}
