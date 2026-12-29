package cards

import "mtg-engine/model"

func seraphSanctuary() *model.OracleCard {
	return landFace("Seraph Sanctuary", model.ColorColorless,
		model.Whenever(model.Enters(model.This()), youGainLife(1)).Paragraph(1),
		model.Whenever(model.Enters(model.A(youControl(angel()))), youGainLife(1)).Paragraph(2),
	)
}
