package main

import (
	"bytes"
	"fmt"
	"sort"
)

const (
	emojiEmpty = '⚫'
	emojiFood  = '🍎'
	emojiHead  = '🟠'
	emojiBody  = '🟧'
)

// PrintMap prints the BoardState, Foods and Snakes. pretty=true uses emojis (nicer), pretty=false uses ascii (faster). The snake passed by snakeID is always orange.
func (state *BoardState) PrintMap(pretty bool, snakeID string) {
	chars := []int{'_', 'O', 'A', 'a'}
	if pretty {
		chars = []int{emojiEmpty, emojiFood, emojiHead, emojiBody}
	}
	var o bytes.Buffer
	board := make([][]rune, state.Width)
	for i := range board {
		board[i] = make([]rune, state.Height)
	}
	for y := int32(0); y < state.Height; y++ {
		for x := int32(0); x < state.Width; x++ {
			board[x][y] = rune(chars[0])
		}
	}
	for _, f := range state.Food {
		board[f.X][f.Y] = rune(chars[1])
	}
	// o.WriteString(fmt.Sprintf("Food %c: %v\n", rune(chars[1]), state.Food))
	for i, s := range state.Snakes {
		if s.EliminatedCause != NotEliminated {
			continue
		}
		if state.Snakes[i].ID == snakeID {
			i = 0
		} else {
			i = (i+2) % 3 + 1
		}
		for j, b := range s.Body {
			if j == 0 {
				board[b.X][b.Y] = rune(i + chars[2])
			} else {
				board[b.X][b.Y] = rune(i + chars[3])
			}
		}
	}
	snakeI := 0
	for y := state.Height - 1; y >= 0; y-- {
		for x := int32(0); x < state.Width; x++ {
			o.WriteRune(board[x][y])
		}
		if snakeI >= len(state.Snakes) {
			o.WriteString("\n")
			continue
		}
		colorI := snakeI
		if state.Snakes[colorI].ID == snakeID {
			colorI = 0
		} else {
			colorI = (colorI+2) % 3 + 1
		}
		if state.Snakes[snakeI].EliminatedCause == NotEliminated {
			o.WriteString(fmt.Sprintf(" %c Id:%s Health:%02d Length:%02d\n", rune(colorI+chars[2]), state.Snakes[snakeI].ID, state.Snakes[snakeI].Health, len(state.Snakes[snakeI].Body)))
		} else {
			o.WriteString(fmt.Sprintf(" %c Id:%s Health:00 Length:00\n", rune(colorI+chars[2]), state.Snakes[snakeI].ID))
		}
		snakeI++
	}
	print(o.String())
}

const (
	voronoiEmpty int32 = 0
	voronoiTail  int32 = -1
	voronoiBody  int32 = -2
)

// BoardCollisionMatrix is generated from a BoardState and contains a matrix of where the snake bodies are.
type BoardCollisionMatrix struct {
	Matrix []int32
	Width  int32
	Height int32
}

// GetBoardCollisionMatrix generates the collision matrix for a BoardState.
func (state *BoardState) GetBoardCollisionMatrix() BoardCollisionMatrix {
	matrix := make([]int32, state.Height*state.Width)
	for _, snake := range state.Snakes {
		if snake.EliminatedCause != NotEliminated {
			continue
		}
		tail := snake.Body[len(snake.Body) - 1]
		for _, bodyPart := range snake.Body {
			matrix[bodyPart.X+bodyPart.Y*state.Width] = voronoiBody
		}
		matrix[tail.X+tail.Y*state.Width] = voronoiTail
	}
	return BoardCollisionMatrix{Matrix: matrix, Width: state.Width, Height: state.Height}
}

// IsEmpty checks if a Coord is occupied or not on the collision matrix. If the Coord is outside, returns false.
func (collisionMatrix *BoardCollisionMatrix) IsEmpty(coord Coord) bool {
	if coord.X < 0 || coord.X >= collisionMatrix.Width || coord.Y < 0 || coord.Y >= collisionMatrix.Height {
		return false
	}
	return collisionMatrix.Matrix[coord.X+coord.Y*collisionMatrix.Width] == voronoiEmpty
}

// CanBeEmpty checks if a Coord is occupied with a body part, not a tail (which can move)
func (collisionMatrix *BoardCollisionMatrix) CanBeEmpty(coord Coord) bool {
	if coord.X < 0 || coord.X >= collisionMatrix.Width || coord.Y < 0 || coord.Y >= collisionMatrix.Height {
		return false
	}
	return collisionMatrix.Matrix[coord.X+coord.Y*collisionMatrix.Width] >= voronoiTail
}

// BoardVoronoiMatrix contains the control matrix (who controls what square), turn matrix (how many turns it would take to get to a square), and how many squares are controlled by each snake.
type BoardVoronoiMatrix struct {
	Matrix         []int32
	TurnMatrix     []int32
	TailLengths    map[Coord]int32
	Width          int32
	Height         int32
	ClosedSetSizes map[string]int32
}

type snakeIndex struct {
	Snake Snake
	Index int
}

