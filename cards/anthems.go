package cards

import "mtg-engine/model"

// The static abilities that raise the creatures their text names.

// getsPlusOnePlusOne is "[what matches] get +1/+1.".
func getsPlusOnePlusOne(f model.ObjectFilter) model.Static {
	return model.Static{Effect: model.Continuous{
		Objects: model.Matching{Filter: f},
		Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
	}}
}

// getsPlusOnePlusOneAndHas is "[what matches] get +1/+1 and have [keyword]".
func getsPlusOnePlusOneAndHas(f model.ObjectFilter, keyword model.Keyword) model.Static {
	s := getsPlusOnePlusOne(f)
	s.Effect.Mods = append(s.Effect.Mods, model.AddKeywords{Keywords: keywords(keyword)})
	return s
}
