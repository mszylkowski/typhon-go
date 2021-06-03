package main

import (
	"os"
)

func main() {
	args := os.Args
	if len(args) > 1 && args[1] == "simulate" {
		Simulate()
	} else if len(args) > 1 && args[1] == "simulate-all" {
		SimulateAll()
	} else {
		Serve(len(args) > 1 && args[1] == "--fast")
	}
}
