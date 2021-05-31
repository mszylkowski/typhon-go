package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"time"
	"typhon/battlesnake"
)

func config(w http.ResponseWriter, r *http.Request) {
	println("GET /")
	w.Header().Add("Content-Type", "application/json")

	json.NewEncoder(w).Encode(battlesnake.PingResponse{
		APIVersion: "1",
		Author:     "typhon",
		Color:      "#0b85e4",
		Head:       "bendr",
		Tail:       "freckled"},
	)
}

func start(w http.ResponseWriter, r *http.Request) {
	println("GET /start")
	fmt.Fprint(w, "ok")
}

func move(w http.ResponseWriter, r *http.Request) {
	println("POST /move")
	w.Header().Add("Content-Type", "application/json")
	move := battlesnake.MoveUp
	shout := "There was some error..."
	moveRequest, err := GenerateMoveRequest(r.Body)
	startTime := time.Now()
	moveRequest.Board.PrintMap(true)
	if err == nil {
		snakeID := moveRequest.You.ID
		bestMove, heuristic := adaptiveMinMax(&moveRequest.Board, snakeID)
		shout = fmt.Sprint("I like this game! ", heuristic)
		move = bestMove
	} else {
		fmt.Printf("Error: %s", err.Error())
	}
	fmt.Printf("%s {Move: %s, Shout: %s in %s\n", moveRequest.You.ID, move, shout, time.Since(startTime))
	json.NewEncoder(w).Encode(battlesnake.PlayerResponse{
		Move:  move,
		Shout: shout},
	)
}

func GenerateMoveRequest(r io.Reader) (battlesnake.MoveRequest, error) {
	byteValue, err := ioutil.ReadAll(r)
	if err != nil {
		return battlesnake.MoveRequest{}, err
	}
	var moveRequest battlesnake.MoveRequest
	err = json.Unmarshal(byteValue, &moveRequest)
	if err != nil {
		return battlesnake.MoveRequest{}, err
	}
	return moveRequest, nil
}

func end(w http.ResponseWriter, r *http.Request) {
	println("GET /end")
	fmt.Fprint(w, "ok")
}

func serve() {
	http.HandleFunc("/", config)
	http.HandleFunc("/start", start)
	http.HandleFunc("/move", move)
	http.HandleFunc("/end", end)
	println("Running on port :8080")
	http.ListenAndServe(":8080", nil)
}
