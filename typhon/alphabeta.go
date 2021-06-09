package main

import (
	"math"
)

var (
	AlphaBetaDepth map[int]int = map[int]int{4: 1, 3: 3, 2: 5, 1: 7}
)

// Returns the best move with the estimate, using alpha-beta pruning.
// Alpha keeps the worst outcome of the best move we already found (used to skip part of a move if the first responses of the move are bad for us).
// Beta keeps our best response to a given move by our opponents (used to skip moves of us if the first moves we make are good enough).
func alphaBetaStep(board *BoardState, depth int, snakeID string, alpha float64, beta float64) (string, float64) {
	// Check if dead
	if board.IsGameOver() || board.SnakeById(snakeID).EliminatedCause != NotEliminated {
		return "game over", Estimate(snakeID, board) - float64(depth)
	}

	if depth == 0 {
		return "deep", Estimate(snakeID, board)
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
	bestMove, bestMoveHeuristic := "noh", math.Inf(-1)
	for i, move := range AllMoves {
		if hasHeuristics[i] && bestMoveHeuristic < minHeuristics[i] {
			bestMove, bestMoveHeuristic = move, minHeuristics[i]
		}
	}
	LastEstimates = minHeuristics
	return bestMove, bestMoveHeuristic
}

// FixedAlphaBeta runs alpha beta with an given depth.
func FixedAlphaBeta(board *BoardState, depth int, snakeID string) (string, float64) {
	// fmt.Println("Running alphabeta with depth", depth, "with", len(board.Snakes), "snakes")
	return alphaBetaStep(board, depth, snakeID, math.Inf(-1), math.Inf(1))
}

// AdaptiveAlphaBeta runs alpha beta with an adapted depth to the number of snakes left.
func AdaptiveAlphaBeta(board *BoardState, snakeID string) (string, float64) {
	aliveSnakes := board.SnakesAlive()
	if aliveSnakes == 1 {
		return FixedMinMax(board, MinMaxDepth[1], snakeID)
	}
	if AlphaBetaDepth[aliveSnakes] > 0 {
		return FixedAlphaBeta(board, AlphaBetaDepth[aliveSnakes], snakeID)
	}
	return FixedAlphaBeta(board, 1, snakeID)
}
