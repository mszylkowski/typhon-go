package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const GenerationSize int = 30

func RunGeneticAlgorithm() {
	RunGeneticGenerations("genetic/all", 25, 4)
}

func RunGeneticTwosAlgorithm() {
	RunGeneticGenerations("genetic/twos", 15, 2)
}

func RunGeneticGenerations(folder string, startingGeneration int, maxSnakesPerGame int) {
	AlphaBetaDepth = map[int]int{4: 2, 3: 4, 2: 6, 1: 7}
	for startingGeneration < 100 {
		rand.Seed(time.Now().UnixNano())
		RunGeneration(folder, startingGeneration, maxSnakesPerGame)
		startingGeneration++
	}
}

// RunGeneration runs the generation passed in.
// The steps (for 4-snake games) are:
//   - Generate <GenerationSize> new snakes by:
//     - Keeping the top 20 configs from the previous generation.
//     - Creating 4 groups of 5 new genetic snakes each form the top 20.
//     - Keeping the highest scoring snake from each group and battling the 4 snakes.
//     - Add the winner to the new generation.
//   - Battle all the snakes from the previous generation, removing the losers until only 10 snakes are left, then add them to the new generation.
// For 2-snake games, the group phase is created with 2 groups of 10 snakes instead.
func RunGeneration(folder string, generation int, maxSnakesPerGame int) {
	currentDir := fmt.Sprintf("%s/%05d", folder, generation)
	fmt.Println("Creating generation", currentDir)
	previousSnakes := ReadSnakeConfigs(fmt.Sprintf("%s/%05d", folder, generation-1))
	fmt.Println("Found", len(previousSnakes), "snakes from last generation")
	allConfigs := make([]SnakeConfig, 0, len(previousSnakes))
	for _, config := range previousSnakes {
		allConfigs = append(allConfigs, config)
	}
	fmt.Println("Calculating best configs from prev generation")
	bestConfigs := FilterBestConfigs(allConfigs, GenerationSize * 2 / 3, maxSnakesPerGame)
	c := make(chan SnakeConfig)
	runThread := func (num int, snakeConfigs []SnakeConfig) {
		for i := 0; i < num; i++ {
			newSnake := CreateGeneticSnakeWithBattle(snakeConfigs, maxSnakesPerGame)
			c <- newSnake
		}
	}
	fmt.Println("Creating new snakes")
	go runThread(GenerationSize / 3, bestConfigs)
	go runThread(GenerationSize / 3, bestConfigs)
	go runThread(GenerationSize / 3, bestConfigs)
	newSnakes := make([]SnakeConfig, 0, GenerationSize)
	for i := 0; i < GenerationSize; i++ {
		newSnake := <- c
		newSnakes = append(newSnakes, newSnake)
		fmt.Printf("Created new snake %02d/%02d\n", len(newSnakes), GenerationSize)
	}
	newSnakes = FilterBestConfigs(newSnakes, GenerationSize / 3, maxSnakesPerGame)
	fmt.Println("Saving snakes")
	os.RemoveAll(currentDir)
	os.MkdirAll(currentDir, os.ModePerm)
	for i, newSnake := range newSnakes {
		fileName := fmt.Sprintf("%s/%05d/config_%02d_%s.json", folder, generation, i, "new")
		configString, _ := json.MarshalIndent(newSnake, "", "    ")
		os.WriteFile(fileName, configString, 0644)
	}
	fmt.Println("Keep top 10 snakes from previous round")
	bestestConfigs := FilterBestConfigs(bestConfigs, GenerationSize / 3, maxSnakesPerGame)
	for i := 0; i < len(bestestConfigs); i++ {
		config := bestestConfigs[i]
		fileName := fmt.Sprintf("%s/%05d/config_%02d_%s.json", folder, generation, i + GenerationSize / 3, "old")
		configString, _ := json.MarshalIndent(config, "", "    ")
		os.WriteFile(fileName, configString, 0644)
	}
	PlayDemoGame(newSnakes[:maxSnakesPerGame])
}

