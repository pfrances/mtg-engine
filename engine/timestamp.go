package engine

// restamp has the permanent receive a new timestamp (613.7e, 613.7g; 613.7f once face-down exists, #125). The effects of its static abilities have it as well, or keep the later one of the effect that granted
// each, in the same relative order (613.7a): see [layers.StaticStamp]. Its caller opens the bracket of a change of what the layers read ([settling.changingLayers]).
func (g *Game) restamp(id ObjectID) { g.objects.byID[id].Timestamp = g.layers.Tick() }
