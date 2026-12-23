package cards

// Modal double-faced cards (712.3).

import "mtg-engine/model"

func valentinDeanOfTheVein() *model.OracleCard {
	// TODO(#422): the replacement effect and the triggered ability of the two faces.
	valentin := model.Permanent(face("Valentin, Dean of the Vein", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordMenace, model.KeywordLifelink),
	}))
	lisette := model.Permanent(face("Lisette, Dean of the Root", model.CopiableValues{}))
	return model.PartlyWired(model.ModalDoubleFaced(valentin, lisette), "Valentin's replacement effect that exiles a nontoken creature an opponent controls instead, and the Pest token it may create", "Lisette, Dean of the Root's triggered ability")
}

// payThreeLife is the text of the replacement effect of the lands that may have their controller pay 3 life as they enter (614.1c, 614.12a).
const payThreeLife = "As this land enters, you may pay 3 life. If you don't, it enters tapped."
