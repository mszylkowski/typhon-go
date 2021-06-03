package main

import "errors"

// API structs

// Battlesnake represents the battlesnake metadata.
type Battlesnake struct {
	URL       string
	Name      string
	ID        string
	API       string
	LastMove  string
	Squad     string
	Character rune
}

// Coord represents a point in the board, with X and Y values.
type Coord struct {
	X int32 `json:"x"`
	Y int32 `json:"y"`
}

// SnakeResponse represents a snake in a /move request.
type SnakeResponse struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Health  int32   `json:"health"`
	Body    []Coord `json:"body"`
	Latency int32   `json:"latency"`
	Head    Coord   `json:"head"`
	Length  int32   `json:"length"`
	Shout   string  `json:"shout"`
	Squad   string  `json:"squad"`
}

// BoardResponse represents the board in a /move request.
type BoardResponse struct {
	Height  int32           `json:"height"`
	Width   int32           `json:"width"`
	Food    []Coord         `json:"food"`
	Hazards []Coord         `json:"hazards"`
	Snakes  []SnakeResponse `json:"snakes"`
}

// GameResponse represents the game in a /move request.
type GameResponse struct {
	ID      string `json:"id"`
	Timeout int32  `json:"timeout"`
}

// ResponsePayload represents the entire /move request.
type ResponsePayload struct {
	Game  GameResponse  `json:"game"`
	Turn  int32         `json:"turn"`
	Board BoardResponse `json:"board"`
	You   SnakeResponse `json:"you"`
}

// MoveRequest is like ResponsePayload but with BoardState and Snake that can be used.
type MoveRequest struct {
	Game  GameResponse `json:"game"`
	Turn  int32        `json:"turn"`
	Board BoardState   `json:"board"`
	You   Snake        `json:"you"`
}

// PlayerResponse is the response to /move
type PlayerResponse struct {
	Move  string `json:"move"`
	Shout string `json:"shout"`
}

// PingResponse is the response to the / request that specifies the snake metadata.
type PingResponse struct {
	APIVersion string `json:"apiversion"`
	Author     string `json:"author"`
	Color      string `json:"color"`
	Head       string `json:"head"`
	Tail       string `json:"tail"`
	Version    string `json:"version"`
}

// Board State constants
const (
	MoveUp    = "up"
	MoveDown  = "down"
	MoveRight = "right"
	MoveLeft  = "left"

	BoardSizeSmall  = 7
	BoardSizeMedium = 11
	BoardSizeLarge  = 19

	SnakeMaxHealth = 100
	SnakeStartSize = 3

	NotEliminated                   = ""
	EliminatedByCollision           = "snake-collision"
	EliminatedBySelfCollision       = "snake-self-collision"
	EliminatedByOutOfHealth         = "out-of-health"
	EliminatedByHeadToHeadCollision = "head-collision"
	EliminatedByOutOfBounds         = "wall-collision"
)

// Possible errors thrown by CreateNextBoardState.
var (
	ErrorTooManySnakes   = errors.New("too many snakes for fixed start positions")
	ErrorNoRoomForSnake  = errors.New("not enough space to place snake")
	ErrorNoRoomForFood   = errors.New("not enough space to place food")
	ErrorNoMoveFound     = errors.New("move not provided for snake")
	ErrorZeroLengthSnake = errors.New("snake is length zero")
)

// BoardState represents the board at a given time.
type BoardState struct {
	Height int32
	Width  int32
	Food   []Coord
	Snakes []Snake
}

// Snake represents a snake at a given time.
type Snake struct {
	ID              string
	Body            []Coord
	Health          int32
	EliminatedCause string
	EliminatedBy    string
}

// SnakeMove determines a move for a snake.
type SnakeMove struct {
	ID   string
	Move string
}
