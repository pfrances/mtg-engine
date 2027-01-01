package cards

import "mtg-engine/model"

// livingWeapon is "Living weapon" (702.92a): when this Equipment enters, create a 0/0 black Phyrexian Germ creature token, then attach this Equipment to it.
func livingWeapon() model.TriggeredAbility {
	return createsAndAttaches(phyrexianGermToken)
}

func phyrexianGermToken() model.Token {
	return model.CreatureToken(0, 0, model.NewColors(black), phyrexian, "Germ")
}
