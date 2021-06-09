package main

import (
	"context"
	"math"
	"time"
)

// RegularTimeout is the default time we'll spend computing iterative deepening.
const RegularTimeout time.Duration = time.Millisecond * 250

// NoMove should be the initial value for moveEstimate.Move.
const NoMove string = "NoMove"

type moveEstimate struct {
	Move string
	Estimate float64
	Depth int
}

// IterativeAlphaBeta runs alpha beta iteratively until a given amount of time passes.
func IterativeAlphaBeta(board *BoardState, snakeID string, timeout time.Duration) (string, float64) {
	aliveSnakes := board.SnakesAlive()
	startTime := time.Now()

	bestResponse := moveEstimate{Move: NoMove, Estimate: 0, Depth: 0}
	responseChan := make(chan moveEstimate)
	timeoutChan := time.After(timeout)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	go func() {
		localBestResponse := moveEstimate{Move: NoMove}
		for i := MinMaxDepth[aliveSnakes]; time.Since(startTime) < timeout; i++ {
			select {
			case <- ctx.Done():
				return
			default:
				currMove, currEstimate := FixedAlphaBetaWithPriority(board, i, snakeID, localBestResponse.Move)
				// fmt.Println(currMove, currEstimate, LastEstimates)
				if time.Since(startTime) >= timeout {
					break
				}
				localBestResponse = moveEstimate{Move: currMove, Estimate: currEstimate, Depth: i}
				responseChan <- localBestResponse
				LastIterativeEstimates = LastEstimates
			}
		}
	}()

	for {
		select {
		case response := <- responseChan:
			if (time.Since(startTime) > timeout ||
				math.IsInf(response.Estimate, 0) ||
				(math.Abs(response.Estimate - bestResponse.Estimate) <= 1 && math.Abs(response.Estimate) > -DeadEstimate * .5))  {
				return response.Move, response.Estimate
			} else {
				bestResponse = response
			}
		case <- timeoutChan:
			return bestResponse.Move, bestResponse.Estimate
		}
	}
}

func FixedAlphaBetaWithPriority(board *BoardState, depth int, snakeID string, movePriority string) (string, float64) {
	move, estimate := FixedAlphaBeta(board, depth, snakeID)
	if movePriority != NoMove && LastEstimates[MoveIndex[movePriority]] == estimate {
		return movePriority, estimate
	}
	return move, estimate
}
