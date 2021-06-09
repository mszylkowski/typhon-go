package main

// ManhattanDist calculates the X and Y distance between two Coord objects.
func ManhattanDist(a Coord, b Coord) int32 {
	return AbsInt((a.X - b.X) + AbsInt(a.Y-b.Y))
}

// AbsInt calculates the absolute value of an int32.
func AbsInt(a int32) int32 {
	if a >= 0 {
		return a
	}
	return -a
}
