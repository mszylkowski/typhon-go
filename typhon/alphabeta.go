package main

import (
	"fmt"
	"math"
)

// Returns the best move with the estimate, using alpha-beta pruning.
// Alpha keeps the worst outcome of the best move we already found (used to skip part of a move if the first responses of the move are bad for us).
// Beta keeps our best response to a given move by our opponents (used to skip moves of us if the first moves we make are good enough).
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
	ourMoveRepetitions := len(children) / moveCounts[0]  // How many times we evaluate each of our moves.
	for childIndex, child := range children {
		ourMove := child.GetMoveBy(snakeID)
		moveIndex := MoveIndex[ourMove]
		if skipMove[moveIndex] {
			continue
		}

		_, minMaxVal := alphaBetaStep(&child.State, depth-1, snakeID, alpha, math.Min(minHeuristics[moveIndex], beta))

		// Skip the responses for this move if found a value lower or equal to than alpha.
		if minMaxVal <= alpha {
			skipMove[moveIndex] = true
		}
		if minMaxVal < minHeuristics[moveIndex] {
			minHeuristics[moveIndex] = minMaxVal
		}

		// If last child of this move, update alpha and beta if found better.
		if childIndex % ourMoveRepetitions == ourMoveRepetitions - 1 {
			if alpha < minHeuristics[moveIndex] {
				alpha = minHeuristics[moveIndex]
			}
			// If this move is better than beta, we return it.
			if minHeuristics[moveIndex] >= beta {
				return ourMove, minHeuristics[moveIndex]
			}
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
		return fixedAlphaBeta(board, 6, snakeID)
	} else if aliveSnakes == 1 {
		// For one snake, minmax is the same as alphabeta.
		return fixedMinMax(board, 8, snakeID)
	} else {
		return fixedAlphaBeta(board, 2, snakeID)
	}
}
