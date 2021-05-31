package main

import (
	"typhon/battlesnake"
)

func ManhattanDist(a battlesnake.Coord, b battlesnake.Coord) int32 {
	return AbsInt((a.X - b.X) + AbsInt(a.Y-b.Y))
}

func AbsInt(a int32) int32 {
	if a >= 0 {
		return a
	}
	return -a
}
