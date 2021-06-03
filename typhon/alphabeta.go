package main

import (
	"fmt"
	"math"
)

// Returns the best move with the estimate, using alpha-beta pruning.
// Alpha starts at -infinite (discard any states that are lower or equal).
func alphaBetaStep(board *BoardState, depth int, snakeID string, alpha float64, beta float64) (string, float64) {
	// Check if dead
	if board.GetSnake(snakeID).EliminatedCause != NotEliminated {
		return "dead", float64(-100000 - depth)
	}

	if depth == 0 {
		return "", Estimate(snakeID, board)
	}
	minHeuristics := []float64{math.Inf(1), math.Inf(1), math.Inf(1), math.Inf(1)}
	hasHeuristics := []bool{false, false, false, false}
	skipMove := []bool{false, false, false, false}
	// Create children and run minmax with alpha beta on them
	moveCounts, children := GetBoardChildrenStates(board, snakeID)
	ourMoveRepetitions := len(children) / moveCounts[0]  // How many times we evaluate each of our moves
	for childIndex, child := range children {
		ourMove := child.GetMoveBy(snakeID)
		moveIndex := MoveIndex[ourMove]
		if skipMove[moveIndex] {
			continue
		}

		_, minMaxVal := alphaBetaStep(&child.State, depth-1, snakeID, alpha, math.Inf(1))

		// Skip this set of moves if found a value lower than alpha
		if minMaxVal < alpha {
			skipMove[moveIndex] = true
		}

		// Update minHeuristics if found a worse scenario for a move.
		if minMaxVal < minHeuristics[moveIndex] {
			minHeuristics[moveIndex] = minMaxVal
		}
		// If last child of this move, update alpha if found a larger alpha.
		if childIndex % ourMoveRepetitions == ourMoveRepetitions - 1 && alpha < minHeuristics[moveIndex] {
			alpha = minHeuristics[moveIndex]
		}
		hasHeuristics[moveIndex] = true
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

func fixedAlphaBeta(board *BoardState, depth int, snakeID string) (string, float64) {
	fmt.Println("Running alphabeta with depth", depth, "with", len(board.Snakes), "snakes")
	return alphaBetaStep(board, depth, snakeID, math.Inf(-1), math.Inf(1))
}

func adaptiveAlphaBeta(board *BoardState, snakeID string) (string, float64) {
	aliveSnakes := 0
	for _, snake := range board.Snakes {
		if snake.EliminatedCause == NotEliminated {
			aliveSnakes++
		}
	}
	if aliveSnakes == 4 {
		return fixedAlphaBeta(board, 2, snakeID)
	} else if aliveSnakes == 3 {
		return fixedAlphaBeta(board, 3, snakeID)
	} else if aliveSnakes == 2 {
		return fixedAlphaBeta(board, 5, snakeID)
	} else if aliveSnakes == 1 {
		// For one snake, minmax is the same as alphabeta.
		return fixedMinMax(board, 8, snakeID)
	} else {
		return fixedAlphaBeta(board, 2, snakeID)
	}
}