func ReadSnakeConfigs(folder string) map[string]SnakeConfig {
	snakeFiles, _ := os.ReadDir(folder)
	snakeConfigs := make(map[string]SnakeConfig, len(snakeFiles))
	for _, snakeFile := range snakeFiles {
		snakeConfigs[snakeFile.Name()] = readConfig(folder, snakeFile.Name())
	}
	return snakeConfigs
}

func CreateGeneticSnakeWithBattle(allConfigs []SnakeConfig, maxSnakesPerGame int) SnakeConfig {
	rand.Seed(time.Now().UnixNano())
	snakeConfigs := make([]SnakeConfig, maxSnakesPerGame)
	configTypes := make([]string, maxSnakesPerGame)
	for i := range snakeConfigs {
		bestConfig := SnakeConfig{}
		bestConfigScore := 0.0
		bestConfigType := ""
		for j := 0; j < 12 / maxSnakesPerGame; j++ {
			snake, configType := MakeGeneticSnake(allConfigs)
			currScore := ScoreWith(func(m MoveRequest) bool {
				return m.Board.SnakesAlive() <= 4
			}, snake)
			if bestConfigScore < currScore {
				bestConfigScore = currScore
				bestConfig = snake
				bestConfigType = configType
			}
		}
		configTypes[i] = bestConfigType
		snakeConfigs[i] = bestConfig
	}
	snakePositions := PlayGameWithConfigs(snakeConfigs)
	winner, _ := strconv.Atoi(snakePositions[len(snakePositions) - 1])
	return snakeConfigs[winner]
}

// FilterBestConfigs filters the configs by removing <maxSnakesPerGame / 2> losing snakes per turn.
func FilterBestConfigs(allConfigs []SnakeConfig, bestConfigsTarget int, maxSnakesPerGame int) []SnakeConfig {
	for len(allConfigs) > bestConfigsTarget {
		snakeIndices := []int{
			rand.Intn(len(allConfigs)),
			rand.Intn(len(allConfigs)),
			rand.Intn(len(allConfigs)),
			rand.Intn(len(allConfigs)),
		}
		repeated := false
		for i, a := range snakeIndices {
			for j, b := range snakeIndices {
				if i != j && a == b {
					repeated = true
				}
			}
		}
		if repeated {
			continue
		}
		worstSnakes := GetWorstSnakeConfigs([]SnakeConfig{
			allConfigs[snakeIndices[0]],
			allConfigs[snakeIndices[1]],
			allConfigs[snakeIndices[2]],
			allConfigs[snakeIndices[3]],
		}[:maxSnakesPerGame], maxSnakesPerGame / 2)
		worstSnakeIndices := make([]int, len(worstSnakes))
		for i, val := range worstSnakes {
			worstSnakeIndices[i] = snakeIndices[val]
		}
		for i, val := range worstSnakeIndices {
			allConfigs[val] = allConfigs[i]
		}
		allConfigs = allConfigs[maxSnakesPerGame/2:]
		fmt.Printf("Best configs filtered to %02d/%02d\n", len(allConfigs), bestConfigsTarget)
	}
	return allConfigs
}

