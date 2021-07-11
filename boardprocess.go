package main

import (
	"math"
	"sort"
)

var(
	DeadEstimate float64 = -100000
)

// SnakeConfig stores the weights for the estimate.
type SnakeConfig struct {
	FoodDistanceWeight      float64
	FoodLengthWeight        float64
	NoFoodPenalization      float64
	SquaresControlledWeight float64
	NoSquaresControlledPenalization float64
	LengthDiffWeight        float64
	LengthWeight            float64
	HealthWeight            float64
	SnakesRemainingWeight   float64
	LengthChangeWeight		float64
}


// var StandardConfigFor4 SnakeConfig = readConfig("genetic-old/third-run/mores", "config_s86_2787.json")
// var StandardConfigFor4 SnakeConfig = readConfig("genetic/all/00007", "config_14_old.json")
var StandardConfigFor4 SnakeConfig = readConfig("genetic/all/00026", "config_mut_4643.json")
// var StandardConfigFor2 SnakeConfig = readConfig("genetic-old/third-run/twos", "config_s96_2483.json")
// var StandardConfigFor2 SnakeConfig = readConfig("genetic/twos/00004", "config_14_old.json")
var StandardConfigFor2 SnakeConfig = readConfig("genetic/twos/00015", "config_off_9643.json")

// var StandardConfigFor4 = SnakeConfig{
// 	FoodDistanceWeight:      -8,
// 	FoodLengthWeight:        0,
// 	NoFoodPenalization:      -80,
// 	SquaresControlledWeight: 1,
// 	NoSquaresControlledPenalization: -1,
// 	LengthDiffWeight:        0,
// 	LengthWeight:            100,
// 	HealthWeight:            -1,
// 	SnakesRemainingWeight:   0,
// }

// var StandardConfigFor4 = SnakeConfig{
//     FoodDistanceWeight: -1.9683846587370617,
//     FoodLengthWeight: 0.749374528909337,
//     NoFoodPenalization: -31.40462836790604,
//     SquaresControlledWeight: 5.040779489397178,
//     NoSquaresControlledPenalization: -39.07615865797842,
//     LengthDiffWeight: 45.310780575880486,
//     LengthWeight: 186.8620704900354,
//     HealthWeight: 11.201232678104814,
//     SnakesRemainingWeight: -22.49189854175159,
//     LengthChangeWeight: 123.46633999762861,
// }

// var StandardConfigFor2 = SnakeConfig{
// 	FoodDistanceWeight:      -8,
// 	FoodLengthWeight:        0,
// 	NoFoodPenalization:      -80,
// 	SquaresControlledWeight: 1,
// 	NoSquaresControlledPenalization: -1,
// 	LengthDiffWeight:        100,
// 	LengthWeight:            0,
// 	HealthWeight:            -1,
// 	SnakesRemainingWeight:   0,
// }

// var StandardConfigFor2 = SnakeConfig{
//     FoodDistanceWeight: -3.938500461118876,
//     FoodLengthWeight: 0.6772869601284204,
//     NoFoodPenalization: -55.44936995056264,
//     SquaresControlledWeight: 15.630026310454445,
//     NoSquaresControlledPenalization: -169.7546240853725,
//     LengthDiffWeight: 148.90822011893965,
//     LengthWeight: 100.85859682168932,
//     HealthWeight: 41.69519613113013,
//     SnakesRemainingWeight: -149.6908145097515,
//     LengthChangeWeight: 10.987722351017595,
// }

// var StandardConfigFor2 = SnakeConfig{
//     FoodDistanceWeight: -3.7019844525663292,
//     FoodLengthWeight: 0.3132307200285847,
//     NoFoodPenalization: -42.07202907925903,
//     SquaresControlledWeight: 0.9930838069249927,
//     NoSquaresControlledPenalization: -3.122139466891861,
//     LengthDiffWeight: 57.10509152076318,
//     LengthWeight: 184.5694865746058,
//     HealthWeight: 22.84204506538542,
//     SnakesRemainingWeight: -18.68763360443705,
//     LengthChangeWeight: 161.83042309499882,
// }

// HeuristicData contains the heuristics for a snake with respects to the BoardState.
type HeuristicData struct {
	DistToFoods       []CoordDistance
	SquaresControlled int32
	Health            int32
	Length            int32
	DistToCenter 	  int32
	EscapeSquares	  int32
}

// CoordDistance is a pair of a coordinate and distance (could be Manhattan distance or pathfinding).
type CoordDistance struct {
	Coord Coord
	Dist  int32
}

// BoardChild contains the new BoardState and SnakeMoves for a child.
type BoardChild struct {
	Moves []SnakeMove
}

