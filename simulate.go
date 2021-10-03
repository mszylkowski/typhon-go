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
	Ruleset = StandardRuleset{FoodSpawnChance: 15, MinimumFood: 1}
	// MoveIndex contains at what index each move should be stored.
	MoveIndex = map[string]int{MoveLeft: 0, MoveRight: 1, MoveDown: 2, MoveUp: 3}
	// AllMoves contains a list of all the moves as strings.
	AllMoves = []string{MoveLeft, MoveRight, MoveDown, MoveUp}
)

// Simulate runs the simulation for a secific file containing a MoveRequest JSON.
func Simulate(fileName string) {
	moveRequest := ReadMoveRequest("requests/" +  fileName)
	moveRequest.Board.PrintMap(true, moveRequest.You.ID)
	start := time.Now()
	count := 0
	for count = 0; count < 1; count++ {
		move, heuristic := FixedAlphaBeta(&moveRequest.Board, AlphaBetaDepth[moveRequest.Board.SnakesAlive()], moveRequest.You.ID)
		// move, heuristic := IterativeAlphaBeta(&moveRequest.Board, moveRequest.You.ID, RegularTimeout)
		fmt.Println("Best move:", move, "with estimate", heuristic, "after", time.Since(start))
	}
	// fmt.Printf("Simulated iterative alphabeta %d times, took %s (%s each)\n", count, time.Since(start), time.Duration(int(time.Since(start))/count))

	// start = time.Now()
	// for count = 0; count < 1; count++ {
	// 	move, heuristic := AdaptiveMinMax(&moveRequest.Board, moveRequest.You.ID)
	// 	fmt.Println("Best move:", move, "with estimate", heuristic)
	// }
	// fmt.Printf("Simulated minmax %d times, took %s (%s each)\n", count, time.Since(start), time.Duration(int(time.Since(start))/count))
}

// SimulateAll runs the simulation for all files containing a MoveRequest JSON.
func SimulateAll() {
	files, err := ioutil.ReadDir("requests")
	if err != nil {
		return
	}
	for _, file := range files {
		fmt.Println("\nFile:", file.Name())
		moveRequest := ReadMoveRequest("requests/" + file.Name())
		moveRequest.Board.PrintMap(true, moveRequest.You.ID)
		start := time.Now()
		// move, heuristic := IterativeAlphaBeta(&moveRequest.Board, moveRequest.You.ID, RegularTimeout)
		move, heuristic := FixedAlphaBeta(&moveRequest.Board, AlphaBetaDepth[moveRequest.Board.SnakesAlive()], moveRequest.You.ID)
		fmt.Println("Best move:", move, "with estimate", heuristic)
		fmt.Printf("Simulated alphabeta, took %s\n", time.Since(start))
	}
}

// ReadMoveRequest returns the MoveRequest for the filepath
func ReadMoveRequest(filePath string) MoveRequest {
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