// GetBoardVoronoiMatrix calculates the control matrix and turn matrix for the BoardState, and can be short-circuited for speed.
func (state *BoardState) GetBoardVoronoiMatrix(snakeID string, depth int) BoardVoronoiMatrix {
	matrix := make([]int32, state.Height*state.Width)
	turnMatrix := make([]int32, state.Height*state.Width) // Turn = DistanceFromHead
	snakesAlive := make([]bool, len(state.Snakes))         // List of snakes alive
	tailLengths := make(map[Coord]int32, len(state.Snakes))

	// Generate walls
	snakes := make([]snakeIndex, len(state.Snakes))
	for i, snake := range state.Snakes {
		if snake.EliminatedCause == NotEliminated {
			for _, bodyPart := range snake.Body {
				matrix[bodyPart.X+bodyPart.Y*state.Width] = voronoiBody
			}
			tail := snake.Body[len(snake.Body)-1]
			matrix[tail.X+tail.Y*state.Width] = voronoiTail
			tailLengths[tail] = int32(len(snake.Body) - 1)
			snakesAlive[i] = true
		}
		snakes[i].Snake = snake
		snakes[i].Index = i
	}
	// Sort snakes by length
	sort.Slice(snakes, func(i, j int) bool {
		if len(snakes[i].Snake.Body) != len(snakes[j].Snake.Body) {
			return len(snakes[i].Snake.Body) > len(snakes[j].Snake.Body)
		}
		if snakes[i].Snake.ID == snakeID || snakes[j].Snake.ID == snakeID {
			return snakes[i].Snake.ID == snakeID
		}
		return snakes[i].Snake.Health > snakes[j].Snake.Health
	})

	// Run flood fill, with the head as turn=1
	openSets := make([]map[Coord]bool, len(snakes))
	closedSets := make([]map[Coord]bool, len(snakes)) // List of positions closest to snake
	closedSetSizes := make(map[string]int32, len(snakes))
	tailReaches := make(map[string]int32, len(state.Snakes))
	for i, snake := range snakes {
		if (snake.Snake.EliminatedCause == NotEliminated) {
			openSets[i] = map[Coord]bool{snake.Snake.Body[0]: true}
			closedSets[i] = make(map[Coord]bool)
		}
	}
	// In each turn, expand all the openSets for all snakes
	for currTurn := int32(1); currTurn <= int32(depth); currTurn++ {
		sizeOfAllOpenSets := 0 // Used to know when to stop the expansion
		for i, snake := range snakes {
			if len(openSets[i]) == 0 {
				continue
			}
			newOpenSet := make(map[Coord]bool, len(openSets[i])*2)
			for coord := range openSets[i] {
				coordIndex := coord.X + coord.Y*state.Width // Index on matrices
				coordTurn := turnMatrix[coordIndex]
				if coordTurn == 0 {
					// Add to reachable by this snake and update turnMatrix with currTurn
					closedSets[i][coord] = true
					turnMatrix[coordIndex] = currTurn
					matrix[coordIndex] = int32(snake.Index) + 1
					// Add neighbors to openList if available
					neighborCoords := make([]Coord, 0, 4)
					if coord.X > 0 {
						neighborCoords = append(neighborCoords, Coord{X: coord.X - 1, Y: coord.Y})
					}
					if coord.X < state.Width-1 {
						neighborCoords = append(neighborCoords, Coord{X: coord.X + 1, Y: coord.Y})
					}
					if coord.Y > 0 {
						neighborCoords = append(neighborCoords, Coord{X: coord.X, Y: coord.Y - 1})
					}
					if coord.Y < state.Height-1 {
						neighborCoords = append(neighborCoords, Coord{X: coord.X, Y: coord.Y + 1})
					}
					for _, newCoord := range neighborCoords {
						newCoordTurn := turnMatrix[newCoord.X+newCoord.Y*state.Width]
						newCoordMatrix := matrix[newCoord.X+newCoord.Y*state.Width]
						// Add to open set if not reached and not body
						if newCoordTurn == 0 && newCoordMatrix == 0 {
							newOpenSet[newCoord] = true
						} else if newCoordMatrix == voronoiTail {
							tailReaches[snakes[i].Snake.ID] += tailLengths[newCoord]
						}
					}
				}
			}
			sizeOfAllOpenSets += len(newOpenSet)
			openSets[i] = newOpenSet
		}
		if sizeOfAllOpenSets == 0 {
			break
		}
	}
	for i, snake := range snakes {
		closedSetSizes[snake.Snake.ID] = int32(len(closedSets[i])-1) + tailReaches[snake.Snake.ID] // Squares controlled minus head, plus the length of the snakes whose tail you reach
	}
	return BoardVoronoiMatrix{Matrix: matrix, TurnMatrix: turnMatrix, Width: state.Width, Height: state.Height, ClosedSetSizes: closedSetSizes}
}

func (state *BoardVoronoiMatrix) PrintMap() {
	for y := int32(state.Height) - 1; y >= 0; y-- {
		for x := int32(0); x < state.Width; x++ {
			fmt.Printf("%3d", state.Matrix[x + y * state.Width])
		}
		fmt.Print("\t\t")
		for x := int32(0); x < state.Width; x++ {
			fmt.Printf("%3d", state.TurnMatrix[x + y * state.Width])
		}
		fmt.Println()
	}
}

func (state *BoardState) GetSnake(ID string) *Snake {
	for _, snake := range state.Snakes {
		if snake.ID == ID {
			return &snake
		}
	}
	return nil
}

func (state *BoardState) SnakesAlive() int {
	alive := 0
	for _, snake := range state.Snakes {
		if snake.EliminatedCause == NotEliminated {
			alive++
		}
	}
	return alive
}