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
	} else if len(args) > 1 && (args[1] == "--help" || args[1] == "-h") {
		fmt.Println("Typhon Battlesnake Server and local dev.\nUses Minimax with alpha-beta pruning, floodfill and food distances.")
		fmt.Println("Usage:")
		fmt.Println("\t'go run . simulate [<fileName>]' To simulate the scenarios. Leave the fileName empty to run all, or specify file (eg: kill.json) to run specific scenario.")
		fmt.Println("\t'go run . [--pretty]' To run the server. Omit the '--pretty' flag if running multiple snakes with same server.")
		fmt.Println("\t'go run . test [<fileName>]' To run all the tests in the /requests/ folder. Add the fileName to run just one test.")
	} else {
		Serve(len(args) > 1 && args[1] == "--pretty")
	}
}
