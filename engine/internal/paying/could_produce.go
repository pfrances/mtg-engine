package paying

import (
	"slices"

	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// landsLooked are the lands a mana ability that adds what a land could produce looks at (106.7), those player p controls or those p's opponents do,
// and the types of mana the ability can add of what it finds there: any type, or a color only (106.1b).
type landsLooked struct {
	p         model.PlayerID
	opponents bool
	adds      manaTypes
}

// include reports whether a land the player controls is one of them.
func (l landsLooked) include(controller model.PlayerID) bool {
	return (controller == l.p) != l.opponents
}

// oneThatLandsCouldProduce returns one mana of the chosen type, for an ability that adds one of those the lands could produce, or why the choice is illegal.
func oneThatLandsCouldProduce(w *world.State, from landsLooked, chosen model.Color) (model.Mana, error) {
	types := typesLandsCouldProduce(w, from)
	if types == 0 {
		return model.Mana{}, nil // 106.7: no type can be defined this way, so the ability adds nothing
	}
	return oneOf(types, chosen)
}

// typesLandsCouldProduce returns the types of mana the ability that looks at the lands could add (106.7). A land that adds what other lands could is followed to those,
// each set of them being looked at once, so that abilities that only look at one another add no type.
func typesLandsCouldProduce(w *world.State, from landsLooked) manaTypes {
	var types manaTypes
	looks := []landsLooked{from}
	for i := 0; i < len(looks); i++ {
		for _, id := range w.Battlefield() {
			if !looks[i].include(w.Controller(id)) || !w.Characteristics(id).Types.Has(model.CardTypeLand) {
				continue
			}
			could, further := couldProduce(w, id)
			types |= could & looks[i].adds
			for _, l := range further {
				l.adds &= looks[i].adds // what reaches the first ability goes through this land's
				if !slices.Contains(looks, l) {
					looks = append(looks, l)
				}
			}
		}
	}
	return types
}

// couldProduce returns the types of mana the permanent's mana abilities could add of themselves, whatever their costs and whether they can be activated now (106.7),
// and the lands those that add what a land could produce look at, which are for the caller to follow.
func couldProduce(w *world.State, id model.ObjectID) (types manaTypes, looks []landsLooked) {
	for _, ab := range w.Characteristics(id).Abilities {
		a, ok := ab.Def.(*cardtext.ManaDef)
		if !ok || timesAdded(w, w.Controller(id), id, a) == 0 { // 106.7: it would produce no mana
			continue
		}
		switch a.Kind {
		case model.ManaAbilityKindFixed:
			types |= typesWhere(func(c model.Color) bool { return a.Mana[c] > 0 })
		case model.ManaAbilityKindAnyColor, model.ManaAbilityKindAnyCombination:
			types |= allFiveColors()
		case model.ManaAbilityKindCommanderIdentity:
			types |= commanderIdentityColors(w, w.Controller(id))
		case model.ManaAbilityKindOpponentLandColor:
			looks = append(looks, landsLooked{p: w.Controller(id), opponents: true, adds: allFiveColors()})
		case model.ManaAbilityKindYourLandType:
			looks = append(looks, landsLooked{p: w.Controller(id), adds: allTypes()})
		case model.ManaAbilityKindColorAmong:
			types |= colorsAmong(w, w.Controller(id), id, a.Among)
		case model.ManaAbilityKindChosenColor:
			types |= chosenColor(w, w.Controller(id), id)
		}
	}
	return types, looks
}
