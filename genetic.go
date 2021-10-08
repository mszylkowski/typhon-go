package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const percentageOfMutations float64 = .3 // 0.3
const percentageOfCreation float64 = .2  // 0.2
const percentageOfOffspring float64 = .5  // 0.5

const maxLeaderboardLength  int = 40 // Do not create new snakes if leaderboard is this large.

func GetRandomSnakeConfig() SnakeConfig {
	foodDistanceWeight := -rand.Float64() * 20
	return SnakeConfig{
		FoodDistanceWeight: foodDistanceWeight,
		FoodLengthWeight: rand.Float64() * 10,
		NoFoodPenalization: foodDistanceWeight * (10 + rand.Float64() * 10),
		SquaresControlledWeight: rand.Float64() * 50,
		NoSquaresControlledPenalization: -rand.Float64() * 200,
		LengthDiffWeight: rand.Float64() * 200,
		LengthWeight: rand.Float64() * 200,
		HealthWeight: rand.Float64() * 50,
		SnakesRemainingWeight: - rand.Float64() * 200,
		LengthChangeWeight: rand.Float64() * 200,
	}
}

func MutateSnakeConfig(config SnakeConfig) SnakeConfig {
	mutationWeight := rand.Float64() * 0.5
	config.FoodDistanceWeight *= 1 + (rand.Float64()-0.5) * mutationWeight
	config.FoodLengthWeight *= 1 + (rand.Float64()-0.5) * mutationWeight
	config.HealthWeight *= 1 + (rand.Float64()-0.5) * mutationWeight
	config.LengthDiffWeight *= 1 + (rand.Float64()-0.5) * mutationWeight
	config.LengthWeight *= 1 + (rand.Float64()-0.5) * mutationWeight
	config.NoFoodPenalization *= 1 + (rand.Float64()-0.5) * mutationWeight
	config.NoSquaresControlledPenalization *= 1 + (rand.Float64()-0.5) * mutationWeight
	config.SnakesRemainingWeight *= 1 + (rand.Float64()-0.5) * mutationWeight
	config.SquaresControlledWeight *= 1 + (rand.Float64()-0.5) * mutationWeight
	config.LengthChangeWeight *= 1 + (rand.Float64()-0.5) * mutationWeight
	return config
}

func OffspringSnakeConfig(config1 SnakeConfig, config2 SnakeConfig) SnakeConfig {
	getRandWeight := func (a, b float64) float64 {
		weight := rand.Float64()
		return a * weight + b * (1 - weight)
	}

	foodWeight := rand.Float64()
	return SnakeConfig{
		FoodDistanceWeight: config1.FoodDistanceWeight * foodWeight + config2.FoodDistanceWeight * (1 - foodWeight),
		NoFoodPenalization: config1.NoFoodPenalization * foodWeight + config2.NoFoodPenalization * (1 - foodWeight),
		FoodLengthWeight: getRandWeight(config1.FoodLengthWeight, config2.FoodLengthWeight),
		LengthDiffWeight: getRandWeight(config1.LengthDiffWeight, config2.LengthDiffWeight),
		LengthWeight: getRandWeight(config1.LengthWeight, config2.LengthWeight),
		NoSquaresControlledPenalization: getRandWeight(config1.NoSquaresControlledPenalization, config2.NoSquaresControlledPenalization),
		SquaresControlledWeight: getRandWeight(config1.SquaresControlledWeight, config2.SquaresControlledWeight),
		LengthChangeWeight: getRandWeight(config1.LengthChangeWeight, config2.LengthChangeWeight),
		HealthWeight: getRandWeight(config1.HealthWeight, config2.HealthWeight),
		SnakesRemainingWeight: getRandWeight(config1.SnakesRemainingWeight, config2.SnakesRemainingWeight),
	}
}

func RunTwos() {
	RunWith(func (moveRequest MoveRequest) bool {
		return moveRequest.Board.SnakesAlive() == 2
	}, "passtests/twos")
}

func RunMoreThanTwos() {
	RunWith(func (moveRequest MoveRequest) bool {
		return moveRequest.Board.SnakesAlive() > 2
	}, "passtests/mores")
}

func RunAll() {
	RunWith(func (moveRequest MoveRequest) bool {
		return true
	}, "passtests/all")
}

