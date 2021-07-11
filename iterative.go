package main

import (
	"context"
	"math"
	"math/rand"
	"time"
)

// RegularTimeout is the default time we'll spend computing iterative deepening.
const RegularTimeout time.Duration = time.Millisecond * 250

// NoMove should be the initial value for moveEstimate.Move.
const NoMove string = "NoMove"

type MoveEstimate struct {
	Move string
	Estimate float64
	Depth int
}

// IterativeAlphaBeta runs alpha beta iteratively until a given amount of time passes.
func IterativeAlphaBeta(board *BoardState, snakeID string, timeout time.Duration) MoveEstimate {
	aliveSnakes := board.SnakesAlive()
	startTime := time.Now()

	bestResponse := MoveEstimate{Move: NoMove, Estimate: 0, Depth: 0}
	responseChan := make(chan MoveEstimate)
	timeoutChan := time.After(timeout)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	go func() {
		localBestResponse := MoveEstimate{Move: NoMove}
		endTime := time.Now().Add(timeout)
		for i := AlphaBetaDepth[aliveSnakes]-1; time.Since(startTime) < timeout; i++ {
			select {
			case <- ctx.Done():
				return
			default:
				currMove, currEstimate := FixedAlphaBetaWithPriority(board, i, snakeID, localBestResponse.Move, endTime)
				// fmt.Println(currMove, currEstimate, LastEstimates)
				if time.Since(startTime) >= timeout {
					break
				}
				localBestResponse = MoveEstimate{Move: currMove, Estimate: currEstimate, Depth: i}
				responseChan <- localBestResponse
				LastIterativeEstimates = LastEstimates
			}
		}
	}()

	snakeMoves := make([]string, 0, 4)
	head := board.GetSnake(snakeID).Body[0]
	boardCollisionMatrix := board.GetBoardCollisionMatrix()
	if boardCollisionMatrix.CanBeEmpty(Coord{X: head.X - 1, Y: head.Y}) {
		snakeMoves = append(snakeMoves, MoveLeft)
	}
	if boardCollisionMatrix.CanBeEmpty(Coord{X: head.X + 1, Y: head.Y}) {
		snakeMoves = append(snakeMoves, MoveRight)
	}
	if boardCollisionMatrix.CanBeEmpty(Coord{X: head.X, Y: head.Y - 1}) {
		snakeMoves = append(snakeMoves, MoveDown)
	}
	if boardCollisionMatrix.CanBeEmpty(Coord{X: head.X, Y: head.Y + 1}) || len(snakeMoves) == 0 {
		snakeMoves = append(snakeMoves, MoveUp)
	}

	if len(snakeMoves) == 1 {
		return MoveEstimate{Move: snakeMoves[0], Estimate: Estimate(snakeID, board), Depth: 0}
	}

	for {
		select {
		case response := <- responseChan:
			if response.Move == TimeoutVal {
				continue
			}
			if (time.Since(startTime) > timeout ||
				math.IsInf(response.Estimate, 0) ||
				(math.Abs(response.Estimate - bestResponse.Estimate) <= 1 && math.Abs(response.Estimate) > -DeadEstimate * .5))  {
				return response
			} else {
				bestResponse = response
			}
		case <- timeoutChan:
			if bestResponse.Move == NoMove {
				bestResponse.Move = snakeMoves[rand.Intn(len(snakeMoves))]
				bestResponse.Estimate = 0
			}
			return bestResponse
		}
	}
}

func FixedAlphaBetaWithPriority(board *BoardState, depth int, snakeID string, movePriority string, timeout time.Time) (string, float64) {
	move, estimate := FixedAlphaBetaTimed(board, depth, snakeID, timeout)
	if movePriority != NoMove && LastEstimates[MoveIndex[movePriority]] == estimate {
		return movePriority, estimate
	}
	return move, estimate
}
