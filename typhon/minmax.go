package main

import (
	"fmt"
	"math"
	"typhon/battlesnake"
)

// Returns the best move with the estimate
func minMaxStep(board *battlesnake.BoardState, depth int, snakeID string) (string, float64) {
	minMaxCount += 1

	// Check if dead
	for _, snake := range board.Snakes {
		if snake.ID == snakeID && snake.EliminatedCause != battlesnake.NotEliminated {
			return "dead", float64(-100000 - depth)
		}
	}

	if depth == 0 {
		// println()
		// board.PrintMap(true)
		// fmt.Println(getHeuristics(board), estimate(snakeID, getHeuristics(board)))
		return "", estimate(snakeID, getHeuristics(board))
	}
	minHeuristics := []float64{math.Inf(1), math.Inf(1), math.Inf(1), math.Inf(1)}
	hasHeuristics := []bool{false, false, false, false}
	// Create children and run minmax on them
	for _, child := range GetBoardChildrenStates(board) {
		heuristicsIndex := moveIndex[child.GetMoveBy(snakeID)]
		_, minMaxVal := minMaxStep(&child.State, depth-1, snakeID)
		if minMaxVal < minHeuristics[heuristicsIndex] {
			minHeuristics[heuristicsIndex] = minMaxVal
		}
		hasHeuristics[heuristicsIndex] = true
	}

	// Find what move has max min estimation
	bestMove, bestMoveHeuristic := "", math.Inf(-1)
	for i, move := range allMoves {
		if hasHeuristics[i] && bestMoveHeuristic < minHeuristics[i] {
			bestMove, bestMoveHeuristic = move, minHeuristics[i]
		}
	}
	return bestMove, bestMoveHeuristic
}

func adaptiveMinMax(board *battlesnake.BoardState, snakeID string) (string, float64) {
	aliveSnakes := 0
	for _, snake := range board.Snakes {
		if snake.EliminatedCause == battlesnake.NotEliminated {
			aliveSnakes++
		}
	}
	if aliveSnakes == 4 {
		fmt.Println("Running adaptive MinMax with depth 2")
		return minMaxStep(board, 2, snakeID)
	} else if aliveSnakes == 3 {
		fmt.Println("Running adaptive MinMax with depth 3")
		return minMaxStep(board, 3, snakeID)
	} else if aliveSnakes == 2 {
		fmt.Println("Running adaptive MinMax with depth 5")
		return minMaxStep(board, 5, snakeID)
	} else if aliveSnakes == 1 {
		fmt.Println("Running adaptive MinMax with depth 8")
		return minMaxStep(board, 8, snakeID)
	} else {
		fmt.Println("Running adaptive MinMax with depth 1")
		return minMaxStep(board, 1, snakeID)
	}
}
