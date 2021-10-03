package main

import (
	"math"
)

var (
	MinMaxDepth map[int]int = map[int]int{4: 2, 3: 3, 2: 4, 1: 7}
)

// Returns the best move with the estimate
func minMaxStep(board *BoardState, depth int, snakeID string) (string, float64) {
	// Check if dead
	if board.IsGameOver() {
		return "game over", Estimate(snakeID, board) - float64(depth)
	}

	if depth == 0 {
		return "deep", Estimate(snakeID, board)
	}
	minHeuristics := []float64{math.Inf(1), math.Inf(1), math.Inf(1), math.Inf(1)}
	hasHeuristics := []bool{false, false, false, false}
	// Create children and run minmax with alpha beta on them
	_, children := GetBoardChildrenStates(board, snakeID)
	for _, child := range children {
		ourMove := child.GetMoveBy(snakeID)
		heuristicsIndex := MoveIndex[ourMove]
		childState, _ := Ruleset.CreateNextBoardState(board, child.Moves)
		_, minMaxVal := minMaxStep(childState, depth-1, snakeID)
		if minMaxVal < minHeuristics[heuristicsIndex] {
			minHeuristics[heuristicsIndex] = minMaxVal
		}
		hasHeuristics[heuristicsIndex] = true
	}

	// Find what move has max min estimation
	bestMove, bestMoveHeuristic := "", math.Inf(-1)
	for i, move := range AllMoves {
		if hasHeuristics[i] && bestMoveHeuristic < minHeuristics[i] {
			bestMove, bestMoveHeuristic = move, minHeuristics[i]
		}
	}
	LastEstimates = minHeuristics
	return bestMove, bestMoveHeuristic
}

// FixedMinMax runs min max with a given depth.
func FixedMinMax(board *BoardState, depth int, snakeID string) (string, float64) {
	// fmt.Println("Running minmax with depth", depth, "with", len(board.Snakes), "snakes")
	return minMaxStep(board, depth, snakeID)
}

// AdaptiveMinMax runs min max with an adapted depth to the number of snakes left.
func AdaptiveMinMax(board *BoardState, snakeID string) (string, float64) {
	aliveSnakes := board.SnakesAlive()
	if MinMaxDepth[aliveSnakes] > 0 {
		return FixedMinMax(board, MinMaxDepth[aliveSnakes], snakeID)
	}
	return FixedMinMax(board, 1, snakeID)
}
