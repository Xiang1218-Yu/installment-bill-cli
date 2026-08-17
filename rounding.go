package main

import "math"

func roundDownCents(v float64) float64 {
	return math.Floor(v*100) / 100
}

func roundMoney(v float64) float64 { return roundDownCents(v) }
