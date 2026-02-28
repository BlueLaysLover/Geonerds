package geonerd

import "math"

// ELOResult computes new ratings for two players after a competitive match.
//
// outcome: 1.0 = player1 wins, 0.0 = player2 wins, 0.5 = draw
func ELOResult(rating1, rating2 int, outcome float64) (newRating1, newRating2 int) {
	r1 := float64(rating1)
	r2 := float64(rating2)

	// Expected scores
	e1 := 1.0 / (1.0 + math.Pow(10, (r2-r1)/400.0))
	e2 := 1.0 / (1.0 + math.Pow(10, (r1-r2)/400.0))

	// New ratings
	newR1 := r1 + float64(ELOKFactor)*(outcome-e1)
	newR2 := r2 + float64(ELOKFactor)*((1.0-outcome)-e2)

	// Floor at 100 to prevent negative ratings
	newRating1 = int(math.Round(newR1))
	newRating2 = int(math.Round(newR2))

	if newRating1 < 100 {
		newRating1 = 100
	}
	if newRating2 < 100 {
		newRating2 = 100
	}

	return newRating1, newRating2
}
