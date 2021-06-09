package main

import (
	"math"
	"sort"
)

var(
	DeadEstimate float64 = -100000
)

// HeuristicData contains the heuristics for a snake with respects to the BoardState.
type HeuristicData struct {
	DistToFoods       []CoordDistance
	SquaresControlled int32
	Health            int32
	Length            int32
}

// CoordDistance is a pair of a coordinate and distance (could be Manhattan distance or pathfinding).
type CoordDistance struct {
	Coord Coord
	Dist  int32
}

// BoardChild contains the new BoardState and SnakeMoves for a child.
type BoardChild struct {
	State BoardState
	Moves []SnakeMove
}

// GetHeuristics calculates the heuristics for a BoardState and returns the scores for all snakes.
func GetHeuristics(state *BoardState, snakeID string) map[string]HeuristicData {
	heuristics := make(map[string]HeuristicData, len(state.Snakes))
	boardVoronoi := state.GetBoardVoronoiMatrix(snakeID)
	for _, snake := range state.Snakes {
		heuristic := HeuristicData{Health: snake.Health, Length: int32(len(snake.Body))}
		if snake.EliminatedCause != NotEliminated {
			heuristic.Health = -1
		} else {
			heuristic.SquaresControlled = boardVoronoi.ClosedSetSizes[snake.ID]
		}
		heuristics[snake.ID] = heuristic
	}
	for _, food := range state.Food {
		matrixIndex := food.X+food.Y*boardVoronoi.Width
		snakeIndex := boardVoronoi.Matrix[matrixIndex]
		if snakeIndex > 0 {
			foodSnake := state.Snakes[snakeIndex - 1].ID
			coordDist := CoordDistance{
				Coord: food,
				Dist: boardVoronoi.TurnMatrix[matrixIndex],
			}
			foodHeuristics := heuristics[foodSnake]
			foodHeuristics.DistToFoods = append(foodHeuristics.DistToFoods, coordDist)
			if len(foodHeuristics.DistToFoods) >= 2 {
				sort.Slice(foodHeuristics.DistToFoods, func(i, j int) bool {
					return foodHeuristics.DistToFoods[i].Dist < foodHeuristics.DistToFoods[j].Dist
				})
			}
			heuristics[foodSnake] = foodHeuristics
		}
	}
	return heuristics
}

// Estimate generates an estimate of the BoardState value for a snake; higher is better.
func Estimate(snakeID string, state *BoardState) float64 {
	ourSnake := state.GetSnake(snakeID)
	sumOtherHealths := int32(0)
	for _, snake := range state.Snakes {
		if snakeID != snake.ID && snake.EliminatedCause == NotEliminated {
			sumOtherHealths += snake.Health
		}
	}
	// Calculate death scenarios (before using heuristics so it's fast)
	if ourSnake.EliminatedCause != NotEliminated && sumOtherHealths <= 0 {
		return DeadEstimate * 0.01 // Used to fix untie.json
	} else if ourSnake.EliminatedCause != NotEliminated {
		if ourSnake.EliminatedCause == EliminatedByHeadToHeadCollision {
			return DeadEstimate * 0.8
		}
		if ourSnake.EliminatedCause == EliminatedByCollision {
			return DeadEstimate * 0.9
		}
		return DeadEstimate
	} else if sumOtherHealths <= 0 && len(state.Snakes) > 1 {
		return math.Inf(1)
	}
	if state.SnakesAlive() == 2 {
		for _, snake := range state.Snakes {
			if snake.ID != snakeID {
				return EstimateForTwoSnakes(state, snakeID, snake.ID)
			}
		}
	}
	heuristics := GetHeuristics(state, snakeID)
	snakeHeuristic := heuristics[snakeID]
	// Calculate distance to closest food.
	foodDist := int32(100)
	if len(snakeHeuristic.DistToFoods) > 0 {
		foodDist = int32(snakeHeuristic.DistToFoods[0].Dist) * 10
	}
	// Check if there's enough space for us.
	if snakeHeuristic.SquaresControlled < snakeHeuristic.Length {
		return float64(snakeHeuristic.SquaresControlled) - 100
	}
	squaresWeight := int32(1)
	if snakeHeuristic.Length >= state.Width {
		squaresWeight = 5
	}
	squaresControlled := float64(snakeHeuristic.SquaresControlled)
	if state.SnakesAlive() > 2 {
		squaresControlled = math.Min(float64(snakeHeuristic.SquaresControlled), float64(snakeHeuristic.Length * 2))
	}

	squaresControlledEstimate := squaresControlled * float64(squaresWeight)
	healthEstimate := float64(snakeHeuristic.Length*100 - foodDist) - float64(snakeHeuristic.Health)
	return squaresControlledEstimate + healthEstimate
}

