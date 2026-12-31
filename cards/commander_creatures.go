package cards

import "mtg-engine/model"

// commanderCreaturesYouControlGet is "Commander creatures you control get +n/+n and have [keyword].".
func commanderCreaturesYouControlGet(n int, keyword model.Keyword) model.Static {
	commanders := where(creatureYouControl(), func(_ model.View, o model.Object) bool { return o.Commander })
	return model.Static{Effect: model.Continuous{
		Objects: model.Matching{Filter: commanders},
		Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: n, Toughness: n})}, model.AddKeywords{Keywords: keywords(keyword)}},
	}}
}
