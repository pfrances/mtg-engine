package cards

import (
	"slices"

	"mtg-engine/model"
)

func grayMerchantOfAsphodel() *model.OracleCard {
	return creatureCard(face("Gray Merchant of Asphodel", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				lost := ctx.LoseLife(devotionTo(ctx, black), ctx.Opponents()...)
				ctx.GainLife(lost, ctx.You())
			})).Paragraph(1),
		},
	}))
}

// devotionTo is "your devotion to [color]": the mana symbols of the color among the mana costs of permanents you control (700.5).
func devotionTo(v model.View, color model.Color) int {
	n := 0
	for _, id := range v.Permanents(youControl(model.ObjectFilter{})) {
		cost := v.Object(id).ManaCost
		n += cost.Symbols[color] + cost.Phyrexian[color]
		for h := model.HybridSymbolWU; h <= model.HybridSymbolGU; h++ {
			if halves := h.Halves(); slices.Contains(halves[:], color) {
				n += int(cost.Hybrid[h])
			}
		}
	}
	return n
}
