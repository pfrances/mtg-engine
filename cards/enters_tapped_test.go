package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLandEntersTapped checks when each land played from the hand enters tapped, given what its controller has on the battlefield.
func TestLandEntersTapped(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		land       string
		controlled []engine.Permanent
		tapped     bool
	}{
		// "This land enters tapped unless you control a Plains or an Island."
		{name: "check_land_with_nothing", land: "Glacial Fortress", tapped: true},
		{name: "check_land_with_a_plains", land: "Glacial Fortress", controlled: []engine.Permanent{{Card: "Plains"}}},
		{name: "check_land_with_an_island", land: "Glacial Fortress", controlled: []engine.Permanent{{Card: "Island"}}},
		{name: "check_land_with_a_mountain", land: "Glacial Fortress", controlled: []engine.Permanent{{Card: "Mountain"}}, tapped: true},
		{name: "check_land_with_an_opponents_plains", land: "Glacial Fortress", controlled: []engine.Permanent{{Card: "Plains", Owner: 1, EnteredUnder: 1}}, tapped: true},

		// "This land enters tapped."
		{name: "cycling_dual_land", land: "Irrigated Farmland", controlled: []engine.Permanent{{Card: "Plains"}, {Card: "Island"}}, tapped: true},

		// "This land enters tapped unless you control two or more basic lands."
		{name: "battle_land_with_one_basic_land", land: "Prairie Stream", controlled: []engine.Permanent{{Card: "Swamp"}}, tapped: true},
		{name: "battle_land_with_two_basic_lands", land: "Prairie Stream", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}}},
		{name: "battle_land_with_three_basic_lands", land: "Prairie Stream", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}}},
		{name: "battle_land_with_a_nonbasic_land_beside_one_basic", land: "Prairie Stream", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Breeding Pool"}}, tapped: true},
		{name: "battle_land_with_an_opponents_basic_land_beside_one", land: "Prairie Stream", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp", Owner: 1, EnteredUnder: 1}}, tapped: true},
		{name: "canopy_vista_with_one_basic_land", land: "Canopy Vista", controlled: []engine.Permanent{{Card: "Swamp"}}, tapped: true},
		{name: "sodden_verdure_with_two_basic_lands", land: "Sodden Verdure", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}}},
		{name: "rain_slicked_copse", land: "Rain-Slicked Copse", tapped: true},
		{name: "scattered_groves", land: "Scattered Groves", tapped: true},
		{name: "hinterland_harbor_with_nothing", land: "Hinterland Harbor", tapped: true},
		{name: "hinterland_harbor_with_a_forest", land: "Hinterland Harbor", controlled: []engine.Permanent{{Card: "Forest"}}},
		{name: "hinterland_harbor_with_an_island", land: "Hinterland Harbor", controlled: []engine.Permanent{{Card: "Island"}}},
		{name: "sunpetal_grove_with_a_forest", land: "Sunpetal Grove", controlled: []engine.Permanent{{Card: "Forest"}}},
		{name: "sunpetal_grove_with_a_plains", land: "Sunpetal Grove", controlled: []engine.Permanent{{Card: "Plains"}}},
		{name: "sunpetal_grove_with_an_island", land: "Sunpetal Grove", controlled: []engine.Permanent{{Card: "Island"}}, tapped: true},
		{name: "seaside_citadel", land: "Seaside Citadel", tapped: true},
		{name: "nomad_outpost", land: "Nomad Outpost", tapped: true},
		{name: "canyon_slough", land: "Canyon Slough", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Mountain"}}, tapped: true},
		{name: "dragonskull_summit_with_nothing", land: "Dragonskull Summit", tapped: true},
		{name: "dragonskull_summit_with_a_swamp", land: "Dragonskull Summit", controlled: []engine.Permanent{{Card: "Swamp"}}},
		{name: "dragonskull_summit_with_a_mountain", land: "Dragonskull Summit", controlled: []engine.Permanent{{Card: "Mountain"}}},
		{name: "dragonskull_summit_with_a_plains", land: "Dragonskull Summit", controlled: []engine.Permanent{{Card: "Plains"}}, tapped: true},
		{name: "smoldering_marsh_with_one_basic_land", land: "Smoldering Marsh", controlled: []engine.Permanent{{Card: "Swamp"}}, tapped: true},
		{name: "smoldering_marsh_with_two_basic_lands", land: "Smoldering Marsh", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}}},
		{name: "arcane_sanctum", land: "Arcane Sanctum", tapped: true},
		{name: "mystic_monastery", land: "Mystic Monastery", tapped: true},
		{name: "coastal_peak", land: "Coastal Peak", tapped: true},
		{name: "fetid_pools", land: "Fetid Pools", tapped: true},
		{name: "sunken_hollow_with_one_basic_land", land: "Sunken Hollow", controlled: []engine.Permanent{{Card: "Forest"}}, tapped: true},
		{name: "sunken_hollow_with_two_basic_lands", land: "Sunken Hollow", controlled: []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}}},
		{name: "scorched_geyser_with_one_basic_land", land: "Scorched Geyser", controlled: []engine.Permanent{{Card: "Forest"}}, tapped: true},
		{name: "scorched_geyser_with_two_basic_lands", land: "Scorched Geyser", controlled: []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}}},
		{name: "drowned_catacomb_with_a_mountain", land: "Drowned Catacomb", controlled: []engine.Permanent{{Card: "Mountain"}}, tapped: true},
		{name: "drowned_catacomb_with_an_island", land: "Drowned Catacomb", controlled: []engine.Permanent{{Card: "Island"}}},
		{name: "drowned_catacomb_with_a_swamp", land: "Drowned Catacomb", controlled: []engine.Permanent{{Card: "Swamp"}}},
		{name: "sulfur_falls_with_a_swamp", land: "Sulfur Falls", controlled: []engine.Permanent{{Card: "Swamp"}}, tapped: true},
		{name: "sulfur_falls_with_an_island", land: "Sulfur Falls", controlled: []engine.Permanent{{Card: "Island"}}},
		{name: "sulfur_falls_with_a_mountain", land: "Sulfur Falls", controlled: []engine.Permanent{{Card: "Mountain"}}},
		{name: "underground_river", land: "Underground River"},
		// The lands of the mono-black decks.
		{name: "barren_moor", land: "Barren Moor", controlled: []engine.Permanent{{Card: "Swamp"}}, tapped: true},
		{name: "bojuka_bog", land: "Bojuka Bog", controlled: []engine.Permanent{{Card: "Swamp"}}, tapped: true},
		{name: "memorial_to_folly", land: "Memorial to Folly", controlled: []engine.Permanent{{Card: "Swamp"}}, tapped: true},
		{name: "castle_locthwain_with_nothing", land: "Castle Locthwain", tapped: true},
		{name: "castle_locthwain_with_a_swamp", land: "Castle Locthwain", controlled: []engine.Permanent{{Card: "Swamp"}}},
		{name: "castle_locthwain_with_an_opponents_swamp", land: "Castle Locthwain", controlled: []engine.Permanent{{Card: "Swamp", Owner: 1, EnteredUnder: 1}}, tapped: true},
		{name: "witchs_cottage_with_two_other_swamps", land: "Witch's Cottage", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}}, tapped: true},
		{name: "witchs_cottage_with_three_other_swamps", land: "Witch's Cottage", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}}},
		{name: "witchs_cottage_with_two_swamps_and_an_opponents", land: "Witch's Cottage", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp", Owner: 1, EnteredUnder: 1}}, tapped: true},
		{name: "geier_reach_sanitarium", land: "Geier Reach Sanitarium"},
		{name: "cinder_glade_with_one_basic_land", land: "Cinder Glade", controlled: []engine.Permanent{{Card: "Swamp"}}, tapped: true},
		{name: "cinder_glade_with_two_basic_lands", land: "Cinder Glade", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}}},
		{name: "rootbound_crag_with_a_mountain", land: "Rootbound Crag", controlled: []engine.Permanent{{Card: "Mountain"}}},
		{name: "rootbound_crag_with_a_forest", land: "Rootbound Crag", controlled: []engine.Permanent{{Card: "Forest"}}},
		{name: "rootbound_crag_with_an_island", land: "Rootbound Crag", controlled: []engine.Permanent{{Card: "Island"}}, tapped: true},
		{name: "crumbling_necropolis", land: "Crumbling Necropolis", tapped: true},
		{name: "festering_thicket", land: "Festering Thicket", tapped: true},
		{name: "haunted_mire", land: "Haunted Mire", tapped: true},
		{name: "molten_tributary", land: "Molten Tributary", tapped: true},
		{name: "sacred_peaks", land: "Sacred Peaks", tapped: true},
		{name: "sunlit_marsh", land: "Sunlit Marsh", tapped: true},
		{name: "tangled_islet", land: "Tangled Islet", tapped: true},
		{name: "savage_lands", land: "Savage Lands", tapped: true},
		{name: "frontier_bivouac", land: "Frontier Bivouac", tapped: true},
		{name: "jungle_shrine", land: "Jungle Shrine", tapped: true},
		{name: "opulent_palace", land: "Opulent Palace", tapped: true},
		{name: "sandsteppe_citadel", land: "Sandsteppe Citadel", tapped: true},
		{name: "vernal_fen_with_one_basic_land", land: "Vernal Fen", controlled: []engine.Permanent{{Card: "Swamp"}}, tapped: true},
		{name: "vernal_fen_with_two_basic_lands", land: "Vernal Fen", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}}},
		{name: "woodland_cemetery_with_nothing", land: "Woodland Cemetery", tapped: true},
		{name: "woodland_cemetery_with_a_forest", land: "Woodland Cemetery", controlled: []engine.Permanent{{Card: "Forest"}}},
		{name: "lorehold_campus", land: "Lorehold Campus", tapped: true},
		{name: "prismari_campus", land: "Prismari Campus", tapped: true},
		{name: "quandrix_campus", land: "Quandrix Campus", tapped: true},
		{name: "silverquill_campus", land: "Silverquill Campus", tapped: true},
		{name: "witherbloom_campus", land: "Witherbloom Campus", tapped: true},
		{name: "fields_of_strife", land: "Fields of Strife", tapped: true},
		{name: "forum_of_amity", land: "Forum of Amity", tapped: true},
		{name: "paradox_gardens", land: "Paradox Gardens", tapped: true},
		{name: "spectacle_summit", land: "Spectacle Summit", tapped: true},
		{name: "titans_grave", land: "Titan's Grave", tapped: true},
		{name: "golgari_rot_farm", land: "Golgari Rot Farm", tapped: true},
		{name: "gruul_turf", land: "Gruul Turf", tapped: true},
		{name: "rakdos_carnarium", land: "Rakdos Carnarium", tapped: true},
		{name: "sheltered_thicket", land: "Sheltered Thicket", tapped: true},
		{name: "grand_coliseum", land: "Grand Coliseum", tapped: true},
		{name: "hidden_hideout", land: "Hidden Hideout", tapped: true},
		// "This land enters tapped unless you control two or fewer other lands."
		{name: "razorverge_thicket_with_two_other_lands", land: "Razorverge Thicket", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}}},
		{name: "razorverge_thicket_with_three_other_lands", land: "Razorverge Thicket", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}}, tapped: true},
		{name: "razorverge_thicket_with_two_lands_and_an_opponents", land: "Razorverge Thicket", controlled: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp", Owner: 1, EnteredUnder: 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{tc.land}}, {Life: 20}},
				Battlefield: tc.controlled,
			})

			land, err := g.PlayLand(0, g.Hand(0)[0])
			if err != nil {
				t.Fatalf("PlayLand(0, %s) returned unexpected error: %v", tc.land, err)
			}

			if o, _ := g.Object(land); o.Tapped != tc.tapped {
				t.Errorf("%s entered tapped = %t, want %t", tc.land, o.Tapped, tc.tapped)
			}
		})
	}
}
