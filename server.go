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
	startTime := time.Now()
	if printPretty {
		moveRequest.Board.PrintMap(true, moveRequest.You.ID)
	}
	if err == nil {
		snakeID := moveRequest.You.ID
		bestMove, heuristic := IterativeAlphaBeta(&moveRequest.Board, snakeID, RegularTimeout)
		shout = fmt.Sprint("I like this game! ", heuristic)
		if heuristic < 0 {
			shout = fmt.Sprint("I don't like this game...", heuristic)
		}
		move = bestMove
	} else {
		fmt.Printf("Error: %s", err.Error())
	}

	fmt.Printf("%s {Move: %s, Shout: %s} in %s\n", moveRequest.You.ID, move, shout, time.Since(startTime))
	if printPretty {
		byteValue, _ := json.Marshal(moveRequest)
		fmt.Printf("JSON: %s\n", byteValue)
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
	return moveRequest, nil
}

func end(w http.ResponseWriter, r *http.Request) {
	moveRequest, err := GenerateMoveRequest(r.Body)
	if err == nil {
		fmt.Printf("\nGET /end https://play.battlesnake.com/g/%s\n", moveRequest.Game.ID)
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

	printPretty = pretty
	http.HandleFunc("/", config)
	http.HandleFunc("/start", start)
	http.HandleFunc("/move", move)
	http.HandleFunc("/end", end)
	fmt.Println("Running on port", port)
	http.ListenAndServe(":" + port, nil)
}
