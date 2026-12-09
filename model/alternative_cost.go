package model

// CostsThrough returns the costs the permission lets a spell with these values be cast for (118.9, 601.2b):
//   - the one it applies, if it applies one ([CastPermission].Instead);
//   - the one it names that this face has, if it names one ("using its warp ability"), and none if the face hasn't;
//   - otherwise the mana cost, which is the zero [AlternativeCost], and the face's own costs.
//
// Only this face's costs count, never another object's (Bolas's Citadel's) nor another face's (712.8c, 716.3a): the engine passes the values of the form cast.
func (v *CopiableValues) CostsThrough(p CastPermission) []AlternativeCost {
	if p.Instead.Name != "" {
		return []AlternativeCost{p.Instead}
	}
	if p.Using != "" {
		if a, ok := v.costUsing(p.Using); ok {
			return []AlternativeCost{a}
		}
		return nil
	}
	return append([]AlternativeCost{{}}, v.AlternativeCosts...)
}

// costUsing returns the alternative cost of that name which the face has, or which a permission of its own applies (warp) (118.9).
func (v *CopiableValues) costUsing(name string) (a AlternativeCost, ok bool) {
	for _, p := range v.Own.Permissions {
		if p.Instead.Name == name {
			return p.Instead, true
		}
	}
	for _, a := range v.AlternativeCosts {
		if a.Name == name {
			return a, true
		}
	}
	return AlternativeCost{}, false
}
