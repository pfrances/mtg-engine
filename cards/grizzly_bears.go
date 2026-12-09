package cards

import "mtg-engine/model"

func grizzlyBears() *model.OracleCard {
	return model.Permanent(face("Grizzly Bears", model.CopiableValues{}))
}
