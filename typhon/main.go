package main

import (
	"os"
)

func main() {
	args := os.Args
	if len(args) > 1 && args[1] == "simulate" {
		Simulate()
	} else {
		Serve()
	}
}