func EstimateForTwoSnakes(state *BoardState, ourID string, theirID string) float64 {
	heuristics := GetHeuristics(state, ourID)
	ourHeuristic := heuristics[ourID]
	theirHeuristic := heuristics[theirID]
	theirEstimate := 0.0
	// Calculate distance to closest food.
	ourFoodDist, theirFoodDist := int32(100), int32(100)
	if len(ourHeuristic.DistToFoods) > 0 {
		ourFoodDist = int32(ourHeuristic.DistToFoods[0].Dist) * 10
	}
	if len(theirHeuristic.DistToFoods) > 0 {
		theirFoodDist = int32(theirHeuristic.DistToFoods[0].Dist) * 10
	}
	// Check if there's enough space for us.
	if ourHeuristic.SquaresControlled < ourHeuristic.Length {
		return float64(ourHeuristic.SquaresControlled - ourHeuristic.Length) - 100
	} else if theirHeuristic.SquaresControlled < theirHeuristic.Length {
		theirEstimate += float64(theirHeuristic.SquaresControlled - theirHeuristic.Length) - 100
	}
	squaresControlledEstimate := float64(ourHeuristic.SquaresControlled * 2 - theirHeuristic.SquaresControlled)
	healthEstimate := float64((ourHeuristic.Length - theirHeuristic.Length)*100 - ourFoodDist + theirFoodDist - ourHeuristic.Health)
	return squaresControlledEstimate + healthEstimate - theirEstimate
}

// GetBoardChildrenStates returns all the children of a board, which represent states that could happen on the next turn.
// States are ordered first by the move our snake does.
func GetBoardChildrenStates(state *BoardState, snakeID string) ([]int, []BoardChild) {
	aliveSnakes := make([]Snake, 0, len(state.Snakes))
	// Make snake list with our snake first.
	ourSnake := state.GetSnake(snakeID)
	if ourSnake.EliminatedCause == NotEliminated {
		aliveSnakes = append(aliveSnakes, *ourSnake)
	}
	for _, snake := range state.Snakes {
		if snake.ID != snakeID && snake.EliminatedCause == NotEliminated {
			aliveSnakes = append(aliveSnakes, snake)
		}
	}
	movesBySnake := make([][]SnakeMove, len(aliveSnakes))
	moveCounts := make([]int, len(aliveSnakes))
	boardCollisionMatrix := state.GetBoardCollisionMatrix()
	productOfMoves := 1
	cumulativeProducts := make([]int, len(aliveSnakes))  // How many snakes come next
	// Find out what moves each snake can do
	for i := len(aliveSnakes) - 1; i >= 0; i-- {
		snake := aliveSnakes[i]
		if snake.EliminatedCause != NotEliminated {
			continue
		}
		snakeMoves := make([]SnakeMove, 0, 4)
		head := snake.Body[0]
		if boardCollisionMatrix.CanBeEmpty(Coord{X: head.X - 1, Y: head.Y}) {
			snakeMoves = append(snakeMoves, SnakeMove{ID: snake.ID, Move: MoveLeft})
		}
		if boardCollisionMatrix.CanBeEmpty(Coord{X: head.X + 1, Y: head.Y}) {
			snakeMoves = append(snakeMoves, SnakeMove{ID: snake.ID, Move: MoveRight})
		}
		if boardCollisionMatrix.CanBeEmpty(Coord{X: head.X, Y: head.Y - 1}) {
			snakeMoves = append(snakeMoves, SnakeMove{ID: snake.ID, Move: MoveDown})
		}
		if boardCollisionMatrix.CanBeEmpty(Coord{X: head.X, Y: head.Y + 1}) || len(snakeMoves) == 0 {
			snakeMoves = append(snakeMoves, SnakeMove{ID: snake.ID, Move: MoveUp})
		}
		movesBySnake[i] = snakeMoves
		moveCounts[i] = len(snakeMoves)
		cumulativeProducts[i] = productOfMoves
		productOfMoves *= len(snakeMoves)
	}

	// Combine moves that snakes can do to generate list of boards
	boardStates := make([]BoardChild, productOfMoves)
	for count := 0; count < productOfMoves; count++ {
		boardStates[count].Moves = make([]SnakeMove, len(state.Snakes))
		for j, snakeMoves := range movesBySnake {
			boardStates[count].Moves[j] = snakeMoves[(count/cumulativeProducts[j])%len(snakeMoves)]
		}
		newState, _ := Ruleset.CreateNextBoardState(state, boardStates[count].Moves)
		boardStates[count].State = *newState
	}
	return moveCounts, boardStates
}

// GetMoveBy returns the move last done by a given snake.
func (child *BoardChild) GetMoveBy(snakeID string) string {
	for _, snakeMove := range child.Moves {
		if snakeMove.ID == snakeID {
			return snakeMove.Move
		}
	}
	return MoveUp
}
