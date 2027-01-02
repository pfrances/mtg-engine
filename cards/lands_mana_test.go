package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLandsAddTheirColorsOfMana checks what each land taps for, with its basic land types (305.6) or its "{T}: Add": each of its colors by one of its abilities, and no other.
func TestLandsAddTheirColorsOfMana(t *testing.T) {
	t.Parallel()

	const white, blue, black, red, green, colorless = model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen, model.ColorColorless
	for land, want := range map[string][]model.Color{
		"Canopy Vista":            {white, green},
		"Temple of Epiphany":      {blue, red},
		"Temple of Malady":        {black, green},
		"Temple of Silence":       {white, black},
		"Temple of Triumph":       {red, white},
		"Spire Garden":            {red, green},
		"Undergrowth Stadium":     {black, green},
		"Lorehold Campus":         {red, white},
		"Prismari Campus":         {blue, red},
		"Quandrix Campus":         {green, blue},
		"Silverquill Campus":      {white, black},
		"Witherbloom Campus":      {black, green},
		"Fields of Strife":        {red, white},
		"Forum of Amity":          {white, black},
		"Paradox Gardens":         {green, blue},
		"Spectacle Summit":        {blue, red},
		"Titan's Grave":           {black, green},
		"Golgari Rot Farm":        {black, green},
		"Gruul Turf":              {red, green},
		"Rakdos Carnarium":        {black, red},
		"Sheltered Thicket":       {red, green},
		"Necroblossom Snarl":      {black, green},
		"Flamekin Village":        {red},
		"Ash Barrens":             {colorless},
		"Alchemist's Refuge":      {colorless},
		"Sodden Verdure":          {blue, green},
		"Rain-Slicked Copse":      {blue, green},
		"Scattered Groves":        {white, green},
		"Hinterland Harbor":       {blue, green},
		"Sunpetal Grove":          {white, green},
		"Earth, Sector 001":       {blue, green},
		"Risa":                    {white, green},
		"Vulcan":                  {white, blue},
		"Temple of Enlightenment": {white, blue},
		"Temple of Mystery":       {blue, green},
		"Temple of Plenty":        {white, green},
		"Sea of Clouds":           {white, blue},
		"Seaside Citadel":         {white, blue, green},
		"Tranquil Landscape":      {colorless},
		"Canyon Slough":           {black, red},
		"Dragonskull Summit":      {black, red},
		"Smoldering Marsh":        {black, red},
		"Temple of Malice":        {black, red},
		"Vault of Champions":      {white, black},
		"Nomad Outpost":           {red, white, black},
		"Shattered Landscape":     {colorless},
		"Arcane Sanctum":          {white, blue, black},
		"Mystic Monastery":        {blue, red, white},
		"Coastal Peak":            {blue, red},
		"Fetid Pools":             {blue, black},
		"Sunken Hollow":           {blue, black},
		"Scorched Geyser":         {blue, red},
		"Drowned Catacomb":        {blue, black},
		"Sulfur Falls":            {blue, red},
		"Training Center":         {blue, red},
		"Morphic Pool":            {blue, black},
		"Perilous Landscape":      {colorless},
		"Contaminated Landscape":  {colorless},
		"Bountiful Promenade":     {white, green},
		"Luxury Suite":            {black, red},
		"Rejuvenating Springs":    {blue, green},
		"Spectator Seating":       {white, red},
		"Cinder Glade":            {red, green},
		"Rootbound Crag":          {red, green},
		"Crumbling Necropolis":    {blue, black, red},
		"Razorverge Thicket":      {white, green},
		"Vernal Fen":              {black, green},
		"Savage Lands":            {black, red, green},
		"Woodland Cemetery":       {black, green},
		"Festering Thicket":       {black, green},
		"Haunted Mire":            {black, green},
		"Molten Tributary":        {blue, red},
		"Sacred Peaks":            {red, white},
		"Sunlit Marsh":            {white, black},
		"Tangled Islet":           {green, blue},
		"Frontier Bivouac":        {green, blue, red},
		"Jungle Shrine":           {red, green, white},
		"Opulent Palace":          {black, green, blue},
		"Sandsteppe Citadel":      {white, black, green},
		"High Market":             {colorless},
		"Grim Backwoods":          {colorless},
		"Llanowar Wastes":         {colorless, black, green},
		"Yavimaya Coast":          {colorless, green, blue},
	} {
		t.Run(land, func(t *testing.T) {
			t.Parallel()

			start := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}, Battlefield: []engine.Permanent{{Card: land}}}

			var got []model.Color
			for ability := range 4 {
				g := mustGameAt(t, start)
				if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: ability}); err != nil {
					continue
				}
				for _, c := range []model.Color{white, blue, black, red, green, colorless} {
					if mustPlayer(t, g, 0).ManaPool[c] == 1 {
						got = append(got, c)
					}
				}
			}

			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("%s adds %v, want %v", land, got, want)
			}
		})
	}
}