func RunWith(filter func(MoveRequest)bool, typeName string) {
	rand.Seed(time.Now().UnixNano())
	baseline := StandardConfigFor4
	if strings.Contains(typeName, "twos") {
		baseline = StandardConfigFor2
	}
	fmt.Println("Baseline:", baseline)
	baselineScore := ScoreWith(filter, baseline)
	fmt.Printf("Baseline scores %.1f%%\n", baselineScore * 100)
	allConfigs := readAllConfigs("genetic/" + typeName)

	for {
		newVal := GetRandomSnakeConfig()
		configType := "rnd"
		if len(allConfigs) > 10 {
			newVal, configType = MakeGeneticSnake(allConfigs)
		}
		score := ScoreWith(filter, newVal)
		if score > baselineScore {
			baselineScore = score
			baseline = newVal
			fmt.Printf("\033[92mFound better %s config\033[0m, scores \033[92m%.1f%%\033[0m and is %+v\n", configType, score * 100, newVal)
			saveConfig("genetic/" + typeName, newVal, score)
			allConfigs = make([]SnakeConfig, 0)
		} else if score == baselineScore {
			fmt.Printf("Config %s was equal, scores %.1f%%\n", configType, score*100)
			if configType == "rnd" {
				saveConfig("genetic/" + typeName, newVal, score)
			}
		} else {
			fmt.Printf("Config %s was not better, scores %.1f%% (needs %.1f%%)\n", configType, score*100, baselineScore * 100)
			continue
		}
		allConfigs = append(allConfigs, newVal)
	}
}

func Play() {
	// folder := "genetic/all/00026"
	// table := "genetic/all/leaderboard26top.csv"
	folder := "genetic/twos/00015"
	table := "genetic/twos/leaderboard15top.csv"
	go func() {
		time.Sleep(time.Duration(int(time.Millisecond) * 1))
		for {
			PlayGameWithUnusedSnakes(folder, table)
		}
	}()
	go func() {
		time.Sleep(time.Duration(int(time.Millisecond) * 2))
		for {
			PlayRandomGame(folder, table)
		}
	}()
	go func() {
		time.Sleep(time.Duration(int(time.Millisecond) * 3))
		for {
			PlayRandomGame(folder, table)
		}
	}()
	for {
		PlayRandomGame(folder, table)
		// if len(readGameDataFromCSV(folder, table)) < maxLeaderboardLength {
		// 	PlayGameWithNewSnakes(folder, table)
		// } else {
		// 	PlayGameWithUnusedSnakes(folder, table)
		// }
	}
}

func PlayTop() {
	folder := "genetic/all/00026"
	table := "genetic/all/leaderboard26.csv"
	for i := 0; i < 1; i++ {
		AlphaBetaDepth = map[int]int{4: 2, 3: 4, 2: 6, 1: 8}
		gameData := readGameDataFromCSV(folder, table)
		topSnakes := make([]string, 0, 4)
		for name := range gameData {
			topSnakes = append(topSnakes, name)
		}
		sort.Slice(topSnakes, func(i, j int) bool {
			dataI := gameData[topSnakes[i]]
			dataJ := gameData[topSnakes[j]]
			if dataI.Games < 10 && dataJ.Games >= 10 {
				return false
			} else if dataI.Games >= 10 && dataJ.Games < 10 {
				return true
			}
			return dataJ.PointsPercentage < dataI.PointsPercentage
		})
		topSnakes = topSnakes[0:4]
		// topSnakes = append(topSnakes, "original.json")
		results := PlayGameWith(folder, topSnakes[0:4], true)
		fmt.Println(results)
	}
}

// PlayRandomSnake plays a game with 4 random snakes from the csv.
func PlayRandomGame(folder, table string) {
	rand.Seed(time.Now().UnixNano())
	gameData := readGameDataFromCSV(folder, table)
	allNames := []string{}
	for name := range gameData {
		allNames = append(allNames, name)
	}
	snakeNames := []string{
		allNames[rand.Intn(len(allNames))],
		allNames[rand.Intn(len(allNames))],
		allNames[rand.Intn(len(allNames))],
		allNames[rand.Intn(len(allNames))],
	}
	for i := range snakeNames {
		for j := range snakeNames {
			if i != j && snakeNames[i] == snakeNames[j] {
				return
			}
		}
	}
	snakePositions := PlayGameWith(folder, snakeNames, false)
	fmt.Println(snakePositions)
	UpdateLeaderboard(snakePositions, folder, table)
}

