package main

import (
	"fmt"
	"math"
)

// Returns the best move with the estimate
func minMaxStep(board *BoardState, depth int, snakeID string) (string, float64) {

	// Check if dead
	if board.GetSnake(snakeID).EliminatedCause != NotEliminated {
		return "dead", float64(-100000 - depth)
	}

	if depth == 0 {
		return "", Estimate(snakeID, board)
	}
	minHeuristics := []float64{math.Inf(1), math.Inf(1), math.Inf(1), math.Inf(1)}
	hasHeuristics := []bool{false, false, false, false}
	// Create children and run minmax with alpha beta on them
	_, children := GetBoardChildrenStates(board, snakeID)
	for _, child := range children {
		ourMove := child.GetMoveBy(snakeID)
		heuristicsIndex := MoveIndex[ourMove]
		_, minMaxVal := minMaxStep(&child.State, depth-1, snakeID)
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
	return bestMove, bestMoveHeuristic
}

func fixedMinMax(board *BoardState, depth int, snakeID string) (string, float64) {
	fmt.Println("Running minmax with depth", depth, "with", len(board.Snakes), "snakes")
	return minMaxStep(board, depth, snakeID)
}

func adaptiveMinMax(board *BoardState, snakeID string) (string, float64) {
	aliveSnakes := 0
	for _, snake := range board.Snakes {
		if snake.EliminatedCause == NotEliminated {
			aliveSnakes++
		}
	}
	if aliveSnakes == 4 {
		return fixedMinMax(board, 2, snakeID)
	} else if aliveSnakes == 3 {
		return fixedMinMax(board, 2, snakeID)
	} else if aliveSnakes == 2 {
		return fixedMinMax(board, 4, snakeID)
	} else if aliveSnakes == 1 {
		return fixedMinMax(board, 8, snakeID)
	} else {
		return fixedMinMax(board, 1, snakeID)
	}
}
