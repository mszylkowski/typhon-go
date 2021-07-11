package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"time"
)

var printPretty = false

func config(w http.ResponseWriter, r *http.Request) {
	fmt.Println("\nGET /")
	w.Header().Add("Content-Type", "application/json")

	json.NewEncoder(w).Encode(PingResponse{
		APIVersion: "1",
		Author:     "typhon",
		Color:      "#2ba5f4",
		// Color:      "#fafafa",
		// Color:      "#f5e608",
		Head:       "bendr",
		Tail:       "freckled"},
	)
}

func start(w http.ResponseWriter, r *http.Request) {
	moveRequest, err := GenerateMoveRequest(r.Body)
	if err == nil {
		fmt.Printf("\nGET /start https://play.battlesnake.com/g/%s\n", moveRequest.Game.ID)
	} else {
		println("\nGET /start %s", err.Error())
	}
	fmt.Fprint(w, "ok")
}

func move(w http.ResponseWriter, r *http.Request) {
	println("\nPOST /move")
	w.Header().Add("Content-Type", "application/json")
	move := MoveUp
	shout := "There was some error..."
	moveRequest, err := GenerateMoveRequest(r.Body)
	// if printPretty {
	// 	byteValue, _ := json.Marshal(moveRequest)
	// 	fmt.Printf("JSON: %s\n", byteValue)
	// }
	startTime := time.Now()
	if printPretty {
		moveRequest.Board.PrintMap(true, moveRequest.You.ID)
	}
	if err == nil {
		snakeID := moveRequest.You.ID
		bestMove := IterativeAlphaBeta(&moveRequest.Board, snakeID, RegularTimeout)
		shout = "I like this game!"
		if bestMove.Estimate < 0 {
			shout = "I don't like this game..."
		} else if bestMove.Estimate == 0 {
			shout = "Idk whats going on..."
		}
		move = bestMove.Move
		fmt.Printf("%s {Move: %s, Shout: %s, Confidence: %.0f} in %s (Depth: %d)\n", moveRequest.You.ID, move, shout, bestMove.Estimate, time.Since(startTime), bestMove.Depth)
	} else {
		fmt.Printf("Error: %s", err.Error())
	}
	json.NewEncoder(w).Encode(PlayerResponse{
		Move:  move,
		Shout: shout},
	)
}

// GenerateMoveRequest creates a MoveRequest object from a reader (eg: file, network request, etc).
func GenerateMoveRequest(r io.Reader) (MoveRequest, error) {
	byteValue, err := ioutil.ReadAll(r)
	if err != nil {
		return MoveRequest{}, err
	}
	var moveRequest MoveRequest
	err = json.Unmarshal(byteValue, &moveRequest)
	if err != nil {
		return MoveRequest{}, err
	}
	for i, snake := range moveRequest.Board.Snakes {
		if snake.Body[0].X >= moveRequest.Board.Width || snake.Body[0].X < 0 || snake.Body[0].Y >= moveRequest.Board.Height || snake.Body[0].Y < 0 {
			moveRequest.Board.Snakes[i].EliminatedCause = EliminatedByOutOfBounds
		}
	}
	return moveRequest, nil
}

func end(w http.ResponseWriter, r *http.Request) {
	moveRequest, err := GenerateMoveRequest(r.Body)
	if err == nil {
		fmt.Printf("\nGET /end https://play.battlesnake.com/g/%s\n", moveRequest.Game.ID)
		moveRequest.Board.PrintMap(true, moveRequest.You.ID)
	} else {
		println("\nGET /end %s", err.Error())
	}
	fmt.Fprint(w, "ok")
}

// Serve creates the server on port 8080.
func Serve(pretty bool) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "15678"
	}

	fmt.Println("Using config for 4:", StandardConfigFor4)
	fmt.Println("Using config for 2:", StandardConfigFor2)

	printPretty = pretty
	http.HandleFunc("/", config)
	http.HandleFunc("/start", start)
	http.HandleFunc("/move", move)
	http.HandleFunc("/end", end)
	fmt.Println("Running on port", port)
	http.ListenAndServe(":" + port, nil)
}
