// Package cards holds the cards, written against the domain model alone: it doesn't know the engine, and the engine knows none of them.
package cards

import "mtg-engine/model"

const phyrexian, human, druid = "Phyrexian", "Human", "Druid" // creature types (205.3m) several cards share

// All returns every card, built anew by each call.
func All() []*model.OracleCard {
	return []*model.OracleCard{
		atraxaPraetorsVoice(),
		timelineCuller(),
		novaHellkite(),
		lashwhipPredator(),
		knightLuminary(),
		gigastormTitan(),
		embraceOblivion(),
		diplomaticRelations(),
		closeEncounter(),
		breenaTheDemagogue(),
		brokersConfluence(),
		contaminantGrafter(),
		diabolicEdict(),
		fynnTheFangbearer(),
		grenzoHavocRaiser(),
		grizzlyBears(),
		heartlessAct(),
		hullbreakerHorror(),
		metastaticEvangel(),
		nornsDecree(),
		rejectImperfection(),
		sinkIntoStupor(),
		swordsToPlowshares(),
		thrummingbird(),
		veneratedRotpriest(),
		voidwingHybrid(),
		vraskasFall(),
		zulaportCutthroat(),
		thaliaGuardianOfThraben(),
		lurrusOfTheDreamDen(), kessDissidentMage(), bolassCitadel(), omniscience(), garruksHorde(), lightUpTheStage(), hostageTaker(),
		shatterskullSmashing(), valentinDeanOfTheVein(), lunarchVeteran(),
		vedalkenOrrery(), rout(), teferiTimeRaveler(), berserk(), drannithMagistrate(), voidWinnower(), gaddockTeeg(), laviniaAzoriusRenegade(), ruleOfLaw(),
		silence(), grandAbolisher(), trinisphere(), borneUponAWind(), teferiMageOfZhalfir(), dressDown(),
		bonecrusherGiant(), farAway(), phyrexianFleshgorger(),
		humility(), opalescence(), gloriousAnthem(),
		crashingTide(), mutualDestruction(), colossalRattlewurm(),
		nyxbornRollicker(),
		galacticWayfarer(), lumenClassFrigate(), fellGravship(),
	}
}
