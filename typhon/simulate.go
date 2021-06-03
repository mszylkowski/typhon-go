package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"time"
)

var (
	// Ruleset is the standard ruleset.
	Ruleset = StandardRuleset{FoodSpawnChance: 100, MinimumFood: 1}
	// MoveIndex contains at what index each move should be stored.
	MoveIndex = map[string]int{MoveLeft: 0, MoveRight: 1, MoveDown: 2, MoveUp: 3}
	// AllMoves contains a list of all the moves as strings.
	AllMoves = []string{MoveLeft, MoveRight, MoveDown, MoveUp}
)

// Simulate runs the simulation for a secific file containing a MoveRequest JSON.
func Simulate() {
	moveRequest := readMoveRequest("requests/4.json")
	moveRequest.Board.PrintMap(true)
	start := time.Now()
	count := 0
	for ; count < 10; count++ {
		adaptiveMinMax(&moveRequest.Board, moveRequest.You.ID)
		// fmt.Println("Best move:", move, "with estimate", heuristic)
	}
	elapsed := time.Since(start)
	fmt.Printf("Simulated %d times, took %s (%s each)\n", count, elapsed, time.Duration(int(elapsed)/count))
}

func readMoveRequest(filePath string) MoveRequest {
	jsonFile, err := os.Open(filePath)
	if err != nil {
		println(err.Error())
		defer jsonFile.Close()
		return MoveRequest{}
	}
	byteValue, err := ioutil.ReadAll(jsonFile)
	if err != nil {
		println(err.Error())
		defer jsonFile.Close()
		return MoveRequest{}
	}
	var moveRequest MoveRequest
	err = json.Unmarshal(byteValue, &moveRequest)
	if err != nil {
		println(err.Error())
		defer jsonFile.Close()
		return MoveRequest{}
	}
	defer jsonFile.Close()
	return moveRequest
}
