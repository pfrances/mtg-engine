package libraries

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// offerMiracle has player p, who has just drawn the card, the first of the turn, reveal it for a miracle ability it has, if they wish (702.94a-b): each of its
// miracle abilities is offered until one reveals it. A card without one is offered to nobody.
// TODO(#752): that the owner of the card drawn is asked, which the others see ([engine.PlayerView.Question]), tells them it has miracle, against 400.2.
func offerMiracle(w *world.State, g Asks, p model.PlayerID, card model.ObjectID) {
	for _, ab := range w.Characteristics(card).Abilities {
		keyword, ok := ab.Def.(*cardtext.ParameterizedDef)
		if !ok || keyword.Keyword != model.KeywordMiracle {
			continue
		}
		c := choices.Choice{Player: p, Object: card, Purpose: model.Purpose{Action: model.ActionReveal}, Options: []choices.Option{{Kind: choices.OptionKindObject, Object: card}}, Most: 1}
		if _, revealed := choosing.First(g.Choose(c)); revealed {
			g.Reveal([]model.ObjectID{card})
			g.TriggerReflexive(card, p, model.MiracleTriggering(card, keyword.Cost))
			return
		}
	}
}