// GetWorstSnakeConfigs returns the worst <selectNumber> snakes, in order from low to high.
func GetWorstSnakeConfigs(snakeConfigs []SnakeConfig, selectNumber int) []int {
	rand.Seed(time.Now().UnixNano())
	snakeNames := make([]string, len(snakeConfigs))
	for i := range snakeConfigs {
		snakeNames[i] = strconv.Itoa(i)
	}
	board, _ := Ruleset.CreateInitialBoardState(11, 11, snakeNames)
	eliminatedSnakes := make([]int, 0, selectNumber)
	for {
		// board.PrintMap(true, snakeNames[0])
		moves := make([]SnakeMove, 0, len(snakeConfigs))
		for i, snakeConfig := range snakeConfigs {
			if board.GetSnake(snakeNames[i]).EliminatedCause != NotEliminated {
				alreadyLost := false
				for _, s := range eliminatedSnakes {
					alreadyLost = alreadyLost && s == i
				}
				if !alreadyLost {
					eliminatedSnakes = append(eliminatedSnakes, i)
					if len(eliminatedSnakes) >= selectNumber {
						sort.Slice(eliminatedSnakes, func(i, j int) bool {
							return eliminatedSnakes[i] < eliminatedSnakes[j]
						})
						return eliminatedSnakes
					}
				}
			} else {
				StandardConfigFor2 = snakeConfig
				StandardConfigFor4 = snakeConfig
				move, _ := AdaptiveAlphaBeta(board, snakeNames[i])
				moves = append(moves, SnakeMove{ID: snakeNames[i], Move: move})
			}
		}
		newBoard, err := Ruleset.PlayBoardState(board, moves)
		if err != nil {
			fmt.Println(err.Error())
		}
		board = newBoard
	}
}

func PlayDemoGame(snakeConfigs []SnakeConfig) {
	rand.Seed(time.Now().UnixNano())
	snakeNames := make([]string, len(snakeConfigs))
	for i := range snakeConfigs {
		snakeNames[i] = strconv.Itoa(i)
	}
	board, _ := Ruleset.CreateInitialBoardState(11, 11, snakeNames)
	for !board.IsGameOver() {
		moves := make([]SnakeMove, 0, len(snakeConfigs))
		board.PrintMap(true, snakeNames[0])
		fmt.Println()
		for i, snakeConfig := range snakeConfigs {
			if board.GetSnake(snakeNames[i]).EliminatedCause == NotEliminated {
				StandardConfigFor2 = snakeConfig
				StandardConfigFor4 = snakeConfig
				move := IterativeAlphaBeta(board, snakeNames[i], time.Millisecond * 250)
				moves = append(moves, SnakeMove{ID: snakeNames[i], Move: move.Move})
			}
		}
		newBoard, err := Ruleset.PlayBoardState(board, moves)
		if err != nil {
			fmt.Println(err.Error())
		}
		board = newBoard
	}
	board.PrintMap(true, snakeNames[0])
}

func PlayDemoGameFromLastGeneration(folder string, maxSnakesPerGame int) {
	rand.Seed(time.Now().UnixNano())
	allGenerations, _ := os.ReadDir(folder);
	lastFullGeneration := allGenerations[len(allGenerations) - 1].Name()
	lastFullGenerationSnakes, _ := os.ReadDir(folder + "/" + lastFullGeneration)
	if len(lastFullGenerationSnakes) < 10 {
		lastFullGeneration = allGenerations[len(allGenerations) - 2].Name()
		lastFullGenerationSnakes, _ = os.ReadDir(folder + "/" + lastFullGeneration)
	}
	oldSnakes := make([]string, 0, 10)
	for _, snake := range lastFullGenerationSnakes {
		if strings.Contains(snake.Name(), "old") {
			oldSnakes = append(oldSnakes, snake.Name())
		}
	}
	if len(oldSnakes) < maxSnakesPerGame {
		for _, snake := range lastFullGenerationSnakes {
			oldSnakes = append(oldSnakes, snake.Name())
		}
	}
	rand.Shuffle(len(oldSnakes), func(i, j int) {
		temp := oldSnakes[i]
		oldSnakes[i] = oldSnakes[j]
		oldSnakes[j] = temp
	})
	snakeConfigs := []SnakeConfig{
		readConfig(folder + "/" + lastFullGeneration, oldSnakes[0]),
		readConfig(folder + "/" + lastFullGeneration, oldSnakes[1]),
		readConfig(folder + "/" + lastFullGeneration, oldSnakes[2]),
		readConfig(folder + "/" + lastFullGeneration, oldSnakes[3]),
	}[:maxSnakesPerGame]
	PlayDemoGame(snakeConfigs)
}