// PlayGameWithUnusedSnakes plays a game with 4 of the lowest used snakes from gamedata.csv
func PlayGameWithUnusedSnakes(folder, table string) {
	rand.Seed(time.Now().UnixNano())
	gameData := readGameDataFromCSV(folder, table)
	orderedSnakesByUnused := make([]string, 0, len(gameData))
	for snakeName := range gameData {
		orderedSnakesByUnused = append(orderedSnakesByUnused, snakeName)
	}
	sort.Slice(orderedSnakesByUnused, func(i, j int) bool {
		totalI := gameData[orderedSnakesByUnused[i]].Games
		totalJ := gameData[orderedSnakesByUnused[j]].Games
		return totalI < totalJ
	})
	snakeNames := []string{
		orderedSnakesByUnused[rand.Intn(2)],
		orderedSnakesByUnused[rand.Intn(2) + 2],
		orderedSnakesByUnused[rand.Intn(2) + 4],
		orderedSnakesByUnused[rand.Intn(2) + 6],
	}
	snakePositions := PlayGameWith(folder, snakeNames, false)
	fmt.Println(snakePositions)
	UpdateLeaderboard(snakePositions, folder, table)
}

func PlayGameWithNewSnakes(folder, table string) {
	rand.Seed(time.Now().UnixNano())
	allConfigs := readAllConfigs(folder)
	snakeConfigs := make([]SnakeConfig, 4)
	configTypes := make([]string, 4)
	for i := range snakeConfigs {
		bestConfig := SnakeConfig{}
		bestConfigScore := 0.0
		bestConfigType := ""
		for j := 0; j < 10; j++ {
			var newVal SnakeConfig
			randChoice := rand.Float64()
			configType := "off"
			if randChoice < percentageOfCreation || len(allConfigs) == 0 {
				newVal = GetRandomSnakeConfig()
				configType = "rnd"
			} else if randChoice < percentageOfCreation + percentageOfMutations {
				configType = "mut"
				newVal = allConfigs[rand.Intn(len(allConfigs))]
				newVal = MutateSnakeConfig(newVal)
			} else {
				newVal1 := allConfigs[rand.Intn(len(allConfigs))]
				newVal2 := allConfigs[rand.Intn(len(allConfigs))]
				newVal = OffspringSnakeConfig(newVal1, newVal2)
			}
			currScore := ScoreWith(func(m MoveRequest) bool {
				return m.Board.SnakesAlive() <= 4
			}, newVal)
			if bestConfigScore < currScore {
				bestConfigScore = currScore
				bestConfig = newVal
				bestConfigType = configType
			}
		}
		configTypes[i] = bestConfigType
		snakeConfigs[i] = bestConfig
	}
	snakePositions := PlayGameWithConfigs(snakeConfigs)
	winner, _ := strconv.Atoi(snakePositions[len(snakePositions) - 1])
	for i := range snakePositions {
		if i != len(snakePositions) - 1 {
			snakePositions[i] = ""
		} else {
			winnerConfig := snakeConfigs[winner]
			snakePositions[i] = saveConfigWithType(folder, winnerConfig, configTypes[winner])
		}
	}
	UpdateLeaderboard(snakePositions, folder, table)
}

func UpdateLeaderboard(snakePositions []string, folder string, table string) {
	gameData := readGameDataFromCSV(folder, table)
	for i, snake := range snakePositions {
		if snake == "" {
			continue
		}
		currData := gameData[snake]
		if i == 0 {
			currData.Lasts++
		} else if i == 1 {
			currData.Thirds++
		} else if i == 2 {
			currData.Seconds++
		} else if i == 3 {
			currData.Firsts++
		}
		currData.Games++
		currData.Points = currData.GetPoints()
		currData.PointsPercentage = currData.Points * 10 / currData.Games
		gameData[snake] = currData
	}
	saveGameDataToCSV(gameData, table)
}

