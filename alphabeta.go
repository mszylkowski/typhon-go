package main

import (
	"math"
	"time"
)

var (
	AlphaBetaDepth map[int]int = map[int]int{6: 1, 5: 1, 4: 2, 3: 3, 2: 5, 1: 7}  // Will start at n-1
	TimeoutVal string = "Timeout"
)

type SnakeMeta struct {
	InitialLength 	int
	InitialDepth 	int
	Timeout 		time.Time
}



// Returns the best move with the estimate, using alpha-beta pruning.
// Alpha keeps the worst outcome of the best move we already found (used to skip part of a move if the first responses of the move are bad for us).
// Beta keeps our best response to a given move by our opponents (used to skip moves of us if the first moves we make are good enough).
func (meta *SnakeMeta) alphaBetaStep(board *BoardState, depth int, snakeID string, alpha float64, beta float64) (string, float64) {
	if !meta.Timeout.IsZero() && meta.Timeout.After(meta.Timeout) {
		return TimeoutVal, math.Inf(1)
	}
	
	// Check if dead
	if board.GetSnake(snakeID).EliminatedCause != NotEliminated {
		return "game over", Estimate(snakeID, board) + (float64(meta.InitialDepth) - float64(depth))
	} else if board.IsGameOver() {
		return "game over", Estimate(snakeID, board) - (float64(meta.InitialDepth) - float64(depth))
	}

	snakesAlive := board.SnakesAlive()

	snakeLengthHeuristic := StandardConfigFor4.LengthChangeWeight * float64(len(board.GetSnake(snakeID).Body) - meta.InitialLength)
	if snakesAlive == 2 {
		snakeLengthHeuristic = StandardConfigFor2.LengthChangeWeight * float64(len(board.GetSnake(snakeID).Body) - meta.InitialLength)
	}
	
	if depth == 0 {
		est := Estimate(snakeID, board)
		return NoMove, est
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
		if skipMove[moveIndex] || (snakesAlive > 6 && childIndex % 47 != 0) {
			continue
		}

		childState, _ := Ruleset.CreateNextBoardState(board, child.Moves)
		_, minMaxVal := meta.alphaBetaStep(childState, depth-1, snakeID, alpha, math.Min(minHeuristics[moveIndex], beta))

		// Skip the responses for this move if found a value lower or equal to than alpha.
		if minMaxVal <= alpha {
			skipMove[moveIndex] = true
		}
		if minMaxVal < minHeuristics[moveIndex] {
			minHeuristics[moveIndex] = minMaxVal
			// childStates[moveIndex] = childSt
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
	bestMove, bestMoveHeuristic := "NoMove", math.Inf(-1)
	for i, move := range AllMoves {
		if hasHeuristics[i] && bestMoveHeuristic < minHeuristics[i] {
			bestMove, bestMoveHeuristic = move, minHeuristics[i]
		}
	}
	LastEstimates = minHeuristics
	// fmt.Println(bestMove, bestMoveHeuristic + snakeLengthHeuristic)
	// board.PrintMap(true, snakeID)
	// childStates[MoveIndex[bestMove]].PrintMap(true, snakeID)
	return bestMove, bestMoveHeuristic + snakeLengthHeuristic
}

// FixedAlphaBeta runs alpha beta with an given depth.
func FixedAlphaBeta(board *BoardState, depth int, snakeID string) (string, float64) {
	meta := SnakeMeta{InitialLength: len(board.GetSnake(snakeID).Body), InitialDepth: depth}
	// fmt.Println("Running alphabeta with depth", depth, "with", len(board.Snakes), "snakes")
	move, est := meta.alphaBetaStep(board, depth, snakeID, math.Inf(-1), math.Inf(1))
	return move, est
}

// FixedAlphaBeta runs alpha beta with an given depth.
func FixedAlphaBetaTimed(board *BoardState, depth int, snakeID string, timeout time.Time) (string, float64) {
	meta := SnakeMeta{InitialLength: len(board.GetSnake(snakeID).Body), InitialDepth: depth, Timeout: timeout}
	// fmt.Println("Running alphabeta with depth", depth, "with", len(board.Snakes), "snakes")
	move, est := meta.alphaBetaStep(board, depth, snakeID, math.Inf(-1), math.Inf(1))
	return move, est
}

// AdaptiveAlphaBeta runs alpha beta with an adapted depth to the number of snakes left.
func AdaptiveAlphaBeta(board *BoardState, snakeID string) (string, float64) {
	aliveSnakes := board.SnakesAlive()
	if AlphaBetaDepth[aliveSnakes] > 0 {
		return FixedAlphaBeta(board, AlphaBetaDepth[aliveSnakes], snakeID)
	}
	return FixedAlphaBeta(board, 1, snakeID)
}
