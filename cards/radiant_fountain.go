package cards

import "mtg-engine/model"

func radiantFountain() *model.OracleCard {
	return landFace("Radiant Fountain", model.ColorColorless, model.Whenever(model.Enters(model.This()), youGainLife(2)).Paragraph(1))
}