func PlayGameWithConfigs(snakeConfigs []SnakeConfig) []string {
	rand.Seed(time.Now().UnixNano())
	snakeNames := make([]string, len(snakeConfigs))
	for i := range snakeConfigs {
		snakeNames[i] = strconv.Itoa(i)
	}
	board, _ := Ruleset.CreateInitialBoardState(11, 11, snakeNames)
	snakePositions := make([]string, 0, len(snakeConfigs))
	for !board.IsGameOver() {
		moves := make([]SnakeMove, 0, len(snakeConfigs))
		for i, snakeConfig := range snakeConfigs {
			if board.GetSnake(snakeNames[i]).EliminatedCause != NotEliminated {
				snakeLostBefore := false
				for _, id := range snakePositions {
					if id == snakeNames[i] {
						snakeLostBefore = true
						break
					}
				}
				if !snakeLostBefore {
					snakePositions = append(snakePositions, snakeNames[i])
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
	// Add seconds to list
	for i := range snakeConfigs {
		if board.GetSnake(snakeNames[i]).EliminatedCause != NotEliminated {
			snakeLostBefore := false
			for _, id := range snakePositions {
				if id == snakeNames[i] {
					snakeLostBefore = true
					break
				}
			}
			if !snakeLostBefore {
				snakePositions = append(snakePositions, snakeNames[i])
			}
		}
	}
	// Add winners to list
	for _, name := range snakeNames {
		if board.GetSnake(name).EliminatedCause == NotEliminated {
			snakePositions = append(snakePositions, name)
		}
	}
	return snakePositions
}

func PlayGameWith(folder string, snakeNames []string, print bool) []string {
	rand.Seed(time.Now().UnixNano())
	snakeConfigs := []SnakeConfig{
		readConfig(folder, snakeNames[0]),
		readConfig(folder, snakeNames[1]),
		readConfig(folder, snakeNames[2]),
		readConfig(folder, snakeNames[3]),
	}
	board, _ := Ruleset.CreateInitialBoardState(11, 11, snakeNames)
	snakePositions := make([]string, 0, len(snakeConfigs))
	for !board.IsGameOver() {
		if print {
			board.PrintMap(true, snakeNames[0])
		}
		moves := make([]SnakeMove, 0, len(snakeConfigs))
		for i, snakeConfig := range snakeConfigs {
			if board.GetSnake(snakeNames[i]).EliminatedCause != NotEliminated {
				snakeLostBefore := false
				for _, id := range snakePositions {
					if id == snakeNames[i] {
						snakeLostBefore = true
						break
					}
				}
				if !snakeLostBefore {
					snakePositions = append(snakePositions, snakeNames[i])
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
	if print {
		board.PrintMap(true, snakeNames[0])
	}
	// Add seconds to list
	for i := range snakeConfigs {
		if board.GetSnake(snakeNames[i]).EliminatedCause != NotEliminated {
			snakeLostBefore := false
			for _, id := range snakePositions {
				if id == snakeNames[i] {
					snakeLostBefore = true
					break
				}
			}
			if !snakeLostBefore {
				snakePositions = append(snakePositions, snakeNames[i])
			}
		}
	}
	// Add winners to list
	for _, name := range snakeNames {
		if board.GetSnake(name).EliminatedCause == NotEliminated {
			snakePositions = append(snakePositions, name)
		}
	}
	return snakePositions
}

func MakeGeneticSnake(allConfigs []SnakeConfig) (SnakeConfig, string) {
	randChoice := rand.Float64()
	var newVal SnakeConfig
	configType := "off"
	if randChoice < percentageOfCreation || len(allConfigs) == 0 {
		newVal = GetRandomSnakeConfig()
		configType = "rnd"
	} else if randChoice < percentageOfCreation + percentageOfMutations {
		configType = "mut"
		newVal = allConfigs[rand.Intn(len(allConfigs))]
		newVal = MutateSnakeConfig(newVal)
	} else {
		newVal1 := allConfigs[rand.Intn(len(allConfigs))]
		newVal2 := allConfigs[rand.Intn(len(allConfigs))]
		newVal = OffspringSnakeConfig(newVal1, newVal2)
	}
	return newVal, configType
}

func ScoreWith(filter func(MoveRequest)bool, config SnakeConfig) float64 {
	StandardConfigFor4 = config
	StandardConfigFor2 = config
	passedTests := 0
	ranTests := 0

	testNames := make([]string, 0, len(TestResults))
	for fileName := range TestResults {
		testNames = append(testNames, fileName)
	}
	sort.Slice(testNames, func(i, j int) bool {
		return testNames[i] < testNames[j]
	})
	for _, fileName := range testNames {
		moves := TestResults[fileName]
		moveRequest := ReadMoveRequest("requests/" + fileName)
		if filter(moveRequest) {
			ranTests++
			move, _ := AdaptiveAlphaBeta(&moveRequest.Board, moveRequest.You.ID)
			foundMove := false
			for _, m := range moves {
				if m == move {
					foundMove = true
					break
				}
			}
			if foundMove {
				passedTests++
				// fmt.Print("🟢")
			} else {
				// fmt.Print("🔴")
			}
		}
	}
	return float64(passedTests) / float64(ranTests)
}

func saveConfig(folder string, config SnakeConfig, score float64) string {
	fileName := fmt.Sprintf("config_s%.0f_%d.json", score*100, time.Now().Unix()%10000)
	for _, err := os.Stat(folder + "/" + fileName); err == nil; {
		fileName = fmt.Sprintf("config_s%.0f_%d.json", score*100, time.Now().Unix()%10000)
	}
	configString, _ := json.MarshalIndent(config, "", "    ")
	os.WriteFile(folder + "/" + fileName, configString, 0644)
	return fileName
}

func saveConfigWithType(folder string, config SnakeConfig, configType string) string {
	fileName := fmt.Sprintf("config_%s_%d.json", configType, time.Now().Unix()%10000)
	for _, err := os.Stat(folder + "/" + fileName); err == nil; {
		fileName = fmt.Sprintf("config_%s_%d.json", configType, time.Now().Unix()%10000)
	}
	configString, _ := json.MarshalIndent(config, "", "    ")
	os.WriteFile(folder + "/" + fileName, configString, 0644)
	return fileName
}

func readAllConfigs(folder string) []SnakeConfig {
	files, _ := os.ReadDir(folder)
	configs := make([]SnakeConfig, 0, len(files))
	for _, file := range files {
		configs = append(configs, readConfig(folder, file.Name()))
	}
	return configs
}

func readConfig(folder string, fileName string) SnakeConfig {
	byteValue, err := os.ReadFile(folder + "/" + fileName)
	if err != nil {
		fmt.Println(err.Error())
		return SnakeConfig{}
	}
	var config SnakeConfig
	err = json.Unmarshal(byteValue, &config)
	if err != nil {
		return SnakeConfig{}
	}
	return config
}

type GameData struct {
	Firsts 			 int
	Seconds 		 int
	Thirds 			 int
	Lasts 			 int
	Games 			 int
	Points 			 int
	PointsPercentage int
}

func saveGameDataToCSV(gamedata map[string]GameData, table string) {
	colNames := []string{"Name", "Firsts", "Seconds", "Thirds", "Lasts", "Games", "Points", "PointsPercentage"}
	rows := make([][]string, 0, len(gamedata))
	countLargerThan10 := 0
	for name, data := range gamedata {
		rows = append(rows, []string{name, strconv.Itoa(data.Firsts), strconv.Itoa(data.Seconds), strconv.Itoa(data.Thirds), strconv.Itoa(data.Lasts), strconv.Itoa(data.Games), strconv.Itoa(data.GetPoints()), strconv.Itoa(data.PointsPercentage)})
		if data.Games > 10 {
			countLargerThan10++
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		pointsPercentageI, _ := strconv.Atoi(rows[i][7])
		pointsPercentageJ, _ := strconv.Atoi(rows[j][7])
		if pointsPercentageI == pointsPercentageJ {
			pointsI, _ := strconv.Atoi(rows[i][6])
			pointsJ, _ := strconv.Atoi(rows[i][6])
			return pointsI < pointsJ
		}
		return pointsPercentageI > pointsPercentageJ
	})
	if len(rows) >= maxLeaderboardLength - 2 && countLargerThan10 > maxLeaderboardLength - 10 && gamedata[rows[len(rows) - 1][0]].Games > 10 {
		rows = rows[:len(rows) - 1]
	}
	byteValue := new(bytes.Buffer)
    w := csv.NewWriter(byteValue)
	w.Write(colNames)
	w.WriteAll(rows)
	err := os.WriteFile(table, byteValue.Bytes(), 0644)
	if err != nil {
		fmt.Println(err.Error())
	}
}

// ReadGameDataFromCSV reads the games data from the csv, or creates an empty gameData from the jsons on configs/all.
func readGameDataFromCSV(folder, table string) map[string]GameData {
	safeAtoi := func (str string) int {
		val, _ := strconv.Atoi(str)
		return val
	}
	gameData := map[string]GameData{}
	file, err := os.Open(table)
	if err != nil {
		files, _ := os.ReadDir(folder)
		for _, file := range files {
			gameData[file.Name()] = GameData{}
		}
		return gameData
	}
	reader := csv.NewReader(file)
	reader.Read() // Skip header
	records, _ := reader.ReadAll()
	for _, record := range records {
		name := record[0]
		curr := GameData{
			Firsts: safeAtoi(record[1]),
			Seconds: safeAtoi(record[2]),
			Thirds: safeAtoi(record[3]),
			Lasts: safeAtoi(record[4]),
			Games: safeAtoi(record[5]),
			Points: safeAtoi(record[6]),
			PointsPercentage: safeAtoi(record[7]),
		}
		gameData[name] = curr
	}
	return gameData
}

func (gameData *GameData) GetPoints() int {
	return gameData.Firsts * 10 + gameData.Seconds * 5 + gameData.Thirds * 2
}