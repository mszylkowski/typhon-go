package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"time"
	"typhon/battlesnake"
)

var (
	ruleset     = battlesnake.StandardRuleset{FoodSpawnChance: 100, MinimumFood: 1}
	moveIndex   = map[string]int{battlesnake.MoveLeft: 0, battlesnake.MoveRight: 1, battlesnake.MoveDown: 2, battlesnake.MoveUp: 3}
	allMoves    = []string{battlesnake.MoveLeft, battlesnake.MoveRight, battlesnake.MoveDown, battlesnake.MoveUp}
	minMaxCount = 0
)

func simulate() {
	minMaxDepth := -1
	moveRequest := readMoveRequest("requests/sample_request_n_4.json")
	moveRequest.Board.PrintMap(true)
	start := time.Now()
	move, heuristic := adaptiveMinMax(&moveRequest.Board, moveRequest.You.ID)
	fmt.Println("Best move:", move, "with estimate", heuristic)
	elapsed := time.Since(start)
	fmt.Printf("MinMax ran %d branches for depth %d, took %s (%s per iteration)\n", minMaxCount, minMaxDepth, elapsed, time.Duration(int(elapsed)/minMaxCount))
}

func readMoveRequest(filePath string) battlesnake.MoveRequest {
	jsonFile, err := os.Open(filePath)
	if err != nil {
		println(err.Error())
		defer jsonFile.Close()
		return battlesnake.MoveRequest{}
	}
	byteValue, err := ioutil.ReadAll(jsonFile)
	if err != nil {
		println(err.Error())
		defer jsonFile.Close()
		return battlesnake.MoveRequest{}
	}
	var moveRequest battlesnake.MoveRequest
	err = json.Unmarshal(byteValue, &moveRequest)
	if err != nil {
		println(err.Error())
		defer jsonFile.Close()
		return battlesnake.MoveRequest{}
	}
	defer jsonFile.Close()
	return moveRequest
}
