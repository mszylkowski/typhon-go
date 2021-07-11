package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args
	if len(args) > 1 && args[1] == "simulate" {
		if len(args) > 2 {
			Simulate(args[2])
		} else {
			SimulateAll()
		}
	} else if len(args) > 1 && args[1] == "test" {
		if len(args) > 2 {
			Test(args[2])
		} else {
			TestAll()
		}
	} else if len(args) > 1 && args[1] == "leaderboard" {
		if len(args) > 2 && args[2] == "twos" {
			RunTwos()
		} else if len(args) > 2 && args[2] == "mores" {
			RunMoreThanTwos()
		} else {
			RunAll()
		}
	} else if len(args) > 1 && args[1] == "generate" {
		if len(args) > 2 && args[2] == "twos" {
			RunTwos()
		} else if len(args) > 2 && args[2] == "mores" {
			RunMoreThanTwos()
		} else {
			RunAll()
		}
	} else if len(args) > 1 && args[1] == "genetic" {
		if len(args) > 2 && args[2] == "showcase" {
			if len(args) > 3 && args[3] == "twos" {
				PlayDemoGameFromLastGeneration("genetic/twos", 2)
			} else {
				PlayDemoGameFromLastGeneration("genetic/all", 4)
			}
		} else {
			if len(args) > 2 && args[2] == "twos" {
				RunGeneticTwosAlgorithm()
			} else {
				RunGeneticAlgorithm()
			}
		}
	} else if len(args) > 1 && args[1] == "play" {
		if len(args) > 2 && args[2] == "top" {
			PlayTop()
		} else {
			Play()
		}
	} else if len(args) > 1 && (args[1] == "--help" || args[1] == "-h") {
		fmt.Println("Typhon Battlesnake Server and local dev.\nUses Minimax with alpha-beta pruning, floodfill and food distances.")
		fmt.Println("Usage:")
		fmt.Println("\t'go run . simulate [<fileName>]' To simulate the scenarios. Leave the fileName empty to run all, or specify file (eg: kill.json) to run specific scenario.")
		fmt.Println("\t'go run . [--pretty]' To run the server. Omit the '--pretty' flag if running multiple snakes with same server.")
		fmt.Println("\t'go run . test [<fileName>]' To run all the tests in the /requests/ folder. Add the fileName to run just one test.")
		fmt.Println("\t'go run . generate [<twos/mores>]' To create new genetic snakes that pass as many tests as possible. Only use twos or mores tests optionally with the extra arg.")
		fmt.Println("\t'go run . genetic showcase' To create new genetic snakes that pass as many tests as possible. Only use twos or mores tests optionally with the extra arg.")
		fmt.Println("\t'go run . play [top]' To create new genetic snakes that pass as many tests as possible. Pass [top] to play the 3 top snakes vs original")
	} else {
		Serve(len(args) > 1 && args[1] == "--pretty")
	}
}
