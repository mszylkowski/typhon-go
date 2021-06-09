package main

import (
	"fmt"
	"sort"
)

var (
	TestResults map[string][]string = map[string][]string{
		"1.json": []string{MoveUp, MoveRight},
		"2.json": []string{MoveDown},
		"3.json": []string{MoveUp, MoveRight},
		"4.json": []string{MoveUp, MoveRight},
		"avoid.json": []string{MoveDown},
		"close.json": []string{MoveUp},
		"close-hard.json": []string{MoveUp},
		"dead.json": []string{MoveLeft},
		"eat.json": []string{MoveRight, MoveDown},
		"eat-2.json": []string{MoveLeft},
		"eat-3.json": []string{MoveDown},
		"eat-4.json": []string{MoveDown},
		"kill.json": []string{MoveDown},
		"roll.json": []string{MoveLeft},
		"space.json": []string{MoveLeft},
	}
	LastEstimates []float64
	LastIterativeEstimates []float64

	// RunIterative runs the test with iterative, otherwise runs fixed depth
	RunIterative = true
)

func TestAll() float64 {
	fmt.Print("Running all tests\n\n")
	passedTests := 0
	allTests := make([]string, len(TestResults))
	i := 0
	for k := range TestResults {
		allTests[i] = k
		i++
	}
	sort.Slice(allTests, func(i, j int) bool {return allTests[i] < allTests[j]})
	for _, k := range allTests {
		if Test(k) {
			passedTests++
		}
	}
	percentage := 100 * float64(passedTests) / float64(len(TestResults))
	fmt.Printf("Results: %d/%d tests passed (%.0f%%)\n", passedTests, len(TestResults), percentage)
	return percentage
}

func Test(fileName string) bool {
	moveRequest := ReadMoveRequest("requests/" + fileName)
	var move string
	var estimate float64
	if RunIterative {
		move, estimate = IterativeAlphaBeta(&moveRequest.Board, moveRequest.You.ID, RegularTimeout)
	} else {
		move, estimate = AdaptiveAlphaBeta(&moveRequest.Board, moveRequest.You.ID)
	}
	// The iterative estimates are the estimates of the last completed iteration.
	estimates := LastEstimates
	if (RunIterative) {
		estimates = LastIterativeEstimates
	}
	foundMove := false
	for _, m := range TestResults[fileName] {
		if m == move {
			foundMove = true
			break
		}
	}
	if !foundMove {
		fmt.Print("\033[91mFAIL\033[0m - ", fileName, " \033[93mExpected {")
		for i, move := range TestResults[fileName] {
			if i == len(TestResults[fileName]) - 1 {
				fmt.Printf("%s: %.2f", move, estimates[MoveIndex[move]])
			} else {
				fmt.Printf("%s: %.2f, ", move, estimates[MoveIndex[move]])
			}
		}
		fmt.Printf("} got {%s: %.2f}\033[0m\n", move, estimate)
		moveRequest.Board.PrintMap(true)
	} else {
		fmt.Println("\033[92mPASS\033[0m -", fileName)
	}
	fmt.Println()
	return foundMove
}