package main

import (
	"math"
	"typhon/battlesnake"
)

type HeuristicData struct {
	DistToFoods       []CoordDistance
	SquaresControlled int32
	Health            int32
	Length            int32
}

type CoordDistance struct {
	Coord battlesnake.Coord
	Dist  int32
}

type BoardChild struct {
	State battlesnake.BoardState
	Moves []battlesnake.SnakeMove
}

func getHeuristics(state *battlesnake.BoardState) map[string]HeuristicData {
	snakes := state.Snakes
	heuristics := make(map[string]HeuristicData, len(snakes))
	boardVoronoi := state.GetBoardVoronoiMatrix()
	for _, snake := range snakes {
		heuristic := HeuristicData{Health: snake.Health, Length: int32(len(snake.Body))}
		if snake.EliminatedCause != battlesnake.NotEliminated {
			heuristic.Health = -1
		} else {
			heuristic.SquaresControlled = boardVoronoi.ClosedSetSizes[snake.ID]
		}
		heuristics[snake.ID] = heuristic
	}
	// TODO(mszylkowski): Run voronoi to get the Squares Controlled by each snake and food
	return heuristics
}

func estimate(snakeID string, heuristics map[string]HeuristicData) float64 {
	snakeHeuristic := heuristics[snakeID]
	if snakeHeuristic.Health < 0 {
		return math.Inf(-1)
	}
	var foodDist int32 = 100
	if len(snakeHeuristic.DistToFoods) > 0 {
		foodDist = int32(snakeHeuristic.DistToFoods[0].Dist)
	}

	var sumOtherHealths int32 = 0
	for otherSnakeID, heuristicData := range heuristics {
		if snakeID != otherSnakeID {
			sumOtherHealths += heuristicData.Health
		}
	}
	if sumOtherHealths < 0 {
		return math.Inf(1)
	}
	squaresControlled := snakeHeuristic.SquaresControlled
	if squaresControlled < snakeHeuristic.Length {
		return float64(squaresControlled) - 100
	}
	return float64(snakeHeuristic.Health - foodDist*2 + snakeHeuristic.Length*100 + snakeHeuristic.SquaresControlled - sumOtherHealths)
}

func GetBoardChildrenStates(state *battlesnake.BoardState) []BoardChild {
	aliveSnakes := make([]battlesnake.Snake, 0, len(state.Snakes))
	for _, snake := range state.Snakes {
		if snake.EliminatedCause == battlesnake.NotEliminated {
			aliveSnakes = append(aliveSnakes, snake)
		}
	}
	movesBySnake := make([][]battlesnake.SnakeMove, len(aliveSnakes))
	boardCollisionMatrix := state.GetBoardCollisionMatrix()
	productOfMoves := 1
	cumulativeProducts := make([]int, len(aliveSnakes))
	// Find out what moves each snake can do
	for i, snake := range aliveSnakes {
		if snake.EliminatedCause != battlesnake.NotEliminated {
			continue
		}
		snakeMoves := make([]battlesnake.SnakeMove, 0, 4)
		head := snake.Body[0]
		if boardCollisionMatrix.IsEmpty(battlesnake.Coord{X: head.X - 1, Y: head.Y}) {
			snakeMoves = append(snakeMoves, battlesnake.SnakeMove{ID: snake.ID, Move: battlesnake.MoveLeft})
		}
		if boardCollisionMatrix.IsEmpty(battlesnake.Coord{X: head.X + 1, Y: head.Y}) {
			snakeMoves = append(snakeMoves, battlesnake.SnakeMove{ID: snake.ID, Move: battlesnake.MoveRight})
		}
		if boardCollisionMatrix.IsEmpty(battlesnake.Coord{X: head.X, Y: head.Y - 1}) {
			snakeMoves = append(snakeMoves, battlesnake.SnakeMove{ID: snake.ID, Move: battlesnake.MoveDown})
		}
		if boardCollisionMatrix.IsEmpty(battlesnake.Coord{X: head.X, Y: head.Y + 1}) || len(snakeMoves) == 0 {
			snakeMoves = append(snakeMoves, battlesnake.SnakeMove{ID: snake.ID, Move: battlesnake.MoveUp})
		}
		movesBySnake[i] = snakeMoves
		cumulativeProducts[i] = productOfMoves
		productOfMoves *= len(snakeMoves)
	}

	// Combine moves that snakes can do to generate list of boards
	boardStates := make([]BoardChild, productOfMoves)
	for count := 0; count < productOfMoves; count++ {
		boardStates[count].Moves = make([]battlesnake.SnakeMove, len(state.Snakes))
		for j, snakeMoves := range movesBySnake {
			boardStates[count].Moves[j] = snakeMoves[(count/cumulativeProducts[j])%len(snakeMoves)]
		}
		newState, _ := ruleset.CreateNextBoardState(state, boardStates[count].Moves)
		boardStates[count].State = *newState
	}
	return boardStates
}

func (child *BoardChild) GetMoveBy(snakeID string) string {
	for _, snakeMove := range child.Moves {
		if snakeMove.ID == snakeID {
			return snakeMove.Move
		}
	}
	return battlesnake.MoveUp
}