// GetHeuristics calculates the heuristics for a BoardState and returns the scores for all snakes.
func GetHeuristics(state *BoardState, snakeID string) map[string]HeuristicData {
	heuristics := make(map[string]HeuristicData, len(state.Snakes))
	boardVoronoi := state.GetBoardVoronoiMatrix(snakeID, int(math.Min(float64(len(state.GetSnake(snakeID).Body)), 15)))
	for _, snake := range state.Snakes {
		heuristic := HeuristicData{Health: snake.Health, Length: int32(len(snake.Body))}
		if snake.EliminatedCause != NotEliminated {
			heuristic.Health = -1
		} else {
			heuristic.SquaresControlled = boardVoronoi.ClosedSetSizes[snake.ID]
			// heuristic.DistToCenter = int32(math.Abs(float64(snake.Body[0].X - (state.Width-1) / 2)) + math.Abs(float64(snake.Body[0].Y - (state.Height-1) / 2))) 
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
		return -DeadEstimate
	}
	if state.SnakesAlive() == 2 {
		for _, snake := range state.Snakes {
			if snake.ID != snakeID {
				return EstimateForTwoSnakes(state, snakeID, snake.ID)
			}
		}
	}
	heuristics := GetHeuristics(state, snakeID)
	largestSnakeSize := 0
	canDieSnakes := 0
	for _, snake := range state.Snakes {
		if snake.EliminatedCause == NotEliminated && snake.ID != snakeID && largestSnakeSize < len(snake.Body) {
			largestSnakeSize = len(snake.Body)
		}
		if snake.EliminatedCause == NotEliminated && heuristics[snake.ID].SquaresControlled < heuristics[snake.ID].Length {
			canDieSnakes++
		}
	}
	snakeHeuristic := heuristics[snakeID]
	// Calculate distance to closest food.
	foodDist := StandardConfigFor4.NoFoodPenalization
	if len(snakeHeuristic.DistToFoods) > 0 {
		foodDist = float64(snakeHeuristic.DistToFoods[0].Dist) * StandardConfigFor4.FoodDistanceWeight
	}
	// Check if there's enough space for us.
	if snakeHeuristic.SquaresControlled < snakeHeuristic.Length {
		return float64(snakeHeuristic.Length - snakeHeuristic.SquaresControlled) * StandardConfigFor4.NoSquaresControlledPenalization + DeadEstimate * 0.1
	}

	squaresControlledEstimate := float64(snakeHeuristic.SquaresControlled) * StandardConfigFor4.SquaresControlledWeight
	lengthDiffEstimate := float64(int(snakeHeuristic.Length) - largestSnakeSize) * StandardConfigFor4.LengthDiffWeight
	healthEstimate := float64(snakeHeuristic.Length) * StandardConfigFor4.LengthWeight - healthLogFunc(snakeHeuristic.Health) * math.Abs(StandardConfigFor4.HealthWeight)
	foodEstimate := foodDist + float64(len(snakeHeuristic.DistToFoods)) * StandardConfigFor4.FoodLengthWeight
	snakesRemainingEstimate := float64(state.SnakesAlive() - canDieSnakes) * StandardConfigFor4.SnakesRemainingWeight
	return squaresControlledEstimate + healthEstimate + lengthDiffEstimate + foodEstimate + snakesRemainingEstimate
}

func healthLogFunc(health int32) float64 {
	if health == 1 {
		return DeadEstimate
	}
	return 100.0 / (0.5 * math.Log10(float64(health))) - 100
}

func EstimateForTwoSnakes(state *BoardState, ourID string, theirID string) float64 {
	heuristics := GetHeuristics(state, ourID)
	ourHeuristic := heuristics[ourID]
	theirHeuristic := heuristics[theirID]
	theirEstimate := 0.0
	// Calculate distance to closest food.
	ourFoodDist, theirFoodDist := StandardConfigFor2.NoFoodPenalization, StandardConfigFor2.NoFoodPenalization
	if len(ourHeuristic.DistToFoods) > 0 {
		ourFoodDist = float64(ourHeuristic.DistToFoods[0].Dist) * StandardConfigFor2.FoodDistanceWeight
	}
	if len(theirHeuristic.DistToFoods) > 0 {
		theirFoodDist = float64(theirHeuristic.DistToFoods[0].Dist) * StandardConfigFor2.FoodDistanceWeight
	}
	theirEstimate += theirFoodDist
	theirHead := state.GetSnake(theirID).Body[0]
	// Check if we can force them to the borders
	if theirHead.X == 0 || theirHead.X == state.Width - 1 || theirHead.Y == 0 || theirHead.Y == state.Height - 1 {
		theirEstimate -= 100
	}

	// Check if there's enough space for us.
	if ourHeuristic.SquaresControlled < ourHeuristic.Length {
		return float64(ourHeuristic.Length - ourHeuristic.SquaresControlled) * StandardConfigFor2.NoSquaresControlledPenalization + DeadEstimate * 0.1
	} else if theirHeuristic.SquaresControlled < theirHeuristic.Length {
		theirEstimate += float64(theirHeuristic.Length - theirHeuristic.SquaresControlled) * StandardConfigFor2.NoSquaresControlledPenalization
	} else {
		theirEstimate += float64(theirHeuristic.SquaresControlled) * StandardConfigFor2.SquaresControlledWeight
	}
	squaresControlledEstimate := float64(ourHeuristic.SquaresControlled) * StandardConfigFor2.SquaresControlledWeight
	lengthDiffEstimate := float64(ourHeuristic.Length - theirHeuristic.Length) * StandardConfigFor2.LengthDiffWeight
	healthEstimate := float64(ourHeuristic.Length) * StandardConfigFor2.LengthWeight - healthLogFunc(ourHeuristic.Health) * math.Abs(StandardConfigFor2.HealthWeight)
	foodEstimate := float64(ourFoodDist - theirFoodDist) + float64(len(ourHeuristic.DistToFoods) - len(theirHeuristic.DistToFoods)) * StandardConfigFor2.FoodLengthWeight
	snakesRemainingEstimate := 2 * StandardConfigFor2.SnakesRemainingWeight
	sumOfHeuristics := squaresControlledEstimate + healthEstimate + lengthDiffEstimate + foodEstimate + snakesRemainingEstimate - theirEstimate
	return sumOfHeuristics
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
