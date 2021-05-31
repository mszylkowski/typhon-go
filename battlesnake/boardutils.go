package battlesnake

import (
	"bytes"
	"fmt"
)

const (
	emojiEmpty = '⚫'
	emojiFood  = '🍎'
	emojiHead  = '🟠'
	emojiBody  = '🟧'
)

// Prints the BoardState, Foods and Snakes. pretty=true uses emojis (nicer), pretty=false uses ascii (faster)
func (state *BoardState) PrintMap(pretty bool) {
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
	o.WriteString(fmt.Sprintf("Food %c: %v\n", rune(chars[1]), state.Food))
	for i, s := range state.Snakes {
		o.WriteString(fmt.Sprintf("%c %v\n", rune(i+chars[2]), s))
		if s.EliminatedCause != NotEliminated {
			continue
		}
		for j, b := range s.Body {
			if j == 0 {
				board[b.X][b.Y] = rune(i + chars[2])
			} else {
				board[b.X][b.Y] = rune(i + chars[3])
			}
		}
	}
	for y := state.Height - 1; y >= 0; y-- {
		for x := int32(0); x < state.Width; x++ {
			o.WriteRune(board[x][y])
		}
		o.WriteString("\n")
	}
	print(o.String())
}

type BoardCollisionMatrix struct {
	Matrix []bool
	Width  int32
	Height int32
}

func (state *BoardState) GetBoardCollisionMatrix() BoardCollisionMatrix {
	matrix := make([]bool, state.Height*state.Width)
	for _, snake := range state.Snakes {
		if snake.EliminatedCause != NotEliminated {
			continue
		}
		for _, bodyPart := range snake.Body {
			matrix[bodyPart.X+bodyPart.Y*state.Width] = true
		}
	}
	return BoardCollisionMatrix{Matrix: matrix, Width: state.Width, Height: state.Height}
}

func (collisionMatrix *BoardCollisionMatrix) IsEmpty(coord Coord) bool {
	if coord.X < 0 || coord.X >= collisionMatrix.Width || coord.Y < 0 || coord.Y >= collisionMatrix.Height {
		return false
	}
	return !collisionMatrix.Matrix[coord.X+coord.Y*collisionMatrix.Width]
}

const (
	VORONOI_EMPTY int32 = 0
	VORONOI_TAIL  int32 = -1
	VORONOI_BODY  int32 = -2
)

type BoardVoronoiMatrix struct {
	Matrix         []int32
	TurnMatrix     []int32
	Width          int32
	Height         int32
	ClosedSetSizes map[string]int32
}

func (state *BoardState) GetBoardVoronoiMatrix() BoardVoronoiMatrix {
	matrix := make([]int32, state.Height*state.Width)
	turnMatrix := make([]int32, state.Height*state.Width) // Turn = DistanceFromHead
	snakes := make([]Snake, 0, len(state.Snakes))         // List of snakes alive

	// Generate walls
	for _, snake := range state.Snakes {
		if snake.EliminatedCause == NotEliminated {
			for _, bodyPart := range snake.Body {
				matrix[bodyPart.X+bodyPart.Y*state.Width] = VORONOI_BODY
			}
			matrix[snake.Body[len(snake.Body)-1].X+snake.Body[len(snake.Body)-1].Y*state.Width] = VORONOI_TAIL
			snakes = append(snakes, snake)
		}
	}

	// Run flood fill, with the head as turn=1
	openSets := make([]map[Coord]bool, len(snakes))
	closedSets := make([]map[Coord]bool, len(snakes)) // List of positions closest to snake
	for i, snake := range snakes {
		// Add head to open sets
		openSets[i] = map[Coord]bool{snake.Body[0]: true}
		closedSets[i] = make(map[Coord]bool)
	}
	// In each turn, expand all the openSets for all snakes
	for currTurn := int32(1); currTurn < 12; currTurn++ {
		sizeOfAllOpenSets := 0 // Used to know when to stop the expansion
		for i := range snakes {
			if len(openSets[i]) == 0 {
				continue
			}
			newOpenSet := make(map[Coord]bool, len(openSets[i])*2)
			for coord := range openSets[i] {
				coordIndex := coord.X + coord.Y*state.Width // Index on matrices
				coordTurn := turnMatrix[coordIndex]
				if coordTurn == 0 || coordTurn == currTurn {
					// Add to reachable by this snake and update turnMatrix with currTurn
					closedSets[i][coord] = true
					turnMatrix[coordIndex] = currTurn
					matrix[coordIndex] = int32(i) + 1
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
						}
					}
				}
			}
			sizeOfAllOpenSets += len(newOpenSet)
			openSets[i] = newOpenSet
		}
		// Uncomment belowto print steps

		// for y := int32(state.Height - 1); y >= 0; y-- {
		// 	for x := int32(0); x < state.Width; x++ {
		// 		fmt.Printf("%3d,", turnMatrix[x+y*state.Width])
		// 	}
		// 	fmt.Printf("  |  ")
		// 	for x := int32(0); x < state.Width; x++ {
		// 		fmt.Printf("%3d,", matrix[x+y*state.Width])
		// 	}
		// 	fmt.Printf("\n")
		// }
		// fmt.Printf("\n")
		if sizeOfAllOpenSets == 0 {
			break
		}
	}
	closedSetSizes := make(map[string]int32, len(snakes))
	for i, snake := range snakes {
		closedSetSizes[snake.ID] = int32(len(closedSets[i]) - 1) // Squares controlled minus head
	}
	return BoardVoronoiMatrix{Matrix: matrix, TurnMatrix: turnMatrix, Width: state.Width, Height: state.Height, ClosedSetSizes: closedSetSizes}
}
