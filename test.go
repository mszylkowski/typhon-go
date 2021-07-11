package main

import (
	"fmt"
	"sort"
	"time"
)

var (
	TestResults map[string][]string = map[string][]string{
		"1.json": []string{MoveUp, MoveRight}, // Basic test for 1 snake
		"2.json": []string{MoveDown}, // Basic test for 2 snakes
		"3.json": []string{MoveUp, MoveRight}, // Basic test for 3 snakes
		"4-1.json": []string{MoveUp, MoveRight}, // Basic test for 4 snakes
		"4-2.json": []string{MoveRight}, // Basic test for 4 snakes
		"4-3.json": []string{MoveLeft, MoveRight}, // Don't crash
		"4-4.json": []string{MoveUp, MoveDown}, // Don't crash
		"6-1.json": []string{MoveUp, MoveDown}, // Play sth
		"6-2.json": []string{MoveLeft, MoveUp}, // Play sth
		"avoid-1.json": []string{MoveDown},
		"avoid-2.json": []string{MoveDown, MoveUp},
		"close.json": []string{MoveUp},
		"close-hard.json": []string{MoveUp},
		"dead.json": []string{MoveLeft}, // Snake will die, try to survive as much as possible.
		"eat-1.json": []string{MoveRight, MoveDown},
		"eat-2.json": []string{MoveDown}, // With 4 snakes, we should eat instead of gaining space so early.
		"eat-3.json": []string{MoveDown}, // With 2 snakes, we should eat instead of gaining space when already space is good.
		"eat-4.json": []string{MoveUp}, // With 2 snakes, we should eat as it doesn't change our other metrics.
		"eat-5.json": []string{MoveDown}, // With 3 snakes, we should eat as it doesn't change our other metrics.
		"eat-6.json": []string{MoveRight}, // With 3 snakes, we should eat as it doesn't change our other metrics.
		"eat-7.json": []string{MoveRight}, // With 2 snakes, we should eat as it doesn't change our other metrics.
		"eat-8.json": []string{MoveLeft, MoveUp}, // With 2 snakes, we should eat as it doesn't change our other metrics.
		"kill-1.json": []string{MoveDown}, // Moving down will kill other snake, winning.
		"kill-2.json": []string{MoveUp}, // Moving down will kill other snake, winning.
		"kill-3.json": []string{MoveRight}, // Moving down will kill other snake, winning.
		"roll.json": []string{MoveLeft}, // Moving left will walk into tail that will move.
		"space-1.json": []string{MoveLeft},
		"space-2.json": []string{MoveLeft}, // Moving right guarantees death, moving left has much more space.
		"space-3.json": []string{MoveLeft}, // Moving left is the only way to have enough space remaining.
		"space-4.json": []string{MoveDown}, // Moving down is the only way to have enough space remaining.
		"space-5.json": []string{MoveLeft}, // Moving left is the only way to have space.
		"space-6.json": []string{MoveLeft}, // Moving left is the only way to have space.
		"space-7.json": []string{MoveLeft, MoveUp}, // Moving left or up is the only way to have space.
		"space-8.json": []string{MoveLeft}, // Moving left is the only way to have space.
		"space-9.json": []string{MoveLeft}, // Moving left is the only way to have space.
		"space-a.json": []string{MoveLeft}, // Moving left is the only way to have space.
		"space-b.json": []string{MoveRight}, // Moving right is the only way to have space.
		"space-c.json": []string{MoveDown}, // Moving down is the only way to have space.
		"space-d.json": []string{MoveDown}, // Moving down is the only way to have space.
		"space-e.json": []string{MoveLeft}, // Moving left is the only way to have space.
		"space-f.json": []string{MoveRight}, // Moving down is the only way to have space.
		"space-g.json": []string{MoveLeft}, // Moving left is the only way to have space.
		"space-h.json": []string{MoveRight}, // Moving right is the only way to have space.
		"space-i.json": []string{MoveDown, MoveLeft}, // Moving down or left is the only way to have space.
		"space-j.json": []string{MoveLeft}, // Moving right is the only way to have space.
		"space-k.json": []string{MoveRight}, // Moving right is the only way to have space.
		"untie.json": []string{MoveUp, MoveDown}, // Early on, try not to die with a tie even if it's a bit disadvantage.
	}
	LastEstimates []float64 = []float64{0, 0, 0, 0}
	LastIterativeEstimates []float64 = []float64{0, 0, 0, 0}

	// RunIterative runs the test with iterative, otherwise runs fixed depth
	RunIterative = true
)

func TestAll() float64 {
	fmt.Println("Using config for 4:", StandardConfigFor4)
	fmt.Println("Using config for 2:", StandardConfigFor2)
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
	startTime := time.Now()
	if RunIterative {
		bestMove := IterativeAlphaBeta(&moveRequest.Board, moveRequest.You.ID, RegularTimeout)
		move, estimate = bestMove.Move, bestMove.Estimate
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
		fmt.Printf("} got {%s: %.2f}\033[0m in %v\n", move, estimate, time.Since(startTime))
		moveRequest.Board.PrintMap(true, moveRequest.You.ID)
	} else {
		fmt.Println("\033[92mPASS\033[0m -", fileName, "in", time.Since(startTime), "returned", move)
	}
	fmt.Println()
	return foundMove
